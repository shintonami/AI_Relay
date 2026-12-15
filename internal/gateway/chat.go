package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

func chatHandler(backend runtime.Backend, tasks *taskList) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const maxRequestBytes = 16 << 20
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeChatError(w, http.StatusRequestEntityTooLarge, "invalid_request_error", "Chat request exceeds 16 MiB.")
			} else {
				writeChatError(w, http.StatusBadRequest, "invalid_request_error", "Could not read the chat request.")
			}
			return
		}

		var input struct {
			Model    string            `json:"model"`
			Messages []json.RawMessage `json:"messages"`
			Stream   bool              `json:"stream"`
		}
		if err := json.Unmarshal(body, &input); err != nil ||
			strings.TrimSpace(input.Model) == "" || len(input.Messages) == 0 {
			writeChatError(w, http.StatusBadRequest, "invalid_request_error", "Expected JSON with a model and a non-empty messages array.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		removeTask := tasks.add(input.Model, cancel)
		defer removeTask()
		err = relayChat(ctx, w, backend, body, input.Stream)
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			if errors.Is(err, context.Canceled) {
				writeChatError(w, http.StatusConflict, "request_canceled", "Generation was stopped in Relay.")
				return
			}
			if errors.Is(err, runtime.ErrUnknownNode) {
				writeChatError(w, http.StatusNotFound, "model_not_found", "Unknown node or invalid node-qualified model ID.")
				return
			}
			if errors.Is(err, runtime.ErrModelEngineBusy) {
				w.Header().Set("Retry-After", "1")
				writeChatError(w, http.StatusServiceUnavailable, "engine_busy", "The model engine is unloading models. Try again shortly.")
				return
			}
			log.Printf("chat completion: %v", err)
			if errors.Is(err, context.DeadlineExceeded) {
				writeChatError(w, http.StatusGatewayTimeout, "upstream_timeout", "The model server did not complete the request in time.")
				return
			}
			writeChatError(w, http.StatusBadGateway, "upstream_error", "Could not get a chat response from the model server.")
			return
		}
	}
}

func relayChat(ctx context.Context, w http.ResponseWriter, backend runtime.Backend, payload json.RawMessage, stream bool) error {
	response, err := backend.OpenChat(ctx, payload)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	status := response.StatusCode
	if target := response.Header.Get("X-Relay-Target"); target != "" {
		w.Header().Set("X-Relay-Target", target)
	}
	if status != http.StatusOK && (status < 400 || status > 599) {
		return fmt.Errorf("unexpected upstream chat status: HTTP %d", status)
	}
	if stream && status == http.StatusOK {
		mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
		if err != nil || mediaType != "text/event-stream" {
			return errors.New("expected an event stream from the model server")
		}
		return relayEvents(w, response.Body)
	}

	const maxBytes = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return fmt.Errorf("read upstream chat: %w", err)
	}
	if len(raw) > maxBytes || !json.Valid(raw) {
		return errors.New("invalid or oversized upstream chat JSON")
	}
	writeJSON(w, status, json.RawMessage(raw))
	return nil
}

func writeChatError(w http.ResponseWriter, status int, kind, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"message": message, "type": kind},
	})
}

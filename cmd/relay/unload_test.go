package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

func TestUnloadWaitsForGenerationAndChecksBothEngines(t *testing.T) {
	for _, test := range []struct {
		engine, listPath, unloadPath, loaded, payload string
	}{
		{"ollama", "/api/ps", "/api/generate", `{"models":[{"name":"gemma4:latest"}]}`, `{"keep_alive":0,"model":"gemma4:latest","stream":false}`},
		{"lmstudio", "/api/v1/models", "/api/v1/models/unload", `{"models":[{"loaded_instances":[{"id":"instance-1"}]}]}`, `{"instance_id":"instance-1"}`},
	} {
		t.Run(test.engine, func(t *testing.T) {
			var unloaded atomic.Bool
			entered := make(chan struct{})
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "POST /v1/chat/completions":
					w.Header().Set("Content-Type", "text/event-stream")
					w.(http.Flusher).Flush()
				case "GET " + test.listPath:
					if unloaded.Load() {
						_, _ = io.WriteString(w, `{"models":[]}`)
					} else {
						_, _ = io.WriteString(w, test.loaded)
					}
				case "POST " + test.unloadPath:
					raw, _ := io.ReadAll(r.Body)
					if string(raw) != test.payload {
						t.Errorf("unload request = %s", raw)
					}
					close(entered)
					<-release
					unloaded.Store(true)
				default:
					t.Errorf("unexpected upstream route: %s %s", r.Method, r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			engine, err := loadEngine("", test.engine, server.URL, true)
			if err != nil {
				t.Fatal(err)
			}
			chat, err := engine.OpenChat(t.Context(), json.RawMessage(`{}`))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := engine.UnloadModels(t.Context()); !errors.Is(err, runtime.ErrModelEngineBusy) {
				t.Fatalf("unload with an open chat = %v", err)
			}
			if err := chat.Body.Close(); err != nil {
				t.Fatal(err)
			}
			type result struct {
				count int
				err   error
			}
			done := make(chan result, 1)
			go func() {
				count, err := engine.UnloadModels(t.Context())
				done <- result{count, err}
			}()
			select {
			case <-entered:
			case got := <-done:
				t.Fatalf("unload did not reach upstream: %+v", got)
			case <-t.Context().Done():
				t.Fatal("canceled waiting for unload")
			}
			_, chatErr := engine.OpenChat(t.Context(), json.RawMessage(`{}`))
			close(release)
			if !errors.Is(chatErr, runtime.ErrModelEngineBusy) {
				t.Errorf("chat during unload = %v", chatErr)
			}
			if got := <-done; got.count != 1 || got.err != nil {
				t.Fatalf("unload result = %+v", got)
			}
			if count, err := engine.UnloadModels(t.Context()); count != 0 || err != nil {
				t.Fatalf("repeat unload = %d, %v", count, err)
			}
		})
	}
}

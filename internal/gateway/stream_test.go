package gateway

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func TestChatStream(t *testing.T) {
	first := "data: {\"choices\":[{\"delta\":{\"content\":\"Hi\"}}]}\n\n"
	for _, mode := range []string{"complete", "cancel", "broken"} {
		t.Run(mode, func(t *testing.T) {
			release := make(chan struct{})
			canceled := make(chan struct{})
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
				_, _ = io.WriteString(w, first)
				w.(http.Flusher).Flush()
				select {
				case <-release:
					if mode == "complete" {
						_, _ = io.WriteString(w, "data: [DONE]\n\n")
					}
				case <-r.Context().Done():
					close(canceled)
				}
			}))
			defer upstream.Close()
			backend, err := ollama.NewClient(upstream.URL)
			if err != nil {
				t.Fatal(err)
			}
			relay := httptest.NewServer(NewHandler(backend))
			defer relay.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, relay.URL+"/v1/chat/completions",
				strings.NewReader(`{"model":"sample","messages":[{"role":"user","content":"Hello"}],"stream":true}`))
			if err != nil {
				t.Fatal(err)
			}
			response, err := relay.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" {
				t.Fatalf("unexpected SSE response: %s %v", response.Status, response.Header)
			}
			reader := bufio.NewReader(response.Body)
			got := make([]byte, len(first))
			if _, err := io.ReadFull(reader, got); err != nil || string(got) != first {
				t.Fatalf("first event = %q, err = %v", got, err)
			}
			if mode == "cancel" {
				cancel()
				select {
				case <-canceled:
				case <-time.After(5 * time.Second):
					t.Fatal("cancellation did not reach upstream")
				}
				return
			}
			close(release)
			rest, err := io.ReadAll(reader)
			if mode == "complete" && (err != nil || string(rest) != "data: [DONE]\n\n") {
				t.Fatalf("completion = %q, err = %v", rest, err)
			}
			if mode == "broken" && (err == nil || strings.Contains(string(rest), "[DONE]")) {
				t.Fatalf("interrupted stream = %q, err = %v", rest, err)
			}
		})
	}
}

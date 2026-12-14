package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func TestChatCompletion(t *testing.T) {
	const request = `{"model":"sample","messages":[{"role":"user","content":"Hello"}],"max_tokens":20}`
	const missing = `{"model":"missing","messages":[{"role":"user","content":"Hello"}]}`
	const completion = `{"choices":[{"message":{"role":"assistant","content":"Hi"}}]}`
	const modelError = `{"error":{"message":"model not found"}}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected request: %s %s (%s)", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		switch string(body) {
		case request:
			_, _ = io.WriteString(w, completion)
		case missing:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, modelError)
		default:
			t.Errorf("unexpected request body: %s", body)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer upstream.Close()
	client, err := ollama.NewClient(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(client)
	check := func(body string, status int, content string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body)))
		if w.Code != status || !strings.Contains(w.Body.String(), content) {
			t.Fatalf("got HTTP %d %q, want HTTP %d containing %q", w.Code, w.Body, status, content)
		}
	}
	check(request, http.StatusOK, completion)
	check(missing, http.StatusNotFound, modelError)
	check("{", http.StatusBadRequest, "invalid_request_error")
	upstream.Close()
	check(request, http.StatusBadGateway, "upstream_error")
}

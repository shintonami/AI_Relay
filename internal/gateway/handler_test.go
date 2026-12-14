package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler(nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("body status = %q, want ok", body.Status)
	}
}

func TestHealthRejectsPost(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler(nil).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/healthz", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestModelsAndUpstreamRecovery(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			t.Errorf("unexpected upstream request: %s %s", r.Method, r.URL.Path)
		}
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		case 2:
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"local-model:latest","object":"model","created":42,"owned_by":"library"}]}`))
		default:
			_, _ = w.Write([]byte(`{"object":"list","data":[]}`))
		}
	}))
	defer upstream.Close()
	client, err := ollama.NewClient(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(client)
	check := func(status int, content string) {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/models", nil))
		if response.Code != status || !strings.Contains(response.Body.String(), content) {
			t.Fatalf("got HTTP %d %q, want HTTP %d with %q", response.Code, response.Body, status, content)
		}
	}
	check(http.StatusBadGateway, "upstream_error")
	check(http.StatusOK, `"id":"local-model:latest"`)
	check(http.StatusOK, `"data":[]`)
	upstream.Close()
	check(http.StatusBadGateway, "upstream_error")
}

package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func TestDeviceShare(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.URL.RawQuery != "" {
			t.Error("device key or query reached Ollama")
		}
		switch r.URL.Path {
		case "/v1/models":
			_, _ = io.WriteString(w, `{"object":"list","data":[]}`)
		case "/v1/chat/completions":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	local, err := ollama.NewClient(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	h := NewShareHandler(local, "device-secret")
	for _, tc := range []struct {
		method, path, key, remote string
		want                      int
	}{
		{"GET", "/v1/models", "", "127.0.0.1:1234", 401},
		{"GET", "/v1/models", "wrong", "127.0.0.1:1234", 401},
		{"GET", "/v1/models?scope=local", "device-secret", "127.0.0.1:1234", 200},
		{"POST", "/v1/chat/completions", "device-secret", "127.0.0.1:1234", 200},
		{"GET", "/v1/models", "device-secret", "192.0.2.1:1234", 404},
		{"GET", "/", "device-secret", "127.0.0.1:1234", 404},
		{"GET", "/api/nodes", "device-secret", "127.0.0.1:1234", 404},
		{"PUT", "/api/routing", "device-secret", "127.0.0.1:1234", 404},
		{"DELETE", "/api/tasks/1", "device-secret", "127.0.0.1:1234", 404},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"model":"test","stream":true,"messages":[{"role":"user","content":"Hi"}]}`))
			req.RemoteAddr = tc.remote
			req.Header.Set("X-Relay-Control", "1")
			if tc.key != "" {
				req.Header.Set("Authorization", "Bearer "+tc.key)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if tc.method == "POST" && !strings.Contains(rec.Body.String(), "[DONE]") {
				t.Fatalf("stream body = %q", rec.Body.String())
			}
		})
	}
}

func TestDeviceShareKeepsReadCapacityDuringGeneration(t *testing.T) {
	entered := make(chan struct{}, 4)
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		entered <- struct{}{}
		<-release
		_, _ = io.WriteString(w, "{}")
	}))
	defer upstream.Close()
	defer close(release)
	local, err := ollama.NewClient(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	h := NewShareHandler(local, "device-secret")
	request := func(method, path string) int {
		req := httptest.NewRequest(method, path, strings.NewReader(`{"model":"test","messages":[{}]}`))
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("Authorization", "Bearer device-secret")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for range cap(entered) {
		go request("POST", "/v1/chat/completions")
	}
	for range cap(entered) {
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("generation did not reach test upstream")
		}
	}
	if status := request("POST", "/v1/chat/completions"); status != http.StatusTooManyRequests {
		t.Errorf("additional chat status = %d", status)
	}
	if status := request("GET", "/healthz"); status != http.StatusOK {
		t.Errorf("health status = %d", status)
	}
}

func TestServeOnlyRequiresIdentityAndDeviceKey(t *testing.T) {
	handler := ServeOnly(NewShareHandler(nil, "device-secret"))
	for _, test := range []struct {
		name, path, key string
		identity        []string
		status          int
	}{
		{"without Serve identity", "/healthz", "device-secret", nil, 404},
		{"without key", "/healthz", "", []string{"owner@example.test"}, 401},
		{"wrong key", "/healthz", "wrong", []string{"owner@example.test"}, 401},
		{"missing HTTPS", "/healthz", "device-secret", []string{"owner@example.test"}, 404},
		{"Funnel marker", "/healthz", "device-secret", []string{"owner@example.test"}, 404},
		{"duplicate identity", "/healthz", "device-secret", []string{"owner@example.test", "other@example.test"}, 404},
		{"private authorized request", "/healthz", "device-secret", []string{"owner@example.test"}, 200},
		{"engine control", "/api/engine", "device-secret", []string{"owner@example.test"}, 404},
		{"startup control", "/api/startup", "device-secret", []string{"owner@example.test"}, 404},
	} {
		t.Run(test.name, func(t *testing.T) {
			method := http.MethodGet
			if test.path != "/healthz" {
				method = http.MethodPut
			}
			req := httptest.NewRequest(method, test.path, nil)
			req.RemoteAddr = "127.0.0.1:12345"
			if test.name != "missing HTTPS" {
				req.Header.Set("X-Forwarded-Proto", "https")
			}
			if test.name == "Funnel marker" {
				req.Header.Set("Tailscale-Funnel-Request", "?1")
			}
			for _, login := range test.identity {
				req.Header.Add("Tailscale-User-Login", login)
			}
			req.Header.Set("X-Relay-Control", "1")
			if test.key != "" {
				req.Header.Set("Authorization", "Bearer "+test.key)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
		})
	}
}

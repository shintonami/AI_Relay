package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalAPITrustBoundary(t *testing.T) {
	handler := NewLocalHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		name, host, client, header, value string
		want                              int
	}{
		{"native client", "127.0.0.1:8787", "127.0.0.1:1234", "", "", 204},
		{"local dashboard", "localhost:8787", "[::1]:1234", "Origin", "http://localhost:8787", 204},
		{"cross-origin browser", "localhost:8787", "127.0.0.1:1234", "Origin", "https://example.test", 403},
		{"external host", "example.test", "127.0.0.1:1234", "", "", 403},
		{"remote client", "localhost:8787", "192.0.2.1:1234", "", "", 403},
		{"serve identity on local listener", "localhost:8787", "127.0.0.1:1234", "Tailscale-User-Login", "user@example.test", 403},
		{"forwarded request", "localhost:8787", "127.0.0.1:1234", "X-Forwarded-For", "192.0.2.1", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://"+tc.host+"/v1/chat/completions", nil)
			req.RemoteAddr = tc.client
			if tc.header != "" {
				req.Header.Set(tc.header, tc.value)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

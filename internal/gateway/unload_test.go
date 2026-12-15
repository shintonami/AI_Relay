package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

type unloadBackend struct {
	runtime.Backend
	calls int
	err   error
}

func (b *unloadBackend) UnloadModels(context.Context) (int, error) {
	b.calls++
	return 1, b.err
}

func TestModelUnloadAccess(t *testing.T) {
	backend := new(unloadBackend)
	router := runtime.NewRouter(backend, map[string]runtime.Backend{"insecure": backend})
	local := NewLocalHandler(NewHandler(router))
	shared := ServeOnly(NewShareHandler(backend, "device-secret"))

	for _, tc := range []struct {
		name, path, key, origin string
		handler                 http.Handler
		serve, control          bool
		want                    int
		unloads                 bool
	}{
		{"local control header required", "/api/nodes/local/unload", "", "", local, false, false, 403, false},
		{"cross-origin denied", "/api/nodes/local/unload", "", "https://example.invalid", local, false, true, 403, false},
		{"unknown node", "/api/nodes/missing/unload", "", "", local, false, true, 404, false},
		{"insecure peer", "/api/nodes/insecure/unload", "", "", local, false, true, 501, false},
		{"local device", "/api/nodes/local/unload", "", "", local, false, true, 200, true},
		{"Serve identity required", "/api/models/unload", "device-secret", "", shared, false, false, 404, false},
		{"device key required", "/api/models/unload", "wrong", "", shared, true, false, 401, false},
		{"cannot route to other devices via Serve", "/api/nodes/local/unload", "device-secret", "", shared, true, true, 404, false},
		{"authenticated remote request", "/api/models/unload", "device-secret", "", shared, true, false, 200, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend.calls = 0
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			req.RemoteAddr = "127.0.0.1:1234"
			req.Host = "127.0.0.1:8080"
			if tc.serve {
				req.Header.Set("Tailscale-User-Login", "owner@example.test")
				req.Header.Set("X-Forwarded-Proto", "https")
			}
			if tc.control {
				req.Header.Set("X-Relay-Control", "1")
			}
			if tc.key != "" {
				req.Header.Set("Authorization", "Bearer "+tc.key)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			tc.handler.ServeHTTP(rec, req)
			if rec.Code != tc.want || backend.calls > 1 || (backend.calls == 1) != tc.unloads {
				t.Fatalf("status = %d, unload calls = %d, body = %s", rec.Code, backend.calls, rec.Body)
			}
		})
	}
}

func TestUnloadResultForBusyEngine(t *testing.T) {
	rec := httptest.NewRecorder()
	writeUnloadResult(rec, 0, errors.Join(runtime.ErrModelEngineBusy))
	if rec.Code != http.StatusConflict || rec.Body.String() != "{\"unloaded\":0,\"error\":\"busy\"}\n" {
		t.Fatalf("unexpected busy response: %d %s", rec.Code, rec.Body)
	}
}

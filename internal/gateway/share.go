package gateway

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

// NewShareHandler exposes only the local compute API on the Serve backend.
func NewShareHandler(local runtime.Backend, key string) http.Handler {
	return NewScheduledShareHandler(local, key, nil)
}

func NewScheduledShareHandler(local runtime.Backend, key string, queue *Queue) http.Handler {
	api := NewScheduledHandler(local, queue, "ollama")
	generations := make(chan struct{}, 4)
	reads := make(chan struct{}, 8)
	expected := []byte(key)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !net.ParseIP(ip).IsLoopback() {
			http.NotFound(w, r)
			return
		}
		route := r.Method + " " + r.URL.EscapedPath()
		switch route {
		case "GET /healthz", "GET /api/metrics", "GET /v1/models", "POST /v1/chat/completions", "POST /api/models/unload":
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		values := r.Header.Values("Authorization")
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if key == "" || len(values) != 1 || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(token), expected) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeChatError(w, http.StatusUnauthorized, "invalid_api_key", "A valid Relay device key is required.")
			return
		}
		if route != "POST /v1/chat/completions" || queue == nil {
			slots := reads
			if r.Method == http.MethodPost {
				slots = generations
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				w.Header().Set("Retry-After", "1")
				writeChatError(w, http.StatusTooManyRequests, "device_busy", "Too many concurrent requests to this Relay device.")
				return
			}
		}
		// Downstream handlers have no use for the caller's key or routing parameters.
		r = r.Clone(r.Context())
		r.Header.Del("Authorization")
		r.URL.RawQuery = ""
		if route == "POST /api/models/unload" {
			unloader, ok := local.(modelUnloader)
			if !ok {
				writeUnloadResult(w, 0, runtime.ErrUnloadUnsupported)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			count, err := unloader.UnloadModels(ctx)
			writeUnloadResult(w, count, err)
			return
		}
		api.ServeHTTP(w, r)
	})
}

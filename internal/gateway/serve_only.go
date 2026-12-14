package gateway

import (
	"net/http"
	"strings"
)

// ServeOnly requires identity provided by Tailscale Serve in addition to the
// share handler's device key. The listener must be on loopback. Serve strips
// caller-provided identity headers, and public Funnel traffic has no identity.
func ServeOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login := r.Header.Values("Tailscale-User-Login")
		proto := r.Header.Values("X-Forwarded-Proto")
		if len(login) != 1 || strings.TrimSpace(login[0]) == "" || strings.Contains(login[0], ",") ||
			len(proto) != 1 || proto[0] != "https" || len(r.Header.Values("Tailscale-Funnel-Request")) != 0 {
			w.Header().Set("Cache-Control", "no-store")
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

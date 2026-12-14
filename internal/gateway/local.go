package gateway

import (
	"net"
	"net/http"
	"strings"
)

// NewLocalHandler keeps the dashboard and client API on the local machine.
func NewLocalHandler(backendHandler http.Handler) http.Handler {
	browser := http.NewCrossOriginProtection().Handler(backendHandler)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client, _, _ := net.SplitHostPort(r.RemoteAddr)
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		host = strings.TrimPrefix(strings.TrimSuffix(host, "]"), "[")
		if !net.ParseIP(client).IsLoopback() ||
			(!strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback()) ||
			r.Header.Get("Forwarded") != "" || r.Header.Get("X-Forwarded-Host") != "" ||
			r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Forwarded-Proto") != "" ||
			len(r.Header.Values("Tailscale-User-Login")) != 0 {
			http.Error(w, "The local Relay API is available only on this device.", http.StatusForbidden)
			return
		}
		browser.ServeHTTP(w, r)
	})
}

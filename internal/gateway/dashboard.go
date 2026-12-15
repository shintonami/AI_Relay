package gateway

import (
	"embed"
	"net/http"
)

//go:embed web/*
var dashboard embed.FS

func registerDashboard(mux *http.ServeMux) {
	for path, file := range map[string]string{
		"/{$}":                 "index.html",
		"/relay-icon.svg":      "relay-icon.svg",
		"/dashboard.css":       "dashboard.css",
		"/dashboard.js":        "dashboard.js",
		"/setup.js":            "setup.js",
		"/devices.js":          "devices.js",
		"/desktop-settings.js": "desktop-settings.js",
		"/host-power.js":       "host-power.js",
		"/updates.js":          "updates.js",
		"/i18n.js":             "i18n.js",
	} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, dashboard, "web/"+file)
		})
	}
}

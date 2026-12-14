package gateway

import (
	"context"
	"errors"
	"net/http"

	"github.com/shintonami/AI_Relay/internal/monitor"
	"github.com/shintonami/AI_Relay/internal/runtime"
)

func registerMetrics(mux *http.ServeMux, backend runtime.Backend) {
	mux.HandleFunc("GET /api/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		node := r.URL.Query().Get("node")
		if node == "" || node == "local" {
			writeJSON(w, http.StatusOK, monitor.Local(r.Context()))
			return
		}
		router, ok := backend.(interface {
			FetchNodeMetrics(context.Context, string) (monitor.Snapshot, error)
		})
		if !ok {
			http.NotFound(w, r)
			return
		}
		snapshot, err := router.FetchNodeMetrics(r.Context(), node)
		switch {
		case errors.Is(err, runtime.ErrUnknownNode):
			http.NotFound(w, r)
		case err != nil:
			http.Error(w, "Remote metrics are unavailable.", http.StatusBadGateway)
		default:
			writeJSON(w, http.StatusOK, snapshot)
		}
	})
}

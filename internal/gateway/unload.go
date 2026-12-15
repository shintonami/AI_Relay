package gateway

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

type modelUnloader interface {
	UnloadModels(context.Context) (int, error)
}

func registerModelUnload(mux *http.ServeMux, backend runtime.Backend) {
	router, ok := backend.(interface {
		UnloadNodeModels(context.Context, string) (int, error)
	})
	if !ok {
		return
	}
	mux.HandleFunc("POST /api/nodes/{node}/unload", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		count, err := router.UnloadNodeModels(ctx, r.PathValue("node"))
		writeUnloadResult(w, count, err)
	}))
}

func writeUnloadResult(w http.ResponseWriter, count int, err error) {
	status, code := http.StatusOK, ""
	switch {
	case err == nil:
	case errors.Is(err, runtime.ErrUnknownNode):
		status, code = http.StatusNotFound, "unknown_node"
	case errors.Is(err, runtime.ErrUnloadUnsupported):
		status, code = http.StatusNotImplemented, "unsupported"
	case errors.Is(err, runtime.ErrModelEngineBusy):
		status, code = http.StatusConflict, "busy"
	case errors.Is(err, runtime.ErrModelsStillLoaded):
		status, code = http.StatusConflict, "still_loaded"
	default:
		log.Printf("unload models: %v", err)
		status, code = http.StatusBadGateway, "upstream_error"
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, struct {
		Unloaded int    `json:"unloaded"`
		Error    string `json:"error,omitempty"`
	}{Unloaded: count, Error: code})
}

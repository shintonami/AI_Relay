package gateway

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

func registerRouting(mux *http.ServeMux, backend runtime.Backend) {
	config, ok := backend.(interface {
		Routing() runtime.RoutingProfile
		SaveRouting(runtime.RoutingProfile) error
	})
	if !ok {
		return
	}
	mux.HandleFunc("GET /api/routing", loopbackControl(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, config.Routing())
	}))
	mux.HandleFunc("PUT /api/routing", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		var profile runtime.RoutingProfile
		if err := decoder.Decode(&profile); err != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid routing profile.", http.StatusBadRequest)
			return
		}
		if err := config.SaveRouting(profile); err != nil {
			http.Error(w, "Could not save routing profile.", http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusOK, profile)
	}))
}

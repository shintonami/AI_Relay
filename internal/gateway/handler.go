package gateway

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

func NewHandler(backend runtime.Backend) http.Handler {
	return NewScheduledHandler(backend, nil, "ollama")
}

func NewScheduledHandler(backend runtime.Backend, queue *Queue, engine string) http.Handler {
	mux := http.NewServeMux()
	tasks := &taskList{tasks: make(map[string]task)}
	registerDashboard(mux)
	mux.HandleFunc("GET /api/setup", loopbackControl(func(w http.ResponseWriter, _ *http.Request) { setupStatus(w, engine) }))
	registerMetrics(mux, backend)
	registerRouting(mux, backend)
	registerModelUnload(mux, backend)
	if nodes, ok := backend.(interface {
		NodeStatuses(context.Context) []runtime.NodeStatus
	}); ok {
		mux.HandleFunc("GET /api/nodes", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			writeJSON(w, http.StatusOK, nodes.NodeStatuses(r.Context()))
		})
	}
	mux.HandleFunc("GET /api/tasks", loopbackControl(tasks.list))
	mux.HandleFunc("DELETE /api/tasks/{id}", loopbackControl(tasks.cancel))
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /v1/models", func(w http.ResponseWriter, r *http.Request) {
		listModels := backend.ListModels
		if r.URL.Query().Get("scope") == "local" {
			if local, ok := backend.(interface {
				ListLocalModels(context.Context) (runtime.ModelList, error)
			}); ok {
				listModels = local.ListLocalModels
			}
		}
		list, err := listModels(r.Context())
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			log.Printf("list models: %v", err)
			writeJSON(w, http.StatusBadGateway, map[string]any{
				"error": map[string]string{
					"message": "Could not list models. Check that the model server is running and its URL is correct.",
					"type":    "upstream_error",
				},
			})
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	chat := chatHandler(backend, tasks)
	if queue != nil {
		queue.register(mux)
		mux.HandleFunc("POST /v1/chat/completions", queue.wrap(chat))
	} else {
		mux.HandleFunc("POST /v1/chat/completions", chat)
	}
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if _, err := io.WriteString(w, "{\"status\":\"ok\"}\n"); err != nil {
		// If the client disconnects, there is no response left to send.
		return
	}
}

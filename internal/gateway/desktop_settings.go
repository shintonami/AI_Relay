package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type modelEngineSettings interface {
	EngineSettings() (name string, editable bool)
	SetEngine(string) error
}

const relayUnit = "ai-relay.service"

type desktopSettings struct {
	Engine       string            `json:"engine"`
	EngineEdit   bool              `json:"engine_editable"`
	OS           string            `json:"os"`
	OllamaFound  bool              `json:"ollama_found"`
	SharePort    uint              `json:"share_port"`
	LoginState   string            `json:"login_state"`
	ServiceState map[string]string `json:"services"`
}

// WithDesktopSettings adds loopback controls to the dashboard listener only.
func WithDesktopSettings(next http.Handler, engine modelEngineSettings, desktop bool, sharePort uint) http.Handler {
	mux := http.NewServeMux()
	linuxDesktop := desktop && runtime.GOOS == "linux"
	mux.HandleFunc("GET /api/setup", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		name, editable := engine.EngineSettings()
		state := desktopSettings{
			Engine: name, EngineEdit: editable, OS: runtime.GOOS, OllamaFound: ollamaInstalled(),
			SharePort: sharePort, LoginState: "unavailable", ServiceState: map[string]string{},
		}
		if linuxDesktop {
			state.LoginState = unitState(r.Context(), true, "is-enabled", relayUnit)
			state.ServiceState["tailscale"] = unitState(r.Context(), false, "is-active", "tailscaled.service")
		} else if runtime.GOOS == "darwin" {
			state.ServiceState["tailscale"] = macTailscaleState(r.Context())
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, state)
	}))
	mux.HandleFunc("PUT /api/engine", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Engine string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&body); err != nil ||
			(body.Engine != "ollama" && body.Engine != "lmstudio") {
			http.Error(w, "Invalid engine", http.StatusBadRequest)
			return
		}
		if _, editable := engine.EngineSettings(); !editable {
			http.Error(w, "Engine is set by launch arguments", http.StatusConflict)
			return
		}
		if err := engine.SetEngine(body.Engine); err != nil {
			http.Error(w, "Could not save engine", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	if linuxDesktop {
		mux.HandleFunc("PUT /api/startup", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
			// Only the installer-owned user unit can be changed through this endpoint.
			var body struct{ Enabled *bool }
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&body); err != nil || body.Enabled == nil {
				http.Error(w, "Invalid startup choice", http.StatusBadRequest)
				return
			}
			action := "disable"
			if *body.Enabled {
				action = "enable"
			}
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			if err := exec.CommandContext(ctx, "/usr/bin/systemctl", "--user", action, relayUnit).Run(); err != nil {
				http.Error(w, "Could not change startup", http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}))
	}
	mux.Handle("/", next)
	return mux
}

func unitState(parent context.Context, user bool, operation, unit string) string {
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	args := []string{operation, unit}
	if user {
		args = append([]string{"--user"}, args...)
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/systemctl", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, _ := cmd.Output() // systemctl reports inactive and disabled with nonzero exit codes.
	switch state := strings.TrimSpace(string(out)); state {
	case "active", "inactive", "activating", "failed", "enabled", "disabled":
		return state
	default:
		return "unavailable"
	}
}

func macTailscaleState(parent context.Context) string {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	for _, path := range []string{
		"/Applications/Tailscale.app/Contents/MacOS/Tailscale",
		"/opt/homebrew/bin/tailscale",
		"/usr/local/bin/tailscale",
	} {
		if !exists(path) {
			continue
		}
		out, err := exec.CommandContext(ctx, path, "status", "--json").Output()
		if err != nil {
			continue
		}
		var status struct{ BackendState string }
		if json.Unmarshal(out, &status) != nil {
			continue
		}
		switch status.BackendState {
		case "Running":
			return "connected"
		case "NeedsLogin", "NeedsMachineAuth", "Stopped":
			return "disconnected"
		}
	}
	return "unavailable"
}

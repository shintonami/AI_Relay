package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/shintonami/AI_Relay/internal/hostpower"
)

type hostPowerControls interface {
	State() hostpower.State
	Display(context.Context) (*hostpower.Display, error)
	Sleep(context.Context) (*hostpower.SleepSettings, error)
	Apply(context.Context, hostpower.Options) error
}

// WithHostPower adds local controls outside the device sharing handler.
func WithHostPower(next http.Handler, power hostPowerControls) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/host-power", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		state := power.State()
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		state.Display, _ = power.Display(ctx)
		state.Sleep, _ = power.Sleep(ctx)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, state)
	}))
	mux.HandleFunc("PUT /api/host-power", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		var choice hostpower.Options
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&choice); err != nil ||
			choice.BlankSeconds == nil || choice.LockSeconds == nil {
			http.Error(w, "Invalid host power settings", http.StatusBadRequest)
			return
		}
		// Clients before independent sleep controls sent only a display profile.
		if choice.SleepMode == "" {
			choice.SleepMode = hostpower.SleepAwake
			if choice.Mode == hostpower.System {
				choice.SleepMode = hostpower.SleepSystem
			}
		}
		timeout := 12 * time.Second
		if power.State().Platform == "darwin" {
			// The administrator prompt can take longer than a settings write.
			timeout = 90 * time.Second
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		if err := power.Apply(ctx, choice); err != nil {
			switch {
			case errors.Is(err, hostpower.ErrInvalidMode):
				http.Error(w, "invalid_mode", http.StatusBadRequest)
			case errors.Is(err, hostpower.ErrPowerSource):
				http.Error(w, "power_plan_changed", http.StatusConflict)
			case errors.Is(err, hostpower.ErrUnsupported):
				http.Error(w, "unsupported_desktop", http.StatusConflict)
			case errors.Is(err, hostpower.ErrUnblank):
				http.Error(w, "unblank_settings_required", http.StatusConflict)
			default:
				log.Printf("set host power mode: %v", err)
				http.Error(w, "power_settings_failed", http.StatusConflict)
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.Handle("/", next)
	return mux
}

package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

var (
	ErrDeviceAddress      = errors.New("use the HTTPS address displayed by Tailscale Serve")
	ErrDeviceLabel        = errors.New("enter a device name of 1 to 64 characters")
	ErrDeviceKey          = errors.New("choose a valid Relay device key file")
	ErrDeviceUnauthorized = errors.New("the device rejected this key")
	ErrDeviceUnreachable  = errors.New("could not reach the device through Tailscale Serve")
	ErrDeviceExists       = errors.New("this device is already connected")
	ErrDeviceNotFound     = errors.New("device not found")
)

type DeviceManager interface {
	AddDevice(ctx context.Context, address, label, key string) (string, error)
	RenameDevice(id, label string) error
}

// WithDeviceManagement mounts controls on the local dashboard only.
func WithDeviceManagement(next http.Handler, devices DeviceManager) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/devices", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Address, Label, Key string }
		w.Header().Set("Cache-Control", "no-store")
		if !decodeDeviceRequest(w, r, &body) {
			return
		}
		id, err := devices.AddDevice(r.Context(), body.Address, body.Label, body.Key)
		if err != nil {
			writeDeviceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"id": id})
	}))
	mux.HandleFunc("PATCH /api/devices/{id}", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Label string }
		w.Header().Set("Cache-Control", "no-store")
		if !decodeDeviceRequest(w, r, &body) {
			return
		}
		if err := devices.RenameDevice(r.PathValue("id"), body.Label); err != nil {
			writeDeviceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.Handle("/", next)
	return mux
}

func decodeDeviceRequest(w http.ResponseWriter, r *http.Request, body any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(body); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return false
	}
	return true
}

func writeDeviceError(w http.ResponseWriter, err error) {
	status, code := http.StatusInternalServerError, "save_failed"
	switch {
	case errors.Is(err, ErrDeviceAddress):
		status, code = http.StatusBadRequest, "invalid_address"
	case errors.Is(err, ErrDeviceLabel):
		status, code = http.StatusBadRequest, "invalid_label"
	case errors.Is(err, ErrDeviceKey):
		status, code = http.StatusBadRequest, "invalid_key"
	case errors.Is(err, ErrDeviceUnauthorized):
		status, code = http.StatusUnprocessableEntity, "key_rejected"
	case errors.Is(err, ErrDeviceUnreachable):
		status, code = http.StatusBadGateway, "unreachable"
	case errors.Is(err, ErrDeviceExists):
		status, code = http.StatusConflict, "already_connected"
	case errors.Is(err, ErrDeviceNotFound):
		status, code = http.StatusNotFound, "not_found"
	}
	writeJSON(w, status, map[string]string{"error": code})
}

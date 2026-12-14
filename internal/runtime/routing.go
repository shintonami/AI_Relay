package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const AutoModel = "relay-auto"

type RoutingProfile struct {
	Primary  string `json:"primary"`
	Fallback string `json:"fallback"`
}

type routingState struct {
	mu    sync.RWMutex
	path  string
	value RoutingProfile
}

// LoadRouting loads one local profile before the router starts serving.
func (r *Router) LoadRouting(path string) error {
	r.profile.path = path
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &r.profile.value)
}

func (r *Router) Routing() RoutingProfile {
	r.profile.mu.RLock()
	defer r.profile.mu.RUnlock()
	return r.profile.value
}

func (r *Router) SaveRouting(profile RoutingProfile) error {
	if profile.Primary == "" && profile.Fallback != "" ||
		profile.Primary != "" && profile.Primary == profile.Fallback {
		return errors.New("choose distinct primary and fallback models")
	}
	for _, target := range []string{profile.Primary, profile.Fallback} {
		if target == "" {
			continue
		}
		node, model, remote := strings.Cut(target, "::")
		if target == AutoModel || strings.TrimSpace(target) != target || len(target) > 512 ||
			(remote && (r.peers[node] == nil || strings.TrimSpace(model) == "" || model == AutoModel || strings.Contains(model, "::"))) {
			return errors.New("invalid routing target")
		}
	}
	r.profile.mu.Lock()
	defer r.profile.mu.Unlock()
	if path := r.profile.path; path != "" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("save routing: %w", err)
		}
		file, err := os.CreateTemp(dir, ".routing-*")
		if err != nil {
			return err
		}
		defer os.Remove(file.Name())
		err = json.NewEncoder(file).Encode(profile)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		if err := os.Rename(file.Name(), path); err != nil {
			return err
		}
	}
	r.profile.value = profile
	return nil
}

func (r *Router) openAuto(ctx context.Context, payload json.RawMessage) (*http.Response, error) {
	profile := r.Routing()
	if profile.Primary == "" {
		return nil, ErrUnknownNode
	}
	open := func(target string) (*http.Response, error) {
		response, err := r.openTarget(ctx, target, payload, true)
		if err == nil {
			response.Header.Set("X-Relay-Target", target)
		}
		return response, err
	}
	response, err := open(profile.Primary)
	if profile.Fallback == "" || ctx.Err() != nil {
		return response, err
	}

	// Use the fallback only when the primary is unreachable or explicitly unavailable.
	var network *net.OpError
	switch {
	case errors.Is(err, ErrUnknownNode):
	case errors.As(err, &network) && network.Op == "dial":
	case err == nil && (response.StatusCode == 502 || response.StatusCode == 503 || response.StatusCode == 504):
		_ = response.Body.Close()
	default:
		return response, err
	}
	return open(profile.Fallback)
}

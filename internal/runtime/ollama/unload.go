package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

const unloadPath = "/api/models/unload"

func (c *Client) UnloadModels(ctx context.Context) (int, error) {
	if !c.AuthenticatedHTTPS() {
		return 0, runtime.ErrUnloadUnsupported
	}
	var result struct {
		Unloaded *int   `json:"unloaded"`
		Error    string `json:"error"`
	}
	status, err := c.modelRequest(ctx, http.MethodPost, c.baseURL+unloadPath, nil, &result)
	if err != nil {
		return 0, err
	}
	switch {
	case status == http.StatusOK && result.Error == "" && result.Unloaded != nil && *result.Unloaded >= 0:
		return *result.Unloaded, nil
	case status == http.StatusConflict && result.Error == "busy":
		return 0, runtime.ErrModelEngineBusy
	case status == http.StatusConflict && result.Error == "still_loaded" && result.Unloaded != nil && *result.Unloaded >= 0:
		return *result.Unloaded, runtime.ErrModelsStillLoaded
	case status == http.StatusNotFound || status == http.StatusNotImplemented:
		return 0, runtime.ErrUnloadUnsupported
	default:
		return 0, fmt.Errorf("remote model unload returned HTTP %d", status)
	}
}

// UnloadEngineModels unloads only instances reported by the selected engine.
// A final read confirms release because an unload acknowledgment can be asynchronous.
func (c *Client) UnloadEngineModels(ctx context.Context, engine string) (int, error) {
	host := c.serverURL.Hostname()
	if c.AuthenticatedHTTPS() || !strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback() {
		return 0, runtime.ErrUnloadUnsupported
	}
	ctx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()
	listCtx, cancelList := context.WithTimeout(ctx, 3*time.Second)
	initial, err := c.loadedModels(listCtx, engine)
	cancelList()
	if err != nil || len(initial) == 0 {
		return 0, err
	}

	path := "api/generate"
	if engine == "lmstudio" {
		path = "api/v1/models/unload"
	}
	requests, stopRequests := context.WithTimeout(ctx, 6*time.Second)
	for id := range initial {
		if requests.Err() != nil {
			break
		}
		payload := map[string]any{"model": id, "keep_alive": 0, "stream": false}
		if engine == "lmstudio" {
			payload = map[string]any{"instance_id": id}
		}
		// Check the model list even when the request failed. The instance may
		// have expired naturally while the unload request was in flight.
		requestCtx, cancel := context.WithTimeout(requests, 2*time.Second)
		_, _ = c.modelRequest(requestCtx, http.MethodPost, c.serverURL.JoinPath(path).String(), payload, nil)
		cancel()
	}
	stopRequests()

	verify, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	count := 0
	for {
		current, err := c.loadedModels(verify, engine)
		if err == nil {
			count = 0
			for id := range initial {
				if !current[id] {
					count++
				}
			}
			if len(current) == 0 {
				return count, nil
			}
		}
		select {
		case <-verify.Done():
			return count, runtime.ErrModelsStillLoaded
		case <-poll.C:
		}
	}
}

func (c *Client) loadedModels(ctx context.Context, engine string) (map[string]bool, error) {
	path := "api/ps"
	switch engine {
	case "lmstudio":
		path = "api/v1/models"
	case "ollama":
	default:
		return nil, runtime.ErrUnloadUnsupported
	}
	var list struct {
		Models []struct {
			Name      string `json:"name"`
			Model     string `json:"model"`
			Instances []struct {
				ID string `json:"id"`
			} `json:"loaded_instances"`
		} `json:"models"`
	}
	status, err := c.modelRequest(ctx, http.MethodGet, c.serverURL.JoinPath(path).String(), nil, &list)
	switch {
	case status == http.StatusNotFound || status == http.StatusMethodNotAllowed:
		return nil, runtime.ErrUnloadUnsupported
	case err != nil:
		return nil, err
	case status != http.StatusOK || list.Models == nil:
		return nil, fmt.Errorf("unexpected running models response (HTTP %d)", status)
	}
	loaded := make(map[string]bool)
	for _, entry := range list.Models {
		if engine == "lmstudio" {
			for _, instance := range entry.Instances {
				if instance.ID == "" {
					return nil, errors.New("missing loaded instance ID")
				}
				loaded[instance.ID] = true
			}
			continue
		}
		id := entry.Name
		if id == "" {
			id = entry.Model
		}
		if id == "" {
			return nil, errors.New("missing running model name")
		}
		loaded[id] = true
	}
	return loaded, nil
}

func (c *Client) modelRequest(ctx context.Context, method, address string, body, result any) (int, error) {
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return 0, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.do(req)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	status := response.StatusCode
	if result != nil && (status == http.StatusOK || status == http.StatusConflict && c.AuthenticatedHTTPS()) {
		const maxResponse = 4 << 20
		payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
		if err != nil {
			return status, err
		}
		if len(payload) > maxResponse {
			return status, errors.New("model management response exceeds limit")
		}
		return status, json.Unmarshal(payload, result)
	}
	return status, nil
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/shintonami/AI_Relay/internal/runtime"
	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

type localEngine struct {
	mu       sync.RWMutex
	activity sync.RWMutex
	name     string
	client   *ollama.Client
	path     string
	fixed    bool
}

func engineAddress(name string) string {
	if name == "lmstudio" {
		return "http://127.0.0.1:1234"
	}
	return "http://127.0.0.1:11434"
}

func loadEngine(path, name, address string, fixed bool) (*localEngine, error) {
	if name == "" {
		file, err := os.Open(path)
		if err == nil {
			data, readErr := io.ReadAll(io.LimitReader(file, 64))
			file.Close()
			if readErr != nil {
				return nil, readErr
			}
			name = strings.TrimSpace(string(data))
			if name != "ollama" && name != "lmstudio" {
				return nil, errors.New("invalid saved model engine")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		} else {
			name = "ollama"
		}
	}
	if name != "ollama" && name != "lmstudio" {
		return nil, errors.New("engine must be ollama or lmstudio")
	}
	if address == "" {
		address = engineAddress(name)
	}
	client, err := ollama.NewClient(address)
	if err != nil {
		return nil, err
	}
	return &localEngine{name: name, client: client, path: path, fixed: fixed}, nil
}

func (e *localEngine) EngineSettings() (string, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.name, !e.fixed
}

func (e *localEngine) SetEngine(name string) error {
	if e.fixed {
		return errors.New("the model server is configured by launch flags")
	}
	if name != "ollama" && name != "lmstudio" {
		return errors.New("invalid model engine")
	}
	client, err := ollama.NewClient(engineAddress(name))
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(e.path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(e.path), ".engine-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(name + "\n")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), e.path); err != nil {
		return err
	}
	e.name, e.client = name, client
	return nil
}

func (e *localEngine) current() *ollama.Client {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.client
}

func (e *localEngine) Endpoint() string {
	return e.current().Endpoint()
}

func (e *localEngine) ListModels(ctx context.Context) (runtime.ModelList, error) {
	return e.current().ListModels(ctx)
}

func (e *localEngine) OpenChat(ctx context.Context, payload json.RawMessage) (*http.Response, error) {
	if !e.activity.TryRLock() {
		return nil, runtime.ErrModelEngineBusy
	}
	response, err := e.current().OpenChat(ctx, payload)
	if err != nil {
		e.activity.RUnlock()
		return nil, err
	}
	// A streaming generation is active until the response body is closed.
	response.Body = &chatBody{ReadCloser: response.Body, release: sync.OnceFunc(e.activity.RUnlock)}
	return response, nil
}

type chatBody struct {
	io.ReadCloser
	release func()
}

func (b *chatBody) Close() error {
	defer b.release()
	return b.ReadCloser.Close()
}

func (e *localEngine) UnloadModels(ctx context.Context) (int, error) {
	if !e.activity.TryLock() {
		return 0, runtime.ErrModelEngineBusy
	}
	defer e.activity.Unlock()
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.client.UnloadEngineModels(ctx, e.name)
}

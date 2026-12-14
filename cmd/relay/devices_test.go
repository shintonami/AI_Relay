package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/shintonami/AI_Relay/internal/gateway"
	"github.com/shintonami/AI_Relay/internal/runtime"
)

type deviceTestBackend struct{ model string }

func (b deviceTestBackend) ListModels(context.Context) (runtime.ModelList, error) {
	return runtime.ModelList{Data: []runtime.Model{{ID: b.model}}}, nil
}

func (deviceTestBackend) OpenChat(context.Context, json.RawMessage) (*http.Response, error) {
	panic("unexpected chat request")
}

func TestRenamePreservesExistingDeviceAndModelIDs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, deviceAddressesFile)
	const saved = `{"home":"https://fedora.example.ts.net"}`
	if err := os.WriteFile(path, []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	router := runtime.NewRouter(deviceTestBackend{"local-model"}, map[string]runtime.Backend{
		"home": deviceTestBackend{"qwen3-coder:30b"},
		"args": deviceTestBackend{"gemma"},
	})
	manager := deviceManager{dir: dir, router: router, launched: map[string]string{"args": "https://args.example.ts.net"}}
	for id, label := range map[string]string{"home": "fedora", "args": "Другой ПК"} {
		if err := manager.RenameDevice(id, label); err != nil {
			t.Fatal(err)
		}
	}
	if err := manager.RenameDevice("missing", "unknown"); !errors.Is(err, gateway.ErrDeviceNotFound) {
		t.Fatalf("unexpected error renaming an unknown device: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != saved {
		t.Fatalf("changed existing addresses: %q, %v", data, err)
	}
	labels, err := loadDeviceValues(dir, deviceLabelsFile)
	if err != nil || labels["home"] != "fedora" || labels["args"] != "Другой ПК" {
		t.Fatalf("wrong saved names: %v, %v", labels, err)
	}
	for _, node := range router.NodeStatuses(t.Context()) {
		if node.Name == "home" && node.Label != "fedora" {
			t.Fatalf("live label was not updated: %v", node)
		}
	}
	models, err := router.ListModels(t.Context())
	if err != nil || len(models.Data) != 3 || models.Data[1].ID != "home::qwen3-coder:30b" {
		t.Fatalf("changed the OpenCode model ID: %+v, %v", models, err)
	}
}

func TestServeAddress(t *testing.T) {
	address, id, err := serveAddress(" https://FEDORA.tail-example.ts.net/ ")
	if err != nil || address != "https://fedora.tail-example.ts.net" || id != "fedora" {
		t.Fatalf("unexpected Serve address: %q, %q, %v", address, id, err)
	}
	for _, value := range []string{
		"http://fedora.tail-example.ts.net",
		"https://fedora.tail-example.ts.net:443",
		"https://fedora.tail-example.ts.net/path",
		"https://fedora.tail-example.ts.net?",
		"https://user@fedora.tail-example.ts.net",
		"https://fedora.tail-example.ts.net.example.org",
	} {
		if _, _, err := serveAddress(value); !errors.Is(err, gateway.ErrDeviceAddress) {
			t.Errorf("accepted %q", value)
		}
	}
}

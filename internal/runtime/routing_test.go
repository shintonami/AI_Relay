package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

type chatTarget struct {
	Backend
	open func(json.RawMessage) (*http.Response, error)
}

func (c chatTarget) OpenChat(_ context.Context, payload json.RawMessage) (*http.Response, error) {
	return c.open(payload)
}

func TestRoutingFallbackAndPersistence(t *testing.T) {
	status := http.StatusServiceUnavailable
	primary := chatTarget{open: func(payload json.RawMessage) (*http.Response, error) {
		if !strings.Contains(string(payload), `"model":"fast"`) {
			t.Fatalf("unexpected primary request: %s", payload)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}")), Header: make(http.Header)}, nil
	}}
	fallbackCalls := 0
	fallback := chatTarget{open: func(payload json.RawMessage) (*http.Response, error) {
		fallbackCalls++
		if !strings.Contains(string(payload), `"model":"local-model"`) || !strings.Contains(string(payload), `"stream":true`) {
			t.Fatalf("unexpected fallback request: %s", payload)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	}}
	router := NewRouter(fallback, map[string]Backend{"home": primary})
	path := filepath.Join(t.TempDir(), "routing.json")
	if err := router.LoadRouting(path); err != nil {
		t.Fatal(err)
	}
	profile := RoutingProfile{Primary: "home::fast", Fallback: "local-model"}
	if err := router.SaveRouting(profile); err != nil {
		t.Fatal(err)
	}
	router = NewRouter(fallback, map[string]Backend{"home": primary})
	if err := router.LoadRouting(path); err != nil || router.Routing() != profile {
		t.Fatalf("reload: %+v, %v", router.Routing(), err)
	}
	for _, test := range []struct {
		status int
		target string
	}{{503, "local-model"}, {200, "home::fast"}, {404, "home::fast"}} {
		status = test.status
		response, err := router.OpenChat(t.Context(), json.RawMessage(`{"model":"relay-auto","stream":true}`))
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if got := response.Header.Get("X-Relay-Target"); got != test.target {
			t.Fatalf("HTTP %d: got %q, want %q", status, got, test.target)
		}
	}
	if fallbackCalls != 1 {
		t.Fatalf("fallback calls = %d", fallbackCalls)
	}
	if err := router.SaveRouting(RoutingProfile{Primary: AutoModel}); err == nil {
		t.Fatal("recursive profile accepted")
	}
	if _, err := router.OpenChat(t.Context(), json.RawMessage(`{"model":"missing::model"}`)); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("unexpected error: %v", err)
	}
}

package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetupReportsSelectedEngine(t *testing.T) {
	handler := NewScheduledHandler(nil, nil, "lmstudio")
	req := httptest.NewRequest(http.MethodGet, "http://localhost/api/setup", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("X-Relay-Control", "1")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("setup status = %d, want 200", response.Code)
	}
	var setup struct {
		Engine string `json:"engine"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &setup); err != nil {
		t.Fatal(err)
	}
	if setup.Engine != "lmstudio" {
		t.Errorf("engine = %q, want lmstudio", setup.Engine)
	}
}

type testEngine struct {
	name string
}

func (e *testEngine) EngineSettings() (string, bool) { return e.name, true }
func (e *testEngine) SetEngine(name string) error {
	e.name = name
	return nil
}

func TestEngineControlRequiresLoopbackHeader(t *testing.T) {
	engine := &testEngine{name: "ollama"}
	handler := WithDesktopSettings(NewHandler(nil), engine, false, 0)
	for _, test := range []struct {
		address string
		header  string
		status  int
	}{
		{"192.0.2.1:12345", "1", 403},
		{"127.0.0.1:12345", "", 403},
		{"127.0.0.1:12345", "1", 204},
	} {
		req := httptest.NewRequest(http.MethodPut, "http://localhost/api/engine", strings.NewReader(`{"engine":"lmstudio"}`))
		req.RemoteAddr = test.address
		req.Header.Set("X-Relay-Control", test.header)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != test.status {
			t.Fatalf("status = %d, want %d", response.Code, test.status)
		}
	}
	if engine.name != "lmstudio" {
		t.Fatalf("engine = %q", engine.name)
	}
}

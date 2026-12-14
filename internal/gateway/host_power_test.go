package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shintonami/AI_Relay/internal/hostpower"
)

type testHostPower struct {
	state hostpower.State
}

func (p *testHostPower) State() hostpower.State { return p.state }
func (p *testHostPower) Display(context.Context) (*hostpower.Display, error) {
	return nil, nil
}
func (p *testHostPower) Sleep(context.Context) (*hostpower.SleepSettings, error) {
	return nil, nil
}
func (p *testHostPower) Apply(_ context.Context, choice hostpower.Options) error {
	mode, blank := choice.Mode, *choice.BlankSeconds
	if mode != hostpower.System && blank == 0 {
		return hostpower.ErrInvalidMode
	}
	p.state.Mode = mode
	p.state.SleepMode = choice.SleepMode
	return nil
}

func TestHostPowerControlBoundary(t *testing.T) {
	power := &testHostPower{}
	local := NewLocalHandler(WithHostPower(http.NotFoundHandler(), power))
	shared := ServeOnly(NewShareHandler(nil, "test-key"))
	for _, test := range []struct {
		handler http.Handler
		body    string
		control string
		status  int
		shared  bool
	}{
		{local, `{"mode":"locked","blank_seconds":60,"lock_seconds":0}`, "", 403, false},
		{shared, `{"mode":"locked","blank_seconds":60,"lock_seconds":0}`, "1", 404, true},
		{local, `{"mode":"locked","blank_seconds":60}`, "1", 400, false},
		{local, `{"mode":"locked","blank_seconds":0,"lock_seconds":0}`, "1", 400, false},
		{local, `{"mode":"locked","blank_seconds":60,"lock_seconds":0}`, "1", 204, false},
	} {
		req := httptest.NewRequest(http.MethodPut, "http://localhost/api/host-power", strings.NewReader(test.body))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("X-Relay-Control", test.control)
		req.Header.Set("Authorization", "Bearer test-key")
		if test.shared {
			req.Header.Set("Tailscale-User-Login", "test@example.test")
			req.Header.Set("X-Forwarded-Proto", "https")
		}
		response := httptest.NewRecorder()
		test.handler.ServeHTTP(response, req)
		if response.Code != test.status {
			t.Fatalf("got %d, want %d", response.Code, test.status)
		}
	}
	if power.state.Mode != hostpower.Locked {
		t.Fatal("local control did not apply the wake setting")
	}
}

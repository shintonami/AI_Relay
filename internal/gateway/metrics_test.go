package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shintonami/AI_Relay/internal/monitor"
	"github.com/shintonami/AI_Relay/internal/runtime"
	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func TestRemoteMetrics(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/metrics" || r.URL.RawQuery != "" {
			t.Errorf("unexpected metrics request: %s", r.URL)
		}
		_, _ = io.WriteString(w, `{"os":"linux","cpu_percent":12,"memory_total_bytes":1024,"gpus":[{"name":"RTX test GPU","utilization_percent":80,"memory_used_mib":2048}]}`)
	}))
	defer remote.Close()
	client, err := ollama.NewPeerClient(remote.URL)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(runtime.NewRouter(nil, map[string]runtime.Backend{"fedora": client}))
	check := func(node string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/metrics?node="+node, nil))
		if w.Code != status {
			t.Fatalf("got %d, want %d: %s", w.Code, status, w.Body)
		}
		return w
	}
	response := check("fedora", http.StatusOK)
	var snapshot monitor.Snapshot
	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.OS != "linux" || len(snapshot.GPUs) != 1 ||
		snapshot.GPUs[0].Utilization == nil || *snapshot.GPUs[0].Utilization != 80 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
	check("unknown", http.StatusNotFound)
	remote.Close()
	check("fedora", http.StatusBadGateway)
}

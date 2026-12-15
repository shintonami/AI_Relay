package ollama

import (
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

func TestSecurePeerTLS(t *testing.T) {
	const key = "test-key"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("missing peer authorization")
		}
		switch r.URL.Path {
		case "/healthz":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		case "/v1/models":
			_, _ = io.WriteString(w, `{"object":"list","data":[]}`)
		case "/api/metrics":
			_, _ = io.WriteString(w, `{"os":"linux"}`)
		case "/api/models/unload":
			if r.Method != http.MethodPost || r.URL.RawQuery != "" {
				t.Errorf("unexpected unload request: %s %s", r.Method, r.URL)
			}
			_, _ = io.WriteString(w, `{"unloaded":2}`)
		default:
			if got := r.Header.Get(runtime.ClientHeader); got != "background" {
				t.Errorf("forwarded client class = %q", got)
			}
			w.Header().Set("Location", "https://example.invalid/")
			w.WriteHeader(http.StatusFound)
		}
	}))
	defer server.Close()
	if _, err := NewSecurePeerClient("http://"+server.Listener.Addr().String(), key); err == nil {
		t.Fatal("accepted plaintext URL")
	}
	peer, err := NewSecurePeerClient(server.URL, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := peer.ListModels(t.Context()); err == nil {
		t.Fatal("accepted untrusted certificate")
	}
	certs := x509.NewCertPool()
	certs.AddCert(server.Certificate())
	transport := peer.http.Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.RootCAs = certs
	peer.http.Transport = transport
	if err := peer.CheckConnection(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.ListModels(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.FetchMetrics(t.Context()); err != nil {
		t.Fatal(err)
	}
	router := runtime.NewRouter(peer, map[string]runtime.Backend{"fedora": peer})
	if count, err := router.UnloadNodeModels(t.Context(), "fedora"); err != nil || count != 2 {
		t.Fatalf("secure peer unload = %d, %v", count, err)
	}
	resp, err := peer.OpenChat(runtime.WithClientClass(t.Context(), "background"), []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected redirect response, got %d", resp.StatusCode)
	}
}

package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shintonami/AI_Relay/internal/runtime"
	"github.com/shintonami/AI_Relay/internal/runtime/ollama"
)

func TestRouteChatToSelectedNode(t *testing.T) {
	node := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/v1/models":
				_, _ = io.WriteString(w, `{"object":"list","data":[{"id":"gemma4:latest"}]}`)
			case "/v1/chat/completions":
				var chat struct {
					Model     string  `json:"model"`
					TopP      float64 `json:"top_p"`
					Streaming bool    `json:"stream"`
				}
				if err := json.NewDecoder(r.Body).Decode(&chat); err != nil ||
					chat.Model != "gemma4:latest" || chat.TopP != 0.75 {
					t.Errorf("unexpected chat: %+v, %v", chat, err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if chat.Streaming {
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = io.WriteString(w, "data: {\"node\":\""+name+"\"}\n\ndata: [DONE]\n\n")
					return
				}
				_, _ = io.WriteString(w, `{"node":"`+name+`"}`)
			default:
				http.NotFound(w, r)
			}
		}))
	}
	local, fedora := node("local"), node("fedora")
	defer local.Close()
	defer fedora.Close()
	client := func(server *httptest.Server) *ollama.Client {
		t.Helper()
		result, err := ollama.NewClient(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	peerRelay := httptest.NewUnstartedServer(NewHandler(runtime.NewRouter(client(fedora), map[string]runtime.Backend{"other": client(local)})))
	// Closing an idle pooled connection can race with the next POST. This test
	// covers a failed dial, which can safely fall back without replaying a POST.
	peerRelay.Config.SetKeepAlivesEnabled(false)
	peerRelay.Start()
	defer peerRelay.Close()
	peer, err := ollama.NewPeerClient(peerRelay.URL)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(runtime.NewRouter(client(local), map[string]runtime.Backend{"fedora": peer}))
	do := func(method, path, body string, status int, match ...string) {
		t.Helper()
		response := httptest.NewRecorder()
		request := httptest.NewRequest(method, "http://127.0.0.1"+path, strings.NewReader(body))
		request.RemoteAddr = "127.0.0.1:12345"
		request.Header.Set("X-Relay-Control", "1")
		handler.ServeHTTP(response, request)
		if response.Code != status {
			t.Fatalf("%s %s: got %d %q, want %d", method, path, response.Code, response.Body, status)
		}
		for _, value := range match {
			if !strings.Contains(response.Body.String(), value) {
				t.Fatalf("got %q, want %q", response.Body, value)
			}
		}
	}
	const models, chat = "/v1/models", "/v1/chat/completions"
	do("GET", models, "", 200, `"id":"gemma4:latest"`, `"id":"fedora::gemma4:latest"`)
	do("GET", models+"?scope=local", "", 200, `"id":"gemma4:latest"`)
	do("POST", chat, `{"model":"gemma4:latest","messages":[{}],"top_p":0.75}`, 200, `"node":"local"`)
	do("POST", chat, `{"model":"fedora::gemma4:latest","messages":[{}],"top_p":0.75,"stream":true}`, 200, `"node":"fedora"`, "[DONE]")
	do("POST", chat, `{"model":"unknown::gemma4:latest","messages":[{}]}`, 404, "model_not_found")
	const autoChat = `{"model":"relay-auto","messages":[{}],"top_p":0.75,"stream":true}`
	do("PUT", "/api/routing", `{"primary":"fedora::gemma4:latest","fallback":"gemma4:latest"}`, 200)
	do("GET", models, "", 200, `"id":"relay-auto"`)
	do("POST", chat, autoChat, 200, `"node":"fedora"`, "[DONE]")
	peerRelay.Close()
	do("POST", chat, autoChat, 200, `"node":"local"`, "[DONE]")
	do("POST", chat, `{"model":"fedora::gemma4:latest","messages":[{}]}`, 502, "upstream_error")
	do("GET", models, "", 200, `"id":"gemma4:latest"`)
}

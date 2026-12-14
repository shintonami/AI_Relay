package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTaskCancellation(t *testing.T) {
	list := &taskList{tasks: make(map[string]task)}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	remove := list.add("fedora::gemma4:latest", cancel)
	handler := loopbackControl(list.cancel)
	cancelFrom := func(addr, host, header string) int {
		req := httptest.NewRequest(http.MethodDelete, "http://"+host+"/api/tasks/1", nil)
		req.RemoteAddr = addr
		req.SetPathValue("id", "1")
		req.Header.Set("X-Relay-Control", header)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w.Code
	}
	if cancelFrom("192.0.2.1:1234", "localhost", "1") != http.StatusForbidden ||
		cancelFrom("127.0.0.1:1234", "arbitrary.example", "1") != http.StatusForbidden ||
		cancelFrom("127.0.0.1:1234", "localhost", "") != http.StatusForbidden || ctx.Err() != nil {
		t.Fatal("unauthorized cancellation was accepted")
	}
	if cancelFrom("127.0.0.1:1234", "localhost", "1") != http.StatusNoContent || ctx.Err() != context.Canceled {
		t.Fatal("local cancellation did not reach the task")
	}
	remove()
	w := httptest.NewRecorder()
	list.list(w, httptest.NewRequest(http.MethodGet, "/api/tasks", nil))
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("finished task still listed: %s", w.Body)
	}
}

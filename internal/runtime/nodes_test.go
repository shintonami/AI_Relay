package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

type nodeBackend struct {
	list ModelList
	err  error
}

func (n nodeBackend) ListModels(context.Context) (ModelList, error) {
	return n.list, n.err
}

func (nodeBackend) OpenChat(context.Context, json.RawMessage) (*http.Response, error) {
	panic("unexpected chat request")
}

func TestNodeStatusesKeepsUnavailableNodes(t *testing.T) {
	router := NewRouter(nodeBackend{}, map[string]Backend{
		"fedora": nodeBackend{list: ModelList{Data: []Model{{ID: "gemma"}, {ID: "other::gemma"}}}},
		"backup": nodeBackend{err: errors.New("connection refused")},
	})
	got := router.NodeStatuses(t.Context())
	want := []NodeStatus{
		{Name: "backup"},
		{Name: "fedora", Reachable: true, Models: 1},
		{Name: "local", Reachable: true},
	}
	for i, entry := range want {
		if len(got) != len(want) || got[i] != entry {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
}

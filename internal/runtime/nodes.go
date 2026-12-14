package runtime

import (
	"context"
	"maps"
	"sort"
	"strings"
)

type NodeStatus struct {
	Endpoint  string `json:"endpoint,omitempty"`
	Name      string `json:"name"`
	Label     string `json:"label,omitempty"`
	Models    int    `json:"models"`
	Reachable bool   `json:"reachable"`
	Secure    bool   `json:"secure"`
}

func (r *Router) NodeStatuses(ctx context.Context) []NodeStatus {
	r.peerMu.RLock()
	peers, labels := maps.Clone(r.peers), maps.Clone(r.labels)
	r.peerMu.RUnlock()
	results := make(chan NodeStatus, len(peers)+1)
	check := func(name string, backend Backend) {
		list, err := backend.ListModels(ctx)
		status := NodeStatus{Name: name, Label: labels[name], Reachable: err == nil}
		if peer, ok := backend.(interface{ AuthenticatedHTTPS() bool }); ok {
			status.Secure = peer.AuthenticatedHTTPS()
		}
		if peer, ok := backend.(interface{ Endpoint() string }); ok {
			status.Endpoint = peer.Endpoint()
		}
		for _, model := range list.Data {
			if !strings.Contains(model.ID, "::") {
				status.Models++
			}
		}
		results <- status
	}
	go check("local", r.local)
	for name, backend := range peers {
		go check(name, backend)
	}
	nodes := make([]NodeStatus, 0, cap(results))
	for range cap(results) {
		nodes = append(nodes, <-results)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	return nodes
}

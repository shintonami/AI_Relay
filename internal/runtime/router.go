package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/shintonami/AI_Relay/internal/monitor"
)

type Backend interface {
	ListModels(context.Context) (ModelList, error)
	OpenChat(context.Context, json.RawMessage) (*http.Response, error)
}

var ErrUnknownNode = errors.New("unknown compute node")

var (
	ErrModelEngineBusy   = errors.New("the model engine is busy")
	ErrUnloadUnsupported = errors.New("model unloading is unavailable")
	ErrModelsStillLoaded = errors.New("model unloading did not finish")
)

type Router struct {
	local   Backend
	peerMu  sync.RWMutex
	peers   map[string]Backend
	labels  map[string]string
	profile routingState
}

func NewRouter(local Backend, peers map[string]Backend) *Router {
	return &Router{local: local, peers: maps.Clone(peers), labels: make(map[string]string)}
}

func (r *Router) SetPeer(id string, backend Backend, label string) {
	r.peerMu.Lock()
	defer r.peerMu.Unlock()
	if r.peers == nil {
		r.peers = make(map[string]Backend)
	}
	r.peers[id] = backend
	r.labels[id] = label
}

func (r *Router) SetPeerLabel(id, label string) {
	r.peerMu.Lock()
	defer r.peerMu.Unlock()
	r.labels[id] = label
}

func (r *Router) peer(id string) Backend {
	r.peerMu.RLock()
	defer r.peerMu.RUnlock()
	return r.peers[id]
}

func (r *Router) ListLocalModels(ctx context.Context) (ModelList, error) {
	return r.local.ListModels(ctx)
}

func (r *Router) ListModels(ctx context.Context) (ModelList, error) {
	type result struct {
		node string
		list ModelList
		err  error
	}
	r.peerMu.RLock()
	peers := maps.Clone(r.peers)
	r.peerMu.RUnlock()
	results := make(chan result, len(peers)+1)
	var requests sync.WaitGroup
	listNode := func(node string, backend Backend) {
		defer requests.Done()
		list, err := backend.ListModels(ctx)
		results <- result{node: node, list: list, err: err}
	}
	requests.Add(len(peers) + 1)
	go listNode("", r.local)
	for node, backend := range peers {
		go listNode(node, backend)
	}
	requests.Wait()
	close(results)

	combined := ModelList{Object: "list", Data: []Model{}}
	var failures []error
	for result := range results {
		if result.err != nil {
			node := result.node
			if node == "" {
				node = "local"
			}
			failures = append(failures, fmt.Errorf("%s: %w", node, result.err))
			continue
		}
		for _, model := range result.list.Data {
			if model.ID == AutoModel {
				continue
			}
			if result.node != "" {
				// A peer may advertise its own peers. Only list its direct models.
				if strings.Contains(model.ID, "::") {
					continue
				}
				model.ID = result.node + "::" + model.ID
			}
			combined.Data = append(combined.Data, model)
		}
	}
	if len(failures) == len(peers)+1 {
		return ModelList{}, errors.Join(failures...)
	}
	for _, failure := range failures {
		log.Printf("list models: %v", failure)
	}
	if r.Routing().Primary != "" {
		combined.Data = append(combined.Data, Model{ID: AutoModel, Object: "model", OwnedBy: "relay"})
	}
	sort.Slice(combined.Data, func(i, j int) bool { return combined.Data[i].ID < combined.Data[j].ID })
	return combined, nil
}

func (r *Router) OpenChat(ctx context.Context, payload json.RawMessage) (*http.Response, error) {
	var request struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(payload, &request); err != nil {
		return nil, err
	}
	if request.Model == AutoModel {
		return r.openAuto(ctx, payload)
	}
	return r.openTarget(ctx, request.Model, payload, false)
}

func (r *Router) openTarget(ctx context.Context, target string, payload json.RawMessage, rewrite bool) (*http.Response, error) {
	node, model, remote := strings.Cut(target, "::")
	backend := r.local
	if remote {
		backend = r.peer(node)
		if backend == nil || strings.TrimSpace(model) == "" || strings.Contains(model, "::") {
			return nil, ErrUnknownNode
		}
	} else if !rewrite {
		return backend.OpenChat(ctx, payload)
	} else {
		model = target
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		return nil, err
	}
	modelJSON, err := json.Marshal(model)
	if err != nil {
		return nil, err
	}
	for key := range fields {
		if strings.EqualFold(key, "model") {
			delete(fields, key)
		}
	}
	fields["model"] = modelJSON
	forwarded, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	return backend.OpenChat(ctx, forwarded)
}

func (r *Router) FetchNodeMetrics(ctx context.Context, node string) (monitor.Snapshot, error) {
	backend := r.peer(node)
	if backend == nil {
		return monitor.Snapshot{}, ErrUnknownNode
	}
	source, ok := backend.(interface {
		FetchMetrics(context.Context) (monitor.Snapshot, error)
	})
	if !ok {
		return monitor.Snapshot{}, errors.New("metrics unavailable for node")
	}
	return source.FetchMetrics(ctx)
}

func (r *Router) UnloadNodeModels(ctx context.Context, node string) (int, error) {
	backend := r.local
	if node != "local" {
		backend = r.peer(node)
		if backend == nil {
			return 0, ErrUnknownNode
		}
		peer, ok := backend.(interface{ AuthenticatedHTTPS() bool })
		if !ok || !peer.AuthenticatedHTTPS() {
			return 0, ErrUnloadUnsupported
		}
	}
	unloader, ok := backend.(interface {
		UnloadModels(context.Context) (int, error)
	})
	if !ok {
		return 0, ErrUnloadUnsupported
	}
	return unloader.UnloadModels(ctx)
}

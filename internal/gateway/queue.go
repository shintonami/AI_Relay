package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/shintonami/AI_Relay/internal/runtime"
)

var errQueueFull = errors.New("generation queue is full")

type QueueSettings struct {
	Parallel    int `json:"parallel"`
	Interactive int `json:"interactive"`
	Standard    int `json:"standard"`
	Background  int `json:"background"`
}

type waiter struct {
	ready  chan struct{}
	client string
	since  time.Time
}

type Queue struct {
	mu       sync.Mutex
	path     string
	settings QueueSettings
	active   int
	waiting  []*waiter
}

func LoadQueue(path string) (*Queue, error) {
	q := &Queue{path: path, settings: QueueSettings{Parallel: 2, Interactive: 3, Standard: 2, Background: 1}}
	if path == "" {
		return q, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return q, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &q.settings); err != nil {
		return nil, err
	}
	if !q.settings.valid() {
		return nil, errors.New("invalid queue settings")
	}
	return q, nil
}

func (s QueueSettings) valid() bool {
	return s.Parallel >= 1 && s.Parallel <= 4 &&
		s.Interactive >= 1 && s.Interactive <= 3 &&
		s.Standard >= 1 && s.Standard <= 3 &&
		s.Background >= 1 && s.Background <= 3
}

func (s QueueSettings) priority(client string) int {
	switch client {
	case "interactive":
		return s.Interactive
	case "background":
		return s.Background
	default:
		return s.Standard
	}
}

func (q *Queue) acquire(ctx context.Context, client string) (func(), error) {
	q.mu.Lock()
	if err := ctx.Err(); err != nil {
		q.mu.Unlock()
		return nil, err
	}
	if len(q.waiting) >= 16 {
		q.mu.Unlock()
		return nil, errQueueFull
	}
	item := &waiter{ready: make(chan struct{}), client: client, since: time.Now()}
	q.waiting = append(q.waiting, item)
	q.schedule()
	q.mu.Unlock()

	select {
	case <-item.ready:
		return q.release, nil
	case <-ctx.Done():
		q.mu.Lock()
		if index := slices.Index(q.waiting, item); index >= 0 {
			q.waiting = slices.Delete(q.waiting, index, index+1)
		} else {
			q.active--
		}
		q.schedule()
		q.mu.Unlock()
		return nil, ctx.Err()
	}
}

func (q *Queue) release() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.active--
	q.schedule()
}

func (q *Queue) schedule() {
	for q.active < q.settings.Parallel && len(q.waiting) > 0 {
		best := 0
		now := time.Now()
		score := func(item *waiter) int {
			// Requests that have waited 20 seconds go first in arrival order.
			if now.Sub(item.since) >= 20*time.Second {
				return 4
			}
			return q.settings.priority(item.client)
		}
		for i, item := range q.waiting {
			if score(item) > score(q.waiting[best]) {
				best = i
			}
		}
		item := q.waiting[best]
		q.waiting = slices.Delete(q.waiting, best, best+1)
		q.active++
		close(item.ready)
	}
}

func (q *Queue) save(settings QueueSettings) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.path != "" {
		dir := filepath.Dir(q.path)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		file, err := os.CreateTemp(dir, ".queue-*")
		if err != nil {
			return err
		}
		defer os.Remove(file.Name())
		writeErr := json.NewEncoder(file).Encode(settings)
		closeErr := file.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			return err
		}
		if err := os.Rename(file.Name(), q.path); err != nil {
			return err
		}
	}
	q.settings = settings
	q.schedule()
	return nil
}

func (q *Queue) status(w http.ResponseWriter) {
	q.mu.Lock()
	status := struct {
		QueueSettings
		Running int `json:"running"`
		Waiting int `json:"waiting"`
	}{q.settings, q.active, len(q.waiting)}
	q.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, status)
}

func (q *Queue) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/queue", loopbackControl(func(w http.ResponseWriter, _ *http.Request) {
		q.status(w)
	}))
	mux.HandleFunc("PUT /api/queue", loopbackControl(func(w http.ResponseWriter, r *http.Request) {
		var settings QueueSettings
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if err != nil || json.Unmarshal(data, &settings) != nil || !settings.valid() {
			http.Error(w, "Invalid queue settings.", http.StatusBadRequest)
			return
		}
		if err := q.save(settings); err != nil {
			http.Error(w, "Could not save queue settings.", http.StatusInternalServerError)
			return
		}
		q.status(w)
	}))
}

func (q *Queue) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		client := runtime.RequestClass(r.Header.Get(runtime.ClientHeader))
		release, err := q.acquire(ctx, client)
		if err != nil {
			if r.Context().Err() == nil {
				w.Header().Set("Retry-After", "1")
				writeChatError(w, http.StatusTooManyRequests, "queue_busy", "The generation queue is full or the wait timed out.")
			}
			return
		}
		defer release()
		if r.Context().Err() == nil {
			next(w, r.WithContext(runtime.WithClientClass(r.Context(), client)))
		}
	}
}

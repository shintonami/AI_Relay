package gateway

import (
	"context"
	"net"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

type task struct {
	ID        string    `json:"id"`
	Model     string    `json:"model"`
	StartedAt time.Time `json:"started_at"`
	cancel    context.CancelFunc
}

type taskList struct {
	mu    sync.Mutex
	next  uint64
	tasks map[string]task
}

func (l *taskList) add(model string, cancel context.CancelFunc) func() {
	l.mu.Lock()
	l.next++
	id := strconv.FormatUint(l.next, 10)
	l.tasks[id] = task{ID: id, Model: model, StartedAt: time.Now(), cancel: cancel}
	l.mu.Unlock()
	return func() {
		l.mu.Lock()
		delete(l.tasks, id)
		l.mu.Unlock()
	}
}

func (l *taskList) list(w http.ResponseWriter, _ *http.Request) {
	l.mu.Lock()
	items := make([]task, 0, len(l.tasks))
	for _, item := range l.tasks {
		items = append(items, item)
	}
	l.mu.Unlock()
	sort.Slice(items, func(i, j int) bool { return items[i].StartedAt.Before(items[j].StartedAt) })
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, items)
}

func (l *taskList) cancel(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	item, ok := l.tasks[r.PathValue("id")]
	l.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	item.cancel()
	w.WriteHeader(http.StatusNoContent)
}

func loopbackControl(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !net.ParseIP(ip).IsLoopback() ||
			(host != "localhost" && !net.ParseIP(host).IsLoopback()) ||
			r.Header.Get("X-Relay-Control") != "1" {
			http.Error(w, "Local Relay control is required.", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

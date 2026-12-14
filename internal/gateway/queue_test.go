package gateway

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestQueuePriorityCancellationAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.json")
	queue, err := LoadQueue(path)
	if err != nil {
		t.Fatal(err)
	}
	settings := QueueSettings{Parallel: 1, Interactive: 3, Standard: 2, Background: 1}
	if err := queue.save(settings); err != nil {
		t.Fatal(err)
	}
	queue, err = LoadQueue(path)
	if err != nil || queue.settings != settings {
		t.Fatalf("reload settings: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	release, err := queue.acquire(ctx, "standard")
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		class   string
		release func()
		err     error
	}
	results := make(chan result, 3)
	wait := func(ctx context.Context, class string, expected int) {
		t.Helper()
		go func() {
			release, err := queue.acquire(ctx, class)
			results <- result{class, release, err}
		}()
		for ctx.Err() == nil {
			queue.mu.Lock()
			count := len(queue.waiting)
			queue.mu.Unlock()
			if count == expected {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("request did not enter queue")
	}
	next := func() result {
		t.Helper()
		select {
		case result := <-results:
			return result
		case <-ctx.Done():
			t.Fatal("queue did not return")
			return result{}
		}
	}
	wait(ctx, "background", 1)
	wait(ctx, "interactive", 2)
	canceled, stop := context.WithCancel(ctx)
	defer stop()
	wait(canceled, "standard", 3)
	stop()
	if result := next(); result.class != "standard" || result.err != context.Canceled {
		t.Fatalf("canceled request: %+v", result)
	}

	release()
	for _, class := range []string{"interactive", "background"} {
		result := next()
		if result.class != class || result.err != nil {
			t.Fatalf("want %s, got %+v", class, result)
		}
		result.release()
	}
}

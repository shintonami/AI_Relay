package gateway

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

func relayEvents(w http.ResponseWriter, body io.Reader) error {
	const maxEventBytes = 16 << 20
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 4096), maxEventBytes)
	controller := http.NewResponseController(w)
	var event bytes.Buffer
	started, done := false, false

	for scanner.Scan() {
		line := scanner.Bytes()
		if event.Len()+len(line)+1 > maxEventBytes {
			return interruptStream(started, errors.New("upstream SSE event too large"))
		}
		event.Write(line)
		event.WriteByte('\n')
		if len(line) != 0 {
			if data, ok := bytes.CutPrefix(line, []byte("data:")); ok && bytes.Equal(bytes.TrimSpace(data), []byte("[DONE]")) {
				done = true
			}
			continue
		}
		if !started {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			started = true
		}
		if _, err := w.Write(event.Bytes()); err != nil {
			return interruptStream(started, err)
		}
		event.Reset()
		if err := controller.Flush(); err != nil {
			return interruptStream(started, err)
		}
		if done {
			return nil
		}
	}
	if err := scanner.Err(); err != nil {
		return interruptStream(started, fmt.Errorf("read upstream stream: %w", err))
	}
	return interruptStream(started, errors.New("upstream stream ended before [DONE]"))
}

func interruptStream(started bool, err error) error {
	if !started {
		return err
	}
	log.Printf("chat stream interrupted: %v", err)
	// Once the status is sent, abort the HTTP response so the client sees a read error.
	panic(http.ErrAbortHandler)
}

package hostpower

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type State struct {
	Mode       Mode     `json:"mode"`
	KeepAwake  bool     `json:"keep_awake"`
	Active     bool     `json:"active"`
	AwakeError bool     `json:"awake_error"`
	Display    *Display `json:"display,omitempty"`
}

type Display struct {
	BlankSeconds   uint32 `json:"blank_seconds"`
	LockSeconds    uint32 `json:"lock_seconds"`
	LockEnabled    bool   `json:"lock_enabled"`
	UnblankEnabled bool   `json:"unblank_enabled"`
	UnblankReady   bool   `json:"unblank_ready"`
}

type Controller struct {
	mu           sync.Mutex
	path         string
	enabled      bool
	profile      profile
	inhibitor    *inhibitor
	acquire      func() (*inhibitor, error)
	readDisplay  func(context.Context) (*Display, error)
	writeDisplay writeSetting
}

type inhibitor struct {
	input *os.File
	done  chan struct{}
}

func Open(configDir string) (*Controller, error) {
	controller := &Controller{
		path:         filepath.Join(configDir, "keep-awake"),
		profile:      profile{Mode: System},
		acquire:      acquireInhibitor,
		readDisplay:  readDisplay,
		writeDisplay: gsettingsWrite,
	}
	data, err := os.ReadFile(controller.path)
	if errors.Is(err, os.ErrNotExist) {
		return controller, nil
	}
	if err != nil {
		return controller, err
	}
	var saved profile
	if err := json.Unmarshal(data, &saved); err != nil {
		// The first release stored only a boolean awake preference.
		if legacyErr := json.Unmarshal(data, &controller.enabled); legacyErr != nil {
			return controller, err
		}
		if controller.enabled {
			controller.profile.Mode = "awake"
		}
	} else {
		switch saved.Mode {
		case System:
			if saved.Original != nil || saved.Applied != nil {
				return controller, ErrInvalidMode
			}
		case Blank, Locked, Lit:
			if saved.Original == nil || saved.Applied == nil {
				return controller, ErrInvalidMode
			}
			controller.enabled = true
		default:
			return controller, ErrInvalidMode
		}
		controller.profile = saved
	}
	if controller.enabled {
		controller.inhibitor, err = controller.acquire()
	}
	return controller, err
}

func (c *Controller) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	active := c.inhibitor.active()
	return State{Mode: c.profile.Mode, KeepAwake: c.enabled, Active: active, AwakeError: c.enabled && !active}
}

func (i *inhibitor) active() bool {
	if i == nil {
		return false
	}
	select {
	case <-i.done:
		return false
	default:
		return true
	}
}

func (i *inhibitor) release() {
	if i != nil {
		i.input.Close()
	}
}

func acquireInhibitor() (*inhibitor, error) {
	input, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer input.Close()
	output, childOutput, err := os.Pipe()
	if err != nil {
		writer.Close()
		return nil, err
	}
	defer output.Close()
	defer childOutput.Close()

	// cat starts only after logind has granted the sleep inhibitor. Holding
	// the write end of its stdin keeps the inhibitor alive, even with no UI.
	cmd := exec.Command("/usr/bin/systemd-inhibit", "--no-ask-password", "--what=sleep", "--mode=block",
		"--who=AI Relay", "--why=Keep this compute host available", "/usr/bin/cat")
	cmd.Stdin = input
	cmd.Stdout = childOutput
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		writer.Close()
		return nil, err
	}
	childOutput.Close()
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	if err := output.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
		writer.Close()
		return nil, err
	}
	if _, err := writer.Write([]byte{1}); err != nil {
		writer.Close()
		return nil, err
	}
	var acknowledgement [1]byte
	if _, err := io.ReadFull(output, acknowledgement[:]); err != nil {
		writer.Close()
		return nil, fmt.Errorf("acquire sleep inhibitor: %w", err)
	}
	return &inhibitor{input: writer, done: done}, nil
}

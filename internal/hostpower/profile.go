package hostpower

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Mode string

const (
	System Mode = "system"
	Blank  Mode = "blank"
	Locked Mode = "locked"
	Lit    Mode = "lit"
)

var (
	ErrInvalidMode = errors.New("invalid host power mode or display timer")
	ErrUnblank     = errors.New("change the Unblank Lock Screen extension settings")
)

type profile struct {
	Mode     Mode     `json:"mode"`
	Original *Display `json:"original,omitempty"`
	Applied  *Display `json:"applied,omitempty"`
}

func (c *Controller) SetMode(ctx context.Context, mode Mode, blank, lock uint32) error {
	switch mode {
	case System:
	case Blank, Locked, Lit:
		if blank == 0 || blank > maxDelay || lock > maxDelay || (mode == Lit && lock != 0) {
			return ErrInvalidMode
		}
	default:
		return ErrInvalidMode
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	next := c.inhibitor
	if mode != System && !next.active() {
		var err error
		next, err = c.acquire()
		if err != nil {
			return err
		}
	}
	committed := false
	defer func() {
		if !committed && c.inhibitor != next {
			next.release()
		}
	}()

	nextProfile := profile{Mode: mode}
	if mode != System || c.profile.Original != nil {
		current, err := c.readDisplay(ctx)
		if err != nil {
			return err
		}
		wanted := *current
		if mode == System {
			wanted = restoreDisplay(*current, *c.profile.Original, *c.profile.Applied)
		} else {
			if (mode == Lit && !current.UnblankReady) ||
				(mode != Lit && current.UnblankEnabled) {
				return ErrUnblank
			}
			original := *current
			if c.profile.Original != nil {
				original = restoreDisplay(*current, *c.profile.Original, *c.profile.Applied)
			}
			wanted.BlankSeconds, wanted.LockSeconds, wanted.LockEnabled = blank, lock, mode != Blank
			nextProfile.Original, nextProfile.Applied = &original, &wanted
		}
		if err := updateDisplay(ctx, *current, wanted, c.writeDisplay); err != nil {
			return err
		}
		if err := c.saveProfile(nextProfile); err != nil {
			rollback, cancel := rollbackContext()
			defer cancel()
			return errors.Join(err, updateDisplay(rollback, wanted, *current, c.writeDisplay))
		}
	} else if err := c.saveProfile(nextProfile); err != nil {
		return err
	}

	if mode == System {
		c.inhibitor.release()
		next = nil
	} else if c.inhibitor != next {
		c.inhibitor.release()
	}
	c.inhibitor, c.profile, c.enabled = next, nextProfile, mode != System
	committed = true
	return nil
}

// Keep desktop changes made outside Relay since the profile was applied.
func restoreDisplay(current, original, applied Display) Display {
	if current.BlankSeconds == applied.BlankSeconds {
		current.BlankSeconds = original.BlankSeconds
	}
	if current.LockSeconds == applied.LockSeconds {
		current.LockSeconds = original.LockSeconds
	}
	if current.LockEnabled == applied.LockEnabled {
		current.LockEnabled = original.LockEnabled
	}
	return current
}

func (c *Controller) saveProfile(value profile) error {
	path := c.path
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".host-power-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(value)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

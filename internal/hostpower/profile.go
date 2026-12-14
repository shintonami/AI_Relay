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
	System        Mode = "system"
	Blank         Mode = "blank"
	Locked        Mode = "locked"
	Lit           Mode = "lit"
	NativeDisplay Mode = "display-timer"
)

var (
	ErrInvalidMode = errors.New("invalid host power mode or timer")
	ErrUnblank     = errors.New("change the Unblank Lock Screen extension settings")
)

type profile struct {
	Mode          Mode           `json:"mode"`
	Original      *Display       `json:"original,omitempty"`
	Applied       *Display       `json:"applied,omitempty"`
	SleepMode     SleepMode      `json:"sleep_mode"`
	OriginalSleep *SleepSettings `json:"original_sleep,omitempty"`
	AppliedSleep  *SleepSettings `json:"applied_sleep,omitempty"`
}

func (p profile) valid() bool {
	switch p.Mode {
	case System:
		if p.Original != nil || p.Applied != nil {
			return false
		}
	case Blank, Locked, Lit, NativeDisplay:
		if p.Original == nil || p.Applied == nil {
			return false
		}
	default:
		return false
	}
	switch p.SleepMode {
	case SleepSystem, SleepAwake:
		return p.OriginalSleep == nil && p.AppliedSleep == nil
	case SleepTimer:
		return p.OriginalSleep != nil && p.AppliedSleep != nil
	default:
		return false
	}
}

func (c *Controller) Apply(ctx context.Context, options Options) error {
	if options.BlankSeconds == nil || options.LockSeconds == nil {
		return ErrInvalidMode
	}
	blank, lock := *options.BlankSeconds, *options.LockSeconds
	batteryBlank := blank
	if options.BatteryBlankSeconds != nil {
		batteryBlank = *options.BatteryBlankSeconds
	}
	if batteryBlank > maxDelay || blank > maxDelay || lock > maxDelay || options.ACSeconds > maxDelay || options.BatterySeconds > maxDelay {
		return ErrInvalidMode
	}
	switch options.Mode {
	case System, NativeDisplay:
	case Blank, Locked, Lit:
		if blank == 0 || (options.Mode == Lit && lock != 0) {
			return ErrInvalidMode
		}
	default:
		return ErrInvalidMode
	}
	switch options.SleepMode {
	case SleepSystem, SleepAwake, SleepTimer:
	default:
		return ErrInvalidMode
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	next := profile{Mode: options.Mode, SleepMode: options.SleepMode}
	displayBefore, displayAfter, err := c.planDisplay(ctx, &next, blank, batteryBlank, lock)
	if err != nil {
		return err
	}
	sleepBefore, sleepAfter, err := c.planSleep(ctx, &next, options)
	if err != nil {
		return err
	}

	wake := c.inhibitor
	if next.SleepMode == SleepAwake && !wake.active() {
		wake, err = c.acquire()
		if err != nil {
			return err
		}
	}
	committed := false
	defer func() {
		if !committed && c.inhibitor != wake {
			wake.release()
		}
	}()

	changeDisplay := displayBefore != nil && *displayBefore != *displayAfter
	changeSleep := sleepBefore != nil && *sleepBefore != *sleepAfter
	if c.applyNative != nil && (changeDisplay || changeSleep) {
		if err := c.applyNative(ctx, displayBefore, displayAfter, sleepBefore, sleepAfter); err != nil {
			return err
		}
		if err := c.saveProfile(next); err != nil {
			rollback, cancel := rollbackContext()
			defer cancel()
			return errors.Join(err, c.applyNative(rollback, displayAfter, displayBefore, sleepAfter, sleepBefore))
		}
	} else {
		if changeDisplay {
			if err := c.applyDisplay(ctx, *displayBefore, *displayAfter); err != nil {
				return err
			}
		}
		if changeSleep {
			if err := c.applySleep(ctx, *sleepBefore, *sleepAfter); err != nil {
				return errors.Join(err, c.undoDisplay(displayBefore, displayAfter, changeDisplay))
			}
		}
		if err := c.saveProfile(next); err != nil {
			rollback, cancel := rollbackContext()
			defer cancel()
			if changeSleep {
				err = errors.Join(err, c.applySleep(rollback, *sleepAfter, *sleepBefore))
			}
			return errors.Join(err, c.undoDisplay(displayBefore, displayAfter, changeDisplay))
		}
	}

	if next.SleepMode != SleepAwake {
		c.inhibitor.release()
		wake = nil
	} else if c.inhibitor != wake {
		c.inhibitor.release()
	}
	c.inhibitor, c.profile, c.enabled = wake, next, next.SleepMode == SleepAwake
	committed = true
	return nil
}

func (c *Controller) undoDisplay(before, after *Display, changed bool) error {
	if !changed {
		return nil
	}
	ctx, cancel := rollbackContext()
	defer cancel()
	return c.applyDisplay(ctx, *after, *before)
}

func (c *Controller) planDisplay(ctx context.Context, next *profile, blank, batteryBlank, lock uint32) (*Display, *Display, error) {
	if next.Mode == System && c.profile.Original == nil {
		return nil, nil, nil
	}
	current, err := c.readDisplay(ctx)
	if err != nil {
		return nil, nil, err
	}
	original := *current
	if c.profile.Original != nil {
		if original.Source != c.profile.Applied.Source {
			return nil, nil, ErrPowerSource
		}
		original = restoreDisplay(*current, *c.profile.Original, *c.profile.Applied)
	}
	if next.Mode == System {
		return current, &original, nil
	}
	if (next.Mode == NativeDisplay) != current.NativeLock {
		return nil, nil, ErrUnsupported
	}
	if !current.NativeLock && ((next.Mode == Lit && !current.UnblankReady) || (next.Mode != Lit && current.UnblankEnabled)) {
		return nil, nil, ErrUnblank
	}
	wanted := *current
	wanted.BlankSeconds = blank
	if current.NativeLock {
		if wanted.Source != "AC" {
			wanted.BatteryBlankSeconds = batteryBlank
		}
	} else {
		wanted.LockSeconds, wanted.LockEnabled = lock, next.Mode != Blank
	}
	next.Original, next.Applied = &original, &wanted
	return current, &wanted, nil
}

// Keep desktop changes made outside Relay since the profile was applied.
func restoreDisplay(current, original, applied Display) Display {
	if current.BlankSeconds == applied.BlankSeconds {
		current.BlankSeconds = original.BlankSeconds
	}
	if current.BatteryBlankSeconds == applied.BatteryBlankSeconds {
		current.BatteryBlankSeconds = original.BatteryBlankSeconds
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

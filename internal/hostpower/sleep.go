package hostpower

import (
	"context"
	"errors"
)

type SleepMode string

const (
	SleepSystem SleepMode = "system"
	SleepAwake  SleepMode = "awake"
	SleepTimer  SleepMode = "timer"
)

// A zero timeout means never. The native action is retained for restoration.
type SleepSettings struct {
	ACSeconds      uint32 `json:"ac_seconds"`
	BatterySeconds uint32 `json:"battery_seconds"`
	ACAction       string `json:"ac_action,omitempty"`
	BatteryAction  string `json:"battery_action,omitempty"`
	Source         string `json:"source,omitempty"`
}

type Options struct {
	Mode                Mode      `json:"mode"`
	BlankSeconds        *uint32   `json:"blank_seconds"`
	BatteryBlankSeconds *uint32   `json:"battery_blank_seconds,omitempty"`
	LockSeconds         *uint32   `json:"lock_seconds"`
	SleepMode           SleepMode `json:"sleep_mode"`
	ACSeconds           uint32    `json:"ac_seconds"`
	BatterySeconds      uint32    `json:"battery_seconds"`
}

var ErrUnsupported = errors.New("this feature needs a supported local desktop session")

func restoreSleep(current, original, applied SleepSettings) SleepSettings {
	if current.ACAction == applied.ACAction && current.ACSeconds == applied.ACSeconds {
		current.ACAction, current.ACSeconds = original.ACAction, original.ACSeconds
	}
	if current.BatteryAction == applied.BatteryAction && current.BatterySeconds == applied.BatterySeconds {
		current.BatteryAction, current.BatterySeconds = original.BatteryAction, original.BatterySeconds
	}
	return current
}

func (c *Controller) Sleep(ctx context.Context) (*SleepSettings, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readSleep(ctx)
}

var ErrPowerSource = errors.New("restore the power plan previously used by Relay before making these changes")

func (c *Controller) planSleep(ctx context.Context, next *profile, options Options) (*SleepSettings, *SleepSettings, error) {
	if next.SleepMode != SleepTimer && c.profile.OriginalSleep == nil {
		return nil, nil, nil
	}
	current, err := c.readSleep(ctx)
	if err != nil {
		return nil, nil, err
	}
	original := *current
	if c.profile.OriginalSleep != nil {
		if original.Source != c.profile.AppliedSleep.Source {
			return nil, nil, ErrPowerSource
		}
		original = restoreSleep(*current, *c.profile.OriginalSleep, *c.profile.AppliedSleep)
	}
	if next.SleepMode != SleepTimer {
		return current, &original, nil
	}
	wanted := *current
	wanted.ACSeconds = options.ACSeconds
	if wanted.Source != "AC" {
		wanted.BatterySeconds = options.BatterySeconds
	}
	if wanted.ACAction != "" {
		wanted.ACAction, wanted.BatteryAction = sleepAction(wanted.ACSeconds), sleepAction(wanted.BatterySeconds)
	}
	next.OriginalSleep, next.AppliedSleep = &original, &wanted
	return current, &wanted, nil
}

func sleepAction(seconds uint32) string {
	if seconds == 0 {
		return "nothing"
	}
	return "suspend"
}

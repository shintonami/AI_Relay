package hostpower

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

const maxDelay = 24 * 60 * 60

type State struct {
	Platform   string         `json:"platform,omitempty"`
	SleepMode  SleepMode      `json:"sleep_mode,omitempty"`
	Sleep      *SleepSettings `json:"sleep,omitempty"`
	Mode       Mode           `json:"mode"`
	KeepAwake  bool           `json:"keep_awake"`
	Active     bool           `json:"active"`
	AwakeError bool           `json:"awake_error"`
	Display    *Display       `json:"display,omitempty"`
}

type Display struct {
	BlankSeconds        uint32 `json:"blank_seconds"`
	LockSeconds         uint32 `json:"lock_seconds"`
	LockEnabled         bool   `json:"lock_enabled"`
	UnblankEnabled      bool   `json:"unblank_enabled"`
	NativeLock          bool   `json:"native_lock,omitempty"`
	BatteryBlankSeconds uint32 `json:"battery_blank_seconds,omitempty"`
	Source              string `json:"source,omitempty"`
	UnblankReady        bool   `json:"unblank_ready"`
}

type Controller struct {
	mu           sync.Mutex
	path         string
	enabled      bool
	applyNative  func(context.Context, *Display, *Display, *SleepSettings, *SleepSettings) error
	profile      profile
	inhibitor    *inhibitor
	acquire      func() (*inhibitor, error)
	readDisplay  func(context.Context) (*Display, error)
	applyDisplay func(context.Context, Display, Display) error
	readSleep    func(context.Context) (*SleepSettings, error)
	applySleep   func(context.Context, SleepSettings, SleepSettings) error
}

type inhibitor struct {
	stop  func()
	input *os.File
	done  chan struct{}
}

func Open(configDir string) (*Controller, error) {
	controller := &Controller{path: filepath.Join(configDir, "keep-awake"), profile: profile{Mode: System, SleepMode: SleepSystem}}
	configurePlatform(controller)
	data, err := os.ReadFile(controller.path)
	if errors.Is(err, os.ErrNotExist) {
		return controller, nil
	}
	if err != nil {
		return controller, err
	}
	saved, err := decodeProfile(data)
	if err != nil {
		return controller, err
	}
	controller.enabled = saved.SleepMode == SleepAwake
	controller.profile = saved
	if controller.enabled {
		controller.inhibitor, err = controller.acquire()
	}
	return controller, err
}

func decodeProfile(data []byte) (profile, error) {
	var saved profile
	if err := json.Unmarshal(data, &saved); err != nil {
		// The first release stored only a boolean awake preference.
		var awake bool
		if legacyErr := json.Unmarshal(data, &awake); legacyErr != nil {
			return profile{}, err
		}
		saved.Mode, saved.SleepMode = System, SleepSystem
		if awake {
			saved.SleepMode = SleepAwake
		}
	}
	if saved.Mode == "awake" {
		saved.Mode, saved.SleepMode = System, SleepAwake
	}
	if saved.SleepMode == "" {
		saved.SleepMode = SleepSystem
		if saved.Mode != System {
			saved.SleepMode = SleepAwake
		}
	}
	if !saved.valid() {
		return profile{}, ErrInvalidMode
	}
	return saved, nil
}

func (c *Controller) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	active := c.inhibitor.active()
	return State{Platform: runtime.GOOS, Mode: c.profile.Mode, SleepMode: c.profile.SleepMode, KeepAwake: c.enabled, Active: active, AwakeError: c.enabled && !active}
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
	if i != nil && i.stop != nil {
		i.stop()
	} else if i != nil {
		i.input.Close()
	}
}

func (c *Controller) Display(ctx context.Context) (*Display, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readDisplay(ctx)
}

func rollbackContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

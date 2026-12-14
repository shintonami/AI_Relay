package hostpower

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type setting struct{ schema, key string }

var (
	blankDelay = setting{"org.gnome.desktop.session", "idle-delay"}
	lockDelay  = setting{"org.gnome.desktop.screensaver", "lock-delay"}
	lockScreen = setting{"org.gnome.desktop.screensaver", "lock-enabled"}
)

func configurePlatform(c *Controller) {
	c.acquire = acquireInhibitor
	c.readDisplay = readDisplay
	c.applyDisplay = func(ctx context.Context, current, wanted Display) error {
		return updateDisplay(ctx, current, wanted, gsettingsWrite)
	}
	c.readSleep = readGnomeSleep
	c.applySleep = applyGnomeSleep
}

func checkGnomeSession(ctx context.Context) error {
	session, err := exec.CommandContext(ctx, "/usr/bin/loginctl", "show-user", strconv.Itoa(os.Getuid()), "-p", "Display", "--value").Output()
	if err != nil || len(strings.TrimSpace(string(session))) == 0 {
		if isGnomeSession(ctx, "") {
			return nil
		}
		return ErrUnsupported
	}
	info, err := exec.CommandContext(ctx, "/usr/bin/loginctl", "show-session", strings.TrimSpace(string(session)),
		"-p", "Desktop", "-p", "Type", "-p", "Remote").Output()
	if err != nil {
		return err
	}
	properties := make(map[string]string)
	for _, entry := range strings.Split(strings.TrimSpace(string(info)), "\n") {
		if name, value, found := strings.Cut(entry, "="); found {
			properties[name] = value
		}
	}
	desktop := strings.ToLower(properties["Desktop"])
	if properties["Remote"] != "no" || (properties["Type"] != "wayland" && properties["Type"] != "x11") ||
		!isGnomeSession(ctx, desktop) {
		return errors.New("local GNOME session unavailable")
	}
	return nil
}

func readDisplay(ctx context.Context) (*Display, error) {
	if err := checkGnomeSession(ctx); err != nil {
		return nil, err
	}
	blank, err := getDelay(ctx, blankDelay)
	if err != nil {
		return nil, err
	}
	lock, err := getDelay(ctx, lockDelay)
	if err != nil {
		return nil, err
	}
	enabled, err := lockScreen.run(ctx, "get")
	if err != nil {
		return nil, err
	}
	display := &Display{BlankSeconds: blank, LockSeconds: lock, LockEnabled: enabled == "true"}
	display.UnblankEnabled, display.UnblankReady = unblankState(ctx)
	return display, nil
}

func isGnomeSession(ctx context.Context, desktop string) bool {
	if strings.Contains(desktop, "gnome") {
		return true
	}
	// Some display managers omit Desktop or use a vendor session name.
	cmd := exec.CommandContext(ctx, "/usr/bin/gdbus", "call", "--session",
		"--dest", "org.freedesktop.DBus", "--object-path", "/org/freedesktop/DBus",
		"--method", "org.freedesktop.DBus.NameHasOwner", "org.gnome.Shell")
	cmd.Env = gnomeEnvironment()
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "(true,)"
}

func unblankState(ctx context.Context) (enabled, ready bool) {
	const uuid = "unblank@sun.wxg@gmail.com"
	cmd := exec.CommandContext(ctx, "/usr/bin/gnome-extensions", "info", uuid)
	cmd.Env = append(gnomeEnvironment(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return false, false
	}
	var path string
	var active bool
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "Path: "); ok {
			path = value
		}
		if line == "State: ACTIVE" || line == "State: ENABLED" {
			active = true
		}
	}
	if !active || !filepath.IsAbs(path) {
		return active, false
	}
	const schema = "org.gnome.shell.extensions.unblank"
	settings := func(key string) string {
		cmd := exec.CommandContext(ctx, "/usr/bin/gsettings", "--schemadir", filepath.Join(path, "schemas"), "get", schema, key)
		cmd.Env = gnomeEnvironment()
		out, _ := cmd.Output()
		return strings.TrimSpace(string(out))
	}
	switchValue := settings("switch")
	delay := settings("time")
	return switchValue != "false", switchValue == "true" && delay == "0"
}

type writeSetting func(context.Context, setting, string) error

type settingChange struct {
	setting setting
	old     string
	value   string
}

func updateDisplay(ctx context.Context, current, wanted Display, write writeSetting) error {
	return writeGnomeSettings(ctx, write, []settingChange{
		{lockScreen, strconv.FormatBool(current.LockEnabled), strconv.FormatBool(wanted.LockEnabled)},
		{lockDelay, durationValue(current.LockSeconds), durationValue(wanted.LockSeconds)},
		{blankDelay, durationValue(current.BlankSeconds), durationValue(wanted.BlankSeconds)},
	})
}

func writeGnomeSettings(ctx context.Context, write writeSetting, changes []settingChange) error {
	for i, change := range changes {
		if change.old == change.value {
			continue
		}
		if err := write(ctx, change.setting, change.value); err != nil {
			// A cancelled command may already have reached dconf.
			rollback, cancel := rollbackContext()
			defer cancel()
			for j := i; j >= 0; j-- {
				previous := changes[j]
				if previous.old != previous.value {
					err = errors.Join(err, write(rollback, previous.setting, previous.old))
				}
			}
			return err
		}
	}
	return nil
}

func gsettingsWrite(ctx context.Context, key setting, value string) error {
	writable, err := key.run(ctx, "writable")
	if err != nil {
		return err
	}
	if writable != "true" {
		return errors.New("GNOME setting is locked: " + key.key)
	}
	if _, err := key.run(ctx, "set", value); err != nil {
		return err
	}
	saved, err := key.run(ctx, "get")
	if err != nil {
		return err
	}
	if saved != value {
		return errors.New("GNOME setting could not be verified: " + key.key)
	}
	return nil
}

func durationValue(seconds uint32) string {
	return "uint32 " + strconv.FormatUint(uint64(seconds), 10)
}

func getDelay(ctx context.Context, key setting) (uint32, error) {
	value, err := key.run(ctx, "get")
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.ParseUint(strings.TrimPrefix(value, "uint32 "), 10, 32)
	return uint32(seconds), err
}

func (key setting) run(ctx context.Context, operation string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "/usr/bin/gsettings", append([]string{operation, key.schema, key.key}, args...)...)
	// The user service can be started without a desktop environment in its environment.
	cmd.Env = gnomeEnvironment()
	output, err := cmd.Output()
	return strings.TrimSpace(string(output)), err
}

func gnomeEnvironment() []string {
	return append(os.Environ(), "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/"+strconv.Itoa(os.Getuid())+"/bus",
		"GSETTINGS_BACKEND=dconf")
}

const powerSchema = "org.gnome.settings-daemon.plugins.power"

var (
	acTimeout      = setting{powerSchema, "sleep-inactive-ac-timeout"}
	acAction       = setting{powerSchema, "sleep-inactive-ac-type"}
	batteryTimeout = setting{powerSchema, "sleep-inactive-battery-timeout"}
	batteryAction  = setting{powerSchema, "sleep-inactive-battery-type"}
)

func readGnomeSleep(ctx context.Context) (*SleepSettings, error) {
	if err := checkGnomeSession(ctx); err != nil {
		return nil, err
	}
	ac, err := readSleepTimeout(ctx, acTimeout)
	if err != nil {
		return nil, err
	}
	battery, err := readSleepTimeout(ctx, batteryTimeout)
	if err != nil {
		return nil, err
	}
	plugged, err := acAction.run(ctx, "get")
	if err != nil {
		return nil, err
	}
	unplugged, err := batteryAction.run(ctx, "get")
	if err != nil {
		return nil, err
	}
	return &SleepSettings{ACSeconds: ac, BatterySeconds: battery,
		ACAction: strings.Trim(plugged, "'"), BatteryAction: strings.Trim(unplugged, "'")}, nil
}

func readSleepTimeout(ctx context.Context, key setting) (uint32, error) {
	value, err := key.run(ctx, "get")
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.ParseUint(value, 10, 32)
	return uint32(seconds), err
}

func applyGnomeSleep(ctx context.Context, from, to SleepSettings) error {
	return writeGnomeSettings(ctx, gsettingsWrite, []settingChange{
		{acTimeout, strconv.FormatUint(uint64(from.ACSeconds), 10), strconv.FormatUint(uint64(to.ACSeconds), 10)},
		{batteryTimeout, strconv.FormatUint(uint64(from.BatterySeconds), 10), strconv.FormatUint(uint64(to.BatterySeconds), 10)},
		{acAction, "'" + from.ACAction + "'", "'" + to.ACAction + "'"},
		{batteryAction, "'" + from.BatteryAction + "'", "'" + to.BatteryAction + "'"},
	})
}

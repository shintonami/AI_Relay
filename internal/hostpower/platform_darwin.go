package hostpower

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func configurePlatform(c *Controller) {
	c.acquire = macInhibitor
	c.readDisplay = func(ctx context.Context) (*Display, error) {
		ac, battery, hasBattery, err := macPowerValues(ctx, "displaysleep")
		if err != nil {
			return nil, err
		}
		return &Display{NativeLock: true, BlankSeconds: ac, BatteryBlankSeconds: battery, Source: macSource(hasBattery)}, nil
	}
	c.readSleep = func(ctx context.Context) (*SleepSettings, error) {
		ac, battery, hasBattery, err := macPowerValues(ctx, "sleep")
		if err != nil {
			return nil, err
		}
		return &SleepSettings{ACSeconds: ac, BatterySeconds: battery, Source: macSource(hasBattery)}, nil
	}
	c.applyNative = applyMacPower
}

func macSource(hasBattery bool) string {
	if hasBattery {
		return "AC+B"
	}
	return "AC"
}

func macInhibitor() (*inhibitor, error) {
	cmd := exec.Command("/usr/bin/caffeinate", "-i", "-w", strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	select {
	case <-done:
		return nil, errors.New("macOS sleep assertion failed")
	case <-time.After(150 * time.Millisecond):
		return &inhibitor{done: done, stop: func() { _ = cmd.Process.Kill() }}, nil
	}
}

func macPowerValues(ctx context.Context, key string) (ac, battery uint32, hasBattery bool, err error) {
	out, err := exec.CommandContext(ctx, "/usr/bin/pmset", "-g", "custom").Output()
	if err != nil {
		return 0, 0, false, err
	}
	return parseMacPowerValues(string(out), key)
}

func parseMacPowerValues(out, key string) (ac, battery uint32, hasBattery bool, err error) {
	var source string
	var hasAC bool
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, ":") {
			source = line
			continue
		}
		values := strings.Fields(line)
		if len(values) != 2 || values[0] != key {
			continue
		}
		minutes, err := strconv.ParseUint(values[1], 10, 24)
		if err != nil {
			return 0, 0, false, err
		}
		switch source {
		case "AC Power:":
			ac, hasAC = uint32(minutes)*60, true
		case "Battery Power:":
			battery, hasBattery = uint32(minutes)*60, true
		}
	}
	if !hasAC {
		return 0, 0, false, ErrUnsupported
	}
	return ac, battery, hasBattery, nil
}

func applyMacPower(ctx context.Context, dFrom, dTo *Display, sFrom, sTo *SleepSettings) error {
	var forward, rollback []string
	add := func(source, key string, old, next uint32) error {
		if next == old {
			return nil
		}
		if next%60 != 0 {
			return ErrInvalidMode
		}
		label := "AC Power:"
		if source == "-b" {
			label = "Battery Power:"
		}
		verify := fmt.Sprintf(`/usr/bin/pmset -g custom | /usr/bin/awk '$0 == %q {section=1; next} /^[^[:space:]].*:$/ {section=0} section && $1 == %q && $2 == %d {found=1} END {exit !found}'`, label, key, next/60)
		forward = append(forward, fmt.Sprintf("/usr/bin/pmset %s %s %d && %s", source, key, next/60, verify))
		rollback = append(rollback, fmt.Sprintf("/usr/bin/pmset %s %s %d", source, key, old/60))
		return nil
	}
	if dTo != nil {
		if err := add("-c", "displaysleep", dFrom.BlankSeconds, dTo.BlankSeconds); err != nil {
			return err
		}
		if dTo.Source == "AC+B" {
			if err := add("-b", "displaysleep", dFrom.BatteryBlankSeconds, dTo.BatteryBlankSeconds); err != nil {
				return err
			}
		}
	}
	if sTo != nil {
		if err := add("-c", "sleep", sFrom.ACSeconds, sTo.ACSeconds); err != nil {
			return err
		}
		if sTo.Source == "AC+B" {
			if err := add("-b", "sleep", sFrom.BatterySeconds, sTo.BatterySeconds); err != nil {
				return err
			}
		}
	}
	if len(forward) == 0 {
		return nil
	}
	// Only fixed pmset arguments and validated numbers reach the shell. macOS
	// presents the administrator prompt. Relay never receives the password.
	command := strings.Join(forward, " && ") + " || { " + strings.Join(rollback, "; ") + "; exit 1; }"
	_, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", "do shell script "+strconv.Quote(command)+" with administrator privileges").Output()
	return err
}

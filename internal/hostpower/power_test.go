//go:build linux

package hostpower

import (
	"context"
	"errors"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func preparePower(t *testing.T, display *Display) *Controller {
	t.Helper()
	power, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	power.readDisplay = func(context.Context) (*Display, error) {
		snapshot := *display
		return &snapshot, nil
	}
	writeDisplay := func(_ context.Context, key setting, value string) error {
		seconds, _ := strconv.Atoi(strings.TrimPrefix(value, "uint32 "))
		switch key {
		case lockScreen:
			display.LockEnabled = value == "true"
		case lockDelay:
			display.LockSeconds = uint32(seconds)
		case blankDelay:
			display.BlankSeconds = uint32(seconds)
		}
		return nil
	}
	power.applyDisplay = func(ctx context.Context, current, wanted Display) error {
		return updateDisplay(ctx, current, wanted, writeDisplay)
	}
	return power
}

func applyTestMode(ctx context.Context, power *Controller, mode Mode, blank, lock uint32) error {
	sleep := SleepAwake
	if mode == System {
		sleep = SleepSystem
	}
	return power.Apply(ctx, Options{Mode: mode, BlankSeconds: &blank, LockSeconds: &lock, SleepMode: sleep})
}

func TestModeReleasesInhibitorAndRestoresDisplay(t *testing.T) {
	display := Display{BlankSeconds: 300, LockSeconds: 45, LockEnabled: true}
	power := preparePower(t, &display)
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()

	attempts := 0
	power.acquire = func() (*inhibitor, error) {
		attempts++
		return &inhibitor{input: writer, done: make(chan struct{})}, nil
	}
	if err := applyTestMode(t.Context(), power, Blank, 120, 0); err != nil {
		t.Fatal(err)
	}
	if display.LockEnabled || display.BlankSeconds != 120 {
		t.Fatalf("unexpected display in blank mode: %+v", display)
	}
	if err := applyTestMode(t.Context(), power, Locked, 60, 10); err != nil {
		t.Fatal(err)
	}
	if !display.LockEnabled || display.LockSeconds != 10 || attempts != 1 {
		t.Fatalf("unexpected lock settings %+v after %d acquisitions", display, attempts)
	}
	// Check that a later change made outside Relay survives restoring the system mode.
	display.LockSeconds = 20
	if err := applyTestMode(t.Context(), power, System, 0, 0); err != nil {
		t.Fatal(err)
	}
	if want := (Display{BlankSeconds: 300, LockSeconds: 20, LockEnabled: true}); display != want {
		t.Fatalf("display = %+v, want %+v", display, want)
	}
	var byteRead [1]byte
	if n, err := reader.Read(byteRead[:]); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("inhibitor still held: read %d bytes, err %v", n, err)
	}
	if state := power.State(); state != (State{Platform: "linux", Mode: System, SleepMode: SleepSystem}) {
		t.Fatalf("unexpected state after disabling: %+v", state)
	}
}

func TestLitModeRequiresUnblank(t *testing.T) {
	display := Display{BlankSeconds: 300, LockSeconds: 45}
	power := preparePower(t, &display)
	power.acquire = func() (*inhibitor, error) {
		reader, writer, err := os.Pipe()
		if err != nil {
			return nil, err
		}
		t.Cleanup(func() { reader.Close(); writer.Close() })
		return &inhibitor{input: writer, done: make(chan struct{})}, nil
	}
	if err := applyTestMode(t.Context(), power, Lit, 60, 0); !errors.Is(err, ErrUnblank) {
		t.Fatalf("got %v, want missing Unblank error", err)
	}
	if state := power.State(); state != (State{Platform: "linux", Mode: System, SleepMode: SleepSystem}) {
		t.Fatalf("unexpected state: %+v", state)
	}
	display.UnblankEnabled, display.UnblankReady = true, true
	if err := applyTestMode(t.Context(), power, Lit, 60, 0); err != nil {
		t.Fatal(err)
	}
	if !display.LockEnabled || display.LockSeconds != 0 || display.BlankSeconds != 60 {
		t.Fatalf("unexpected display in lit mode: %+v", display)
	}
}

func TestDisplayTimersRestorePreviousValuesOnError(t *testing.T) {
	current := Display{BlankSeconds: 300, LockSeconds: 45}
	wanted := Display{BlankSeconds: 120, LockEnabled: true}
	var calls []string
	err := updateDisplay(t.Context(), current, wanted, func(_ context.Context, key setting, value string) error {
		calls = append(calls, key.key+" "+value)
		if key == blankDelay && value == "uint32 120" {
			return os.ErrPermission
		}
		return nil
	})
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("got %v, want permission error", err)
	}
	want := []string{"lock-enabled true", "lock-delay uint32 0", "idle-delay uint32 120",
		"idle-delay uint32 300", "lock-delay uint32 45", "lock-enabled false"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("got %v, want %v", calls, want)
	}
}

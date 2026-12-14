package hostpower

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestLegacyAwakeSettingUsesSystemDisplay(t *testing.T) {
	for _, enabled := range []string{"true", `{"mode":"awake"}`} {
		saved, err := decodeProfile([]byte(enabled))
		if err != nil || saved.Mode != System || saved.SleepMode != SleepAwake {
			t.Fatalf("legacy config %q yielded %+v: %v", enabled, saved, err)
		}
	}
}

func TestSleepTimerRestoresOnlyRelayChanges(t *testing.T) {
	dir := t.TempDir()
	power, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	live := SleepSettings{ACSeconds: 900, BatterySeconds: 600, ACAction: "nothing", BatteryAction: "suspend"}
	attachTestSleep := func(power *Controller) {
		power.readSleep = func(context.Context) (*SleepSettings, error) {
			copy := live
			return &copy, nil
		}
		power.applyNative = nil
		power.applySleep = func(_ context.Context, _, next SleepSettings) error {
			live = next
			return nil
		}
	}
	attachTestSleep(power)
	zero := uint32(0)
	options := Options{Mode: System, BlankSeconds: &zero, LockSeconds: &zero,
		SleepMode: SleepTimer, ACSeconds: 1800, BatterySeconds: 0}
	if err := power.Apply(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	if live.ACAction != "suspend" || live.ACSeconds != 1800 || live.BatteryAction != "nothing" {
		t.Fatalf("timer not applied: %+v", live)
	}
	power, err = Open(dir)
	if err != nil || power.State().SleepMode != SleepTimer {
		t.Fatalf("timer profile did not survive a restart: %v", err)
	}
	attachTestSleep(power)
	live.BatterySeconds = 1200
	options.SleepMode = SleepSystem
	if err := power.Apply(t.Context(), options); err != nil {
		t.Fatal(err)
	}
	if live.ACSeconds != 900 || live.ACAction != "nothing" || live.BatterySeconds != 1200 {
		t.Fatalf("original settings or newer user changes lost: %+v", live)
	}
}

func TestHostPowerRollsBackDisplayWhenSleepWriteFails(t *testing.T) {
	power, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initial := Display{BlankSeconds: 300, LockEnabled: true}
	live := initial
	power.applyNative = nil
	power.readDisplay = func(context.Context) (*Display, error) {
		copy := live
		return &copy, nil
	}
	power.applyDisplay = func(_ context.Context, _, wanted Display) error { live = wanted; return nil }
	power.readSleep = func(context.Context) (*SleepSettings, error) { return &SleepSettings{ACSeconds: 900}, nil }
	power.applySleep = func(context.Context, SleepSettings, SleepSettings) error { return os.ErrPermission }
	blank, lock := uint32(60), uint32(0)
	options := Options{Mode: Locked, BlankSeconds: &blank, LockSeconds: &lock, SleepMode: SleepTimer, ACSeconds: 1800}
	if err := power.Apply(t.Context(), options); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected settings write failure, got %v", err)
	}
	if live != initial || power.State().SleepMode != SleepSystem {
		t.Fatalf("partial settings survived: display %+v, state %+v", live, power.State())
	}
}

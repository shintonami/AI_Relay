package hostpower

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	powerAPI          = windows.NewLazySystemDLL("powrprof.dll")
	getPlan           = powerAPI.NewProc("PowerGetActiveScheme")
	setPlan           = powerAPI.NewProc("PowerSetActiveScheme")
	readAC            = powerAPI.NewProc("PowerReadACValueIndex")
	readDC            = powerAPI.NewProc("PowerReadDCValueIndex")
	writeAC           = powerAPI.NewProc("PowerWriteACValueIndex")
	writeDC           = powerAPI.NewProc("PowerWriteDCValueIndex")
	setExecutionState = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")
	localFree         = windows.NewLazySystemDLL("kernel32.dll").NewProc("LocalFree")
	videoGroup        = powerGUID("{7516B95F-F776-4464-8C53-06167F40CC99}")
	videoIdle         = powerGUID("{3C0BC021-C8A8-4E07-A973-6B14CBCB2B7E}")
	sleepGroup        = powerGUID("{238C9FA8-0AAD-41ED-83F4-97BE242C8F20}")
	sleepIdle         = powerGUID("{29F6C1DB-86DA-48C5-9FDB-F2B67B1F44DA}")
)

func configurePlatform(c *Controller) {
	c.acquire = windowsInhibitor
	c.readDisplay = func(context.Context) (*Display, error) {
		plan, ac, battery, err := readPowerPlan(&videoGroup, &videoIdle)
		if err != nil {
			return nil, err
		}
		return &Display{NativeLock: true, Source: plan, BlankSeconds: ac, BatteryBlankSeconds: battery}, nil
	}
	c.readSleep = func(context.Context) (*SleepSettings, error) {
		plan, ac, battery, err := readPowerPlan(&sleepGroup, &sleepIdle)
		if err != nil {
			return nil, err
		}
		return &SleepSettings{Source: plan, ACSeconds: ac, BatterySeconds: battery}, nil
	}
	c.applyNative = applyWindowsPower
}

func powerGUID(value string) windows.GUID {
	id, err := windows.GUIDFromString(value)
	if err != nil {
		panic(err)
	}
	return id
}

func activePlan() (windows.GUID, error) {
	var ptr *windows.GUID
	ret, _, _ := getPlan.Call(0, uintptr(unsafe.Pointer(&ptr)))
	if ret != 0 {
		return windows.GUID{}, windows.Errno(ret)
	}
	id := *ptr
	localFree.Call(uintptr(unsafe.Pointer(ptr)))
	return id, nil
}

func readPowerPlan(group, setting *windows.GUID) (string, uint32, uint32, error) {
	id, err := activePlan()
	if err != nil {
		return "", 0, 0, err
	}
	var ac, battery uint32
	for _, source := range []struct {
		api   *windows.LazyProc
		value *uint32
	}{{readAC, &ac}, {readDC, &battery}} {
		ret, _, _ := source.api.Call(0, uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(group)),
			uintptr(unsafe.Pointer(setting)), uintptr(unsafe.Pointer(source.value)))
		if ret != 0 {
			return "", 0, 0, windows.Errno(ret)
		}
	}
	return id.String(), ac, battery, nil
}

func applyWindowsPower(ctx context.Context, dFrom, dTo *Display, sFrom, sTo *SleepSettings) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	id, err := activePlan()
	if err != nil {
		return err
	}
	type change struct {
		api            *windows.LazyProc
		group, setting *windows.GUID
		old, next      uint32
	}
	var changes []change
	add := func(plan string, group, setting *windows.GUID, oldAC, nextAC, oldDC, nextDC uint32) error {
		if plan != id.String() {
			return ErrPowerSource
		}
		if oldAC != nextAC {
			changes = append(changes, change{writeAC, group, setting, oldAC, nextAC})
		}
		if oldDC != nextDC {
			changes = append(changes, change{writeDC, group, setting, oldDC, nextDC})
		}
		return nil
	}
	if dTo != nil {
		if err := add(dTo.Source, &videoGroup, &videoIdle, dFrom.BlankSeconds, dTo.BlankSeconds, dFrom.BatteryBlankSeconds, dTo.BatteryBlankSeconds); err != nil {
			return err
		}
	}
	if sTo != nil {
		if err := add(sTo.Source, &sleepGroup, &sleepIdle, sFrom.ACSeconds, sTo.ACSeconds, sFrom.BatterySeconds, sTo.BatterySeconds); err != nil {
			return err
		}
	}
	write := func(change change, value uint32) error {
		ret, _, _ := change.api.Call(0, uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(change.group)),
			uintptr(unsafe.Pointer(change.setting)), uintptr(value))
		if ret != 0 {
			return windows.Errno(ret)
		}
		return nil
	}
	commit := func() error {
		current, err := activePlan()
		if err != nil {
			return err
		}
		if current != id {
			return ErrPowerSource
		}
		ret, _, _ := setPlan.Call(0, uintptr(unsafe.Pointer(&id)))
		if ret != 0 {
			return windows.Errno(ret)
		}
		return nil
	}
	for i, change := range changes {
		if err := write(change, change.next); err != nil {
			for _, previous := range changes[:i] {
				err = errors.Join(err, write(previous, previous.old))
			}
			return err
		}
	}
	if err := commit(); err != nil {
		for _, change := range changes {
			err = errors.Join(err, write(change, change.old))
		}
		return err
	}
	return nil
}

func windowsInhibitor() (*inhibitor, error) {
	const continuous = 0x80000000
	const systemRequired = 1
	ready := make(chan error, 1)
	done := make(chan struct{})
	stop := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		if ret, _, err := setExecutionState.Call(continuous | systemRequired); ret == 0 {
			ready <- fmt.Errorf("Windows sleep assertion failed: %w", err)
			return
		}
		ready <- nil
		<-stop
		setExecutionState.Call(continuous)
	}()
	if err := <-ready; err != nil {
		return nil, err
	}
	return &inhibitor{done: done, stop: func() { close(stop); <-done }}, nil
}

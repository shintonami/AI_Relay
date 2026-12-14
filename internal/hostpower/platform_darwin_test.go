package hostpower

import "testing"

func TestParseMacPowerValues(t *testing.T) {
	const values = `Battery Power:
 sleep 10
 displaysleep 5
AC Power:
 disksleep 10
 sleep 0
 displaysleep 30
UPS Power:
 sleep 1
`
	ac, battery, hasBattery, err := parseMacPowerValues(values, "sleep")
	if err != nil || ac != 0 || !hasBattery || battery != 600 {
		t.Fatalf("sleep: AC %d, battery %d (%v), err %v", ac, battery, hasBattery, err)
	}
	ac, battery, hasBattery, err = parseMacPowerValues("AC Power:\n displaysleep 5\n", "displaysleep")
	if err != nil || ac != 300 || hasBattery || battery != 0 {
		t.Fatalf("desktop display: AC %d, battery %d (%v), err %v", ac, battery, hasBattery, err)
	}
}

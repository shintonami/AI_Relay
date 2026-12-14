package gateway

import "testing"

func TestStableUpdateVersions(t *testing.T) {
	current, ok := stableVersion("1.0.0")
	if !ok {
		t.Fatal("could not parse installed version")
	}
	for _, test := range []struct {
		tag    string
		valid  bool
		update bool
	}{
		{"v1.0.0", true, false},
		{"v0.9.9", true, false},
		{"v1.0.10", true, true},
		{"v1.1.0", true, true},
		{"v2.0.0", true, true},
		{"v2.0.0-rc.1", false, false},
		{"v2.0.0/../other", false, false},
	} {
		version, ok := stableVersion(test.tag)
		if ok != test.valid || (ok && newerVersion(current, version) != test.update) {
			t.Errorf("unexpected update result for %q", test.tag)
		}
	}
}

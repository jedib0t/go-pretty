package progress

import "testing"

func TestIndeterminateNegativeTotal(t *testing.T) {
	tracker := Tracker{Total: -1}
	if !tracker.IsIndeterminate() {
		t.Fatal("negative total should be indeterminate")
	}
	tracker.Increment(1)
	if !tracker.IsIndeterminate() {
		t.Fatal("starting a tracker should preserve an unknown total")
	}
	tracker.UpdateTotal(10)
	if tracker.IsIndeterminate() {
		t.Fatal("expected a known total")
	}
}

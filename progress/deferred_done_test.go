package progress

import "testing"

func TestDeferredStartAfterCompletion(t *testing.T) {
	tracker := Tracker{DeferStart: true}
	tracker.MarkAsErrored()
	tracker.Start()
	if !tracker.IsDone() || !tracker.IsErrored() {
		t.Fatal("Start reopened a failed tracker")
	}
	tracker.Reset()
	tracker.Start()
	if !tracker.IsStarted() || tracker.IsDone() {
		t.Fatal("expected a new run after Reset")
	}
}

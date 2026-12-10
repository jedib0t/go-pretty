package progress

import (
	"io"
	"testing"
)

// BenchmarkProgress_Render measures rendering one frame of the active
// trackers, without waiting on the update ticker of Render().
func BenchmarkProgress_Render(b *testing.B) {
	p := &Progress{}
	p.SetOutputWriter(io.Discard)
	for _, tracker := range []*Tracker{
		{Message: "Calculating Total   # 1", Total: 1000, Units: UnitsDefault},
		{Message: "Downloading File    # 2", Total: 1000, Units: UnitsBytes},
		{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar},
	} {
		p.AppendTracker(tracker)
		tracker.Increment(tracker.Total / 2) // half done: stays active
	}
	p.initForRender()
	lastRenderLength := p.renderTrackers(0) // moves the trackers to active

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lastRenderLength = p.renderTrackers(lastRenderLength)
	}
}

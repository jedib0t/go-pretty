package progress

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTracker_ETA(t *testing.T) {
	timeDelayUnit := time.Microsecond * 100
	timeDelay := timeDelayUnit * 25

	t.Run("without expected duration", func(t *testing.T) {
		tracker := Tracker{}
		assert.Equal(t, time.Duration(0), tracker.ETA())

		tracker.Total = 100
		tracker.start()
		assert.Equal(t, time.Duration(0), tracker.ETA())
		time.Sleep(timeDelay)
		tracker.Increment(50)
		assert.NotEqual(t, time.Duration(0), tracker.ETA())
		tracker.Increment(50)
		assert.Equal(t, time.Duration(0), tracker.ETA())
	})

	t.Run("with expected duration", func(t *testing.T) {
		tracker := Tracker{Total: 100, ExpectedDuration: timeDelay}
		tracker.start()
		assert.True(t, tracker.ETA() <= tracker.ExpectedDuration)
		time.Sleep(timeDelay)
		tracker.Increment(50)
		assert.NotEqual(t, time.Duration(0), tracker.ETA())
		tracker.Increment(50)
		assert.Equal(t, time.Duration(0), tracker.ETA())
	})

	t.Run("finished before expected duration", func(t *testing.T) {
		tracker := Tracker{Total: 2, ExpectedDuration: time.Hour}
		tracker.Increment(1)
		assert.Positive(t, tracker.ETA())

		tracker.Increment(1)
		assert.Equal(t, time.Duration(0), tracker.ETA())
	})

	t.Run("fractional percent", func(t *testing.T) {
		// at a steady rate of 1 unit per second, the ETA is the number of units
		// that are left, in seconds; the percentage done must not be truncated
		// to a whole number when estimating it
		for _, tc := range []struct {
			value int64
			total int64
		}{
			{value: 19, total: 1000},     // 1.9% done
			{value: 5, total: 1000},      // 0.5% done
			{value: 150, total: 10000},   // 1.5% done
			{value: 995, total: 1000},    // 99.5% done
			{value: 1, total: 1_000_000}, // 0.0001% done
		} {
			t.Run(fmt.Sprintf("%d of %d", tc.value, tc.total), func(t *testing.T) {
				tracker := Tracker{Total: tc.total}
				tracker.start()
				tracker.Increment(tc.value)
				tracker.timeStart = time.Now().Add(-time.Duration(tc.value) * time.Second)

				expected := time.Duration(tc.total-tc.value) * time.Second
				assert.InEpsilon(t, expected.Seconds(), tracker.ETA().Seconds(), 0.01)
			})
		}
	})

	t.Run("min ETA", func(t *testing.T) {
		// the minimum ETA (set on the overall tracker) holds even when there is
		// nothing to estimate from
		tracker := Tracker{Total: 1000}
		tracker.start()
		tracker.minETA = time.Minute
		tracker.timeStart = time.Now().Add(-time.Hour)
		assert.Equal(t, time.Minute, tracker.ETA())

		// ... and when the estimate is lower than it
		tracker.Increment(999)
		assert.Equal(t, time.Minute, tracker.ETA())

		// ... but not when the estimate is higher than it
		tracker.SetValue(500)
		tracker.timeStart = time.Now().Add(-time.Hour)
		assert.InEpsilon(t, time.Hour.Seconds(), tracker.ETA().Seconds(), 0.01)
	})

	t.Run("too long", func(t *testing.T) {
		// an estimate that does not fit in a time.Duration is as good as none
		tracker := Tracker{Total: 1_000_000_000_000_000_000}
		tracker.start()
		tracker.Increment(1)
		tracker.timeStart = time.Now().Add(-time.Hour)
		assert.Equal(t, time.Duration(0), tracker.ETA())

		tracker.minETA = time.Minute
		assert.Equal(t, time.Minute, tracker.ETA())
	})

	t.Run("unknown total", func(t *testing.T) {
		tracker := Tracker{Total: -1}
		tracker.start()
		tracker.Increment(1_000_000)
		tracker.timeStart = time.Now().Add(-time.Minute)
		assert.Equal(t, time.Duration(0), tracker.ETA())

		tracker.minETA = time.Minute
		assert.Equal(t, time.Minute, tracker.ETA())
	})
}

func TestTracker_Increment(t *testing.T) {
	tracker := Tracker{Total: 100}
	assert.Equal(t, int64(0), tracker.value)
	assert.Equal(t, int64(100), tracker.Total)

	tracker.Increment(10)
	assert.Equal(t, int64(10), tracker.value)
	assert.Equal(t, int64(100), tracker.Total)

	tracker.Increment(100)
	assert.Equal(t, int64(110), tracker.value)
	assert.Equal(t, int64(110), tracker.Total)
	assert.False(t, tracker.timeStop.IsZero())
	assert.True(t, tracker.IsDone())
}

func TestTracker_IncrementWithError(t *testing.T) {
	tracker := Tracker{Total: 100}
	assert.Equal(t, int64(0), tracker.value)
	assert.Equal(t, int64(100), tracker.Total)
	assert.False(t, tracker.IsErrored())

	tracker.IncrementWithError(10)
	assert.Equal(t, int64(10), tracker.value)
	assert.Equal(t, int64(100), tracker.Total)
	assert.True(t, tracker.IsErrored())

	tracker.IncrementWithError(100)
	assert.Equal(t, int64(110), tracker.value)
	assert.Equal(t, int64(110), tracker.Total)
	assert.False(t, tracker.timeStop.IsZero())
	assert.True(t, tracker.IsErrored())
	assert.True(t, tracker.IsDone())
}

func TestTracker_IsDone(t *testing.T) {
	tracker := Tracker{Total: 10}
	assert.False(t, tracker.IsDone())

	tracker.Increment(10)
	assert.True(t, tracker.IsDone())
}

func TestTracker_IsIndeterminate(t *testing.T) {
	tracker := Tracker{Total: 10}
	assert.False(t, tracker.IsIndeterminate())

	tracker.Total = 0
	assert.True(t, tracker.IsIndeterminate())
}

func TestTracker_IsStarted(t *testing.T) {
	tracker := Tracker{DeferStart: true}
	assert.False(t, tracker.IsStarted())
	tracker.Start()
	assert.True(t, tracker.IsStarted())

	tracker = Tracker{DeferStart: true}
	assert.False(t, tracker.IsStarted())
	tracker.Increment(1)
	assert.True(t, tracker.IsStarted())

	tracker = Tracker{DeferStart: true}
	assert.False(t, tracker.IsStarted())
	tracker.IncrementWithError(1)
	assert.True(t, tracker.IsStarted())

	tracker = Tracker{DeferStart: true}
	assert.False(t, tracker.IsStarted())
	tracker.SetValue(1)
	assert.True(t, tracker.IsStarted())
}

func TestTracker_MarkAsDone(t *testing.T) {
	tracker := Tracker{}
	assert.False(t, tracker.IsDone())
	assert.False(t, tracker.IsErrored())
	assert.True(t, tracker.timeStop.IsZero())

	tracker.MarkAsDone()
	assert.True(t, tracker.IsDone())
	assert.False(t, tracker.IsErrored())
	assert.False(t, tracker.timeStop.IsZero())

	tracker.MarkAsErrored()
	assert.True(t, tracker.IsDone())
	assert.False(t, tracker.IsErrored())
	assert.False(t, tracker.timeStop.IsZero())
}

func TestTracker_MarkAsError(t *testing.T) {
	tracker := Tracker{}
	assert.False(t, tracker.IsDone())
	assert.False(t, tracker.IsErrored())
	assert.True(t, tracker.timeStop.IsZero())

	tracker.MarkAsErrored()
	assert.True(t, tracker.IsDone())
	assert.True(t, tracker.IsErrored())
	assert.False(t, tracker.timeStop.IsZero())

	tracker.MarkAsDone()
	assert.True(t, tracker.IsDone())
	assert.True(t, tracker.IsErrored())
	assert.False(t, tracker.timeStop.IsZero())
}

func TestTracker_PercentDone(t *testing.T) {
	tracker := Tracker{}
	assert.Equal(t, 0.00, tracker.PercentDone())

	tracker.Total = 100
	assert.Equal(t, 0.00, tracker.PercentDone())

	for idx := 1; idx <= 100; idx++ {
		tracker.Increment(1)
		assert.Equal(t, float64(idx), tracker.PercentDone())
	}
}

func TestTracker_overallProgress(t *testing.T) {
	tracker := Tracker{Total: 100}
	assert.Equal(t, int64(0), tracker.overallProgress())

	tracker.Increment(50)
	assert.Equal(t, int64(overallTrackerUnits/2), tracker.overallProgress())

	tracker.Increment(50)
	assert.Equal(t, int64(overallTrackerUnits), tracker.overallProgress())

	// AutoStopDisabled lets the value pass the total; overall progress still
	// counts the tracker as one full share
	over := Tracker{Total: 100, AutoStopDisabled: true}
	over.Increment(150)
	assert.Equal(t, 150.0, over.PercentDone())
	assert.Equal(t, int64(overallTrackerUnits), over.overallProgress())
	over.Increment(150)
	assert.Equal(t, 300.0, over.PercentDone())
	assert.Equal(t, int64(overallTrackerUnits), over.overallProgress())

	// indeterminate trackers (unknown total) contribute nothing
	indeterminate := Tracker{}
	indeterminate.Increment(10)
	assert.Equal(t, 0.0, indeterminate.PercentDone())
	assert.Equal(t, int64(0), indeterminate.overallProgress())

	// a negative value stays negative; only the upper bound is capped
	negative := Tracker{Total: 100, AutoStopDisabled: true}
	negative.Increment(-25)
	assert.Equal(t, -25.0, negative.PercentDone())
	assert.Equal(t, int64(-overallTrackerUnits/4), negative.overallProgress())
}

func TestTracker_Reset(t *testing.T) {
	tracker := Tracker{Total: 100}
	assert.False(t, tracker.done)
	assert.Equal(t, time.Time{}, tracker.timeStart)
	assert.Equal(t, time.Time{}, tracker.timeStop)
	assert.Equal(t, int64(0), tracker.value)

	tracker.start()
	tracker.Increment(tracker.Total)
	tracker.stop()
	assert.True(t, tracker.done)
	assert.NotEqual(t, time.Time{}, tracker.timeStart)
	assert.NotEqual(t, time.Time{}, tracker.timeStop)
	assert.Equal(t, tracker.Total, tracker.value)

	tracker.Reset()
	assert.False(t, tracker.done)
	assert.Equal(t, time.Time{}, tracker.timeStart)
	assert.Equal(t, time.Time{}, tracker.timeStop)
	assert.Equal(t, int64(0), tracker.value)
}

func TestTracker_SetValue(t *testing.T) {
	tracker := Tracker{Total: 100}
	assert.Equal(t, int64(0), tracker.value)
	assert.False(t, tracker.done)

	tracker.SetValue(5)
	assert.Equal(t, int64(5), tracker.value)
	assert.False(t, tracker.done)

	tracker.SetValue(tracker.Total)
	assert.Equal(t, tracker.Total, tracker.value)
	assert.True(t, tracker.done)
}

func TestTracker_Start_Concurrent(t *testing.T) {
	tracker := Tracker{Total: 100}

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			tracker.Start()
		}()
		go func() {
			defer wg.Done()
			tracker.Increment(1)
		}()
	}
	wg.Wait()

	assert.True(t, tracker.IsStarted())
	assert.Equal(t, int64(2), tracker.Value())
}

func TestTracker_UpdateMessage(t *testing.T) {
	tracker := Tracker{Message: "foo"}
	assert.Equal(t, "foo", tracker.message())

	tracker.UpdateMessage("bar")
	assert.Equal(t, "bar", tracker.message())
}

func TestTracker_UpdateTotal(t *testing.T) {
	tracker := Tracker{Total: 100}
	assert.False(t, tracker.IsDone())
	tracker.SetValue(100)
	assert.True(t, tracker.IsDone())

	tracker.UpdateTotal(101)
	assert.False(t, tracker.IsDone())
	tracker.SetValue(101)
	assert.True(t, tracker.IsDone())

	tracker.UpdateTotal(100)
	assert.True(t, tracker.IsDone())
	tracker.SetValue(100)
	assert.True(t, tracker.IsDone())

	// the same total again leaves it done
	tracker.UpdateTotal(100)
	assert.True(t, tracker.IsDone())

	// lowering the total to the value already reached completes the tracker
	tracker2 := Tracker{Total: 100}
	tracker2.SetValue(50)
	assert.False(t, tracker2.IsDone())
	tracker2.UpdateTotal(50)
	assert.True(t, tracker2.IsDone())

	// ... unless auto-stop is disabled
	tracker3 := Tracker{Total: 100, AutoStopDisabled: true}
	tracker3.SetValue(50)
	tracker3.UpdateTotal(50)
	assert.False(t, tracker3.IsDone())
}

func TestTracker_Value(t *testing.T) {
	tracker := Tracker{}
	assert.Equal(t, int64(0), tracker.value)
	assert.Equal(t, int64(0), tracker.Value())

	tracker.SetValue(5)
	assert.Equal(t, int64(5), tracker.value)
	assert.Equal(t, int64(5), tracker.Value())
}

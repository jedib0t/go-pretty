package progress

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/stretchr/testify/assert"
)

var (
	trackerIncrementInterval = time.Millisecond * 2
	renderUpdateFrequency    = time.Microsecond * 500
	renderWaitTime           = time.Millisecond * 5
)

type outputWriter struct {
	Text strings.Builder
	mu   sync.Mutex
}

func (w *outputWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Text.Write(p)
}

func (w *outputWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Text.String()
}

func generateWriter() Writer {
	pw := NewWriter()
	pw.SetAutoStop(false)
	pw.SetNumTrackersExpected(1)
	pw.SetSortBy(SortByNone)
	pw.SetStyle(StyleDefault)
	pw.SetTrackerLength(25)
	pw.SetTrackerPosition(PositionRight)
	pw.SetUpdateFrequency(renderUpdateFrequency)
	pw.Style().Colors = StyleColors{}
	pw.Style().Options = StyleOptionsDefault
	pw.Style().Visibility.Percentage = true
	pw.Style().Visibility.Time = true
	pw.Style().Visibility.Tracker = true
	pw.Style().Visibility.TrackerOverall = false
	pw.Style().Visibility.Value = true
	return pw
}

func trackSomething(pw Writer, tracker *Tracker) {
	incrementPerCycle := tracker.Total / 3

	pw.AppendTracker(tracker)

	c := time.Tick(trackerIncrementInterval)
	for !tracker.IsDone() {
		<-c
		if tracker.value+incrementPerCycle > tracker.Total {
			tracker.Increment(tracker.Total - tracker.value)
		} else {
			tracker.Increment(incrementPerCycle)
		}
	}
}

func trackSomethingDeferred(pw Writer, tracker *Tracker) {
	incrementPerCycle := tracker.Total / 3
	tracker.DeferStart = true

	pw.AppendTracker(tracker)
	skip := true

	c := time.Tick(trackerIncrementInterval)
	for !tracker.IsDone() {
		<-c
		if skip {
			skip = false
		} else if tracker.value+incrementPerCycle > tracker.Total {
			tracker.Increment(tracker.Total - tracker.value)
		} else {
			tracker.Increment(incrementPerCycle)
		}
	}
}

func trackSomethingErrored(pw Writer, tracker *Tracker) {
	incrementPerCycle := tracker.Total / 3
	total := tracker.Total
	tracker.Total = 0

	pw.AppendTracker(tracker)

	c := time.Tick(trackerIncrementInterval)
	for !tracker.IsDone() {
		<-c
		if tracker.value+incrementPerCycle > total {
			tracker.MarkAsErrored()
		} else {
			tracker.IncrementWithError(incrementPerCycle)
		}
	}
}

func trackSomethingIndeterminate(pw Writer, tracker *Tracker) {
	incrementPerCycle := tracker.Total / 3
	total := tracker.Total
	tracker.Total = 0

	pw.AppendTracker(tracker)

	c := time.Tick(trackerIncrementInterval)
	for !tracker.IsDone() {
		<-c
		if tracker.value+incrementPerCycle > total {
			tracker.Increment(total - tracker.value)
		} else {
			tracker.Increment(incrementPerCycle)
		}
		if tracker.Value() >= total {
			tracker.MarkAsDone()
		}
	}
}

func renderAndWait(pw Writer, autoStop bool) {
	go pw.Render()
	go pw.Render() // this call should be a no-op
	time.Sleep(renderWaitTime)
	for pw.IsRenderInProgress() {
		if pw.LengthActive() == 0 {
			break
		}
		time.Sleep(renderWaitTime)
	}
	if !autoStop {
		pw.Stop()
	}
}

func showOutputOnFailure(t *testing.T, out string) {
	if t.Failed() {
		lines := strings.Split(out, "\n")
		sort.Strings(lines)
		for _, line := range lines {
			fmt.Printf("%#v,\n", line)
		}
	}
}

func TestProgress_generateTrackerStr(t *testing.T) {
	pw := Progress{}
	pw.Style().Chars = StyleChars{
		BoxLeft:    "",
		BoxRight:   "",
		Finished:   "#",
		Finished25: "1",
		Finished50: "2",
		Finished75: "3",
		Unfinished: ".",
	}

	expectedTrackerStrMap := map[int64]string{
		0:   "..........",
		1:   "..........",
		2:   "..........",
		3:   "1.........",
		4:   "1.........",
		5:   "2.........",
		6:   "2.........",
		7:   "2.........",
		8:   "3.........",
		9:   "3.........",
		10:  "#.........",
		11:  "#.........",
		12:  "#.........",
		13:  "#1........",
		14:  "#1........",
		15:  "#2........",
		16:  "#2........",
		17:  "#2........",
		18:  "#3........",
		19:  "#3........",
		20:  "##........",
		21:  "##........",
		22:  "##........",
		23:  "##1.......",
		24:  "##1.......",
		25:  "##2.......",
		26:  "##2.......",
		27:  "##2.......",
		28:  "##3.......",
		29:  "##3.......",
		30:  "###.......",
		31:  "###.......",
		32:  "###.......",
		33:  "###1......",
		34:  "###1......",
		35:  "###2......",
		36:  "###2......",
		37:  "###2......",
		38:  "###3......",
		39:  "###3......",
		40:  "####......",
		41:  "####......",
		42:  "####......",
		43:  "####1.....",
		44:  "####1.....",
		45:  "####2.....",
		46:  "####2.....",
		47:  "####2.....",
		48:  "####3.....",
		49:  "####3.....",
		50:  "#####.....",
		51:  "#####.....",
		52:  "#####.....",
		53:  "#####1....",
		54:  "#####1....",
		55:  "#####2....",
		56:  "#####2....",
		57:  "#####2....",
		58:  "#####3....",
		59:  "#####3....",
		60:  "######....",
		61:  "######....",
		62:  "######....",
		63:  "######1...",
		64:  "######1...",
		65:  "######2...",
		66:  "######2...",
		67:  "######2...",
		68:  "######3...",
		69:  "######3...",
		70:  "#######...",
		71:  "#######...",
		72:  "#######...",
		73:  "#######1..",
		74:  "#######1..",
		75:  "#######2..",
		76:  "#######2..",
		77:  "#######2..",
		78:  "#######3..",
		79:  "#######3..",
		80:  "########..",
		81:  "########..",
		82:  "########..",
		83:  "########1.",
		84:  "########1.",
		85:  "########2.",
		86:  "########2.",
		87:  "########2.",
		88:  "########3.",
		89:  "########3.",
		90:  "#########.",
		91:  "#########.",
		92:  "#########.",
		93:  "#########1",
		94:  "#########1",
		95:  "#########2",
		96:  "#########2",
		97:  "#########2",
		98:  "#########3",
		99:  "#########3",
		100: "##########",
	}

	finalOutput := strings.Builder{}
	tr := Tracker{Total: 100}
	for value := int64(0); value <= 100; value++ {
		tr.value = value
		actualStr := pw.generateTrackerStr(&tr, 10, renderHint{})
		if expectedStr, ok := expectedTrackerStrMap[value]; ok {
			assert.Equal(t, expectedStr, actualStr, "value=%d", value)
		}
		finalOutput.WriteString(fmt.Sprintf(" %d: \"%s\",\n", value, actualStr))
	}
	if t.Failed() {
		fmt.Println(finalOutput.String())
	}

	// a quarter and three quarters of a dot, just at the marks
	tr = Tracker{Total: 40}
	tr.value = 1
	assert.Equal(t, "1.........", pw.generateTrackerStr(&tr, 10, renderHint{}))
	tr.value = 3
	assert.Equal(t, "3.........", pw.generateTrackerStr(&tr, 10, renderHint{}))
	// a tracker that has started and reached its total is full, and not
	// indeterminate
	tr.timeStart = time.Now()
	tr.value = 40
	assert.Equal(t, "##########", pw.generateTrackerStr(&tr, 10, renderHint{}))
}

func TestProgress_generateTrackerStr_Indeterminate(t *testing.T) {
	pw := Progress{}
	pw.Style().Chars = StyleChars{
		BoxLeft:       "",
		BoxRight:      "",
		Finished:      "#",
		Finished25:    "1",
		Finished50:    "2",
		Finished75:    "3",
		Indeterminate: indeterminateIndicatorMovingBackAndForth("<=>"),
		Unfinished:    ".",
	}

	expectedTrackerStrMap := map[int64]string{
		-1: "..........",
		0:  "<=>.......",
		1:  ".<=>......",
		2:  "..<=>.....",
		3:  "...<=>....",
		4:  "....<=>...",
		5:  ".....<=>..",
		6:  "......<=>.",
		7:  ".......<=>",
		8:  "......<=>.",
		9:  ".....<=>..",
		10: "....<=>...",
		11: "...<=>....",
		12: "..<=>.....",
		13: ".<=>......",
	}

	finalOutput := strings.Builder{}
	tr := Tracker{Total: 0}
	for value := int64(-1); value <= 100; value++ {
		if value >= 0 {
			tr.value = value
		}
		actualStr := pw.generateTrackerStr(&tr, 10, renderHint{})
		if expectedStr, ok := expectedTrackerStrMap[value%14]; ok {
			assert.Equal(t, expectedStr, actualStr, "value=%d", value)
		}
		finalOutput.WriteString(fmt.Sprintf(" %d: \"%s\",\n", value, actualStr))
		if value < 0 {
			tr.timeStart = time.Now()
		}
	}
	if t.Failed() {
		fmt.Println(finalOutput.String())
	}
}

func TestProgress_OverallTracker_ETA(t *testing.T) {
	// with a single tracker at a steady rate of 1 unit per second, the overall
	// ETA is the same as the ETA of the tracker: the number of units that are
	// left, in seconds; the progress of the tracker must not be rounded down
	// to a whole percent when adding it to the overall progress
	for _, keepTrackersTogether := range []bool{false, true} {
		for _, value := range []int64{5, 19, 150, 995} {
			t.Run(fmt.Sprintf("together=%v/%d of 1000", keepTrackersTogether, value), func(t *testing.T) {
				pw := Progress{}
				pw.initForRender()

				tracker := &Tracker{Total: 1000}
				pw.AppendTracker(tracker)
				tracker.Increment(value)
				timeStart := time.Now().Add(-time.Duration(value) * time.Second)
				tracker.timeStart = timeStart
				pw.overallTracker.timeStart = timeStart

				if keepTrackersTogether {
					pw.extractAllTrackersInOrder()
				} else {
					pw.extractDoneAndActiveTrackers()
				}

				expected := time.Duration(1000-value) * time.Second
				assert.InEpsilon(t, expected.Seconds(), tracker.ETA().Seconds(), 0.01)
				assert.InEpsilon(t, expected.Seconds(), pw.overallTracker.ETA().Seconds(), 0.01)
			})
		}
	}
}

func TestProgress_OverallTracker_ETA_ManyTrackers(t *testing.T) {
	// done trackers count in full, and active ones by how far along they are
	pw := Progress{}
	pw.initForRender()

	timeStart := time.Now().Add(-time.Minute)
	for _, value := range []int64{1000, 1000, 15, 5} {
		tracker := &Tracker{Total: 1000}
		pw.AppendTracker(tracker)
		tracker.Increment(value)
		tracker.timeStart = timeStart
	}
	pw.overallTracker.timeStart = timeStart
	pw.extractDoneAndActiveTrackers()

	// 2020 of 4000 units done in a minute
	expected := time.Minute.Seconds() * 1980 / 2020
	// ... but the slowest tracker needs longer than that
	expectedSlowest := time.Minute.Seconds() * 995 / 5
	assert.InEpsilon(t, 50.5, pw.overallTracker.PercentDone(), 0.0001)
	assert.Less(t, expected, expectedSlowest)
	assert.InEpsilon(t, expectedSlowest, pw.overallTracker.ETA().Seconds(), 0.01)
}

func TestProgress_RenderNeverStarted(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)

	tr := &Tracker{DeferStart: true}
	pw.AppendTracker(tr)

	go pw.Render()
	time.Sleep(renderWaitTime)
	tr.MarkAsDone()
	pw.Stop()
	time.Sleep(renderWaitTime)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`\s*\.\.\. {2}\?\?\? {2}\[\.{23}] \[0 in 0s]`),
		regexp.MustCompile(`\s*\.\.\. done! \[0 in 0s]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderNothing(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)

	go pw.Render()
	time.Sleep(renderWaitTime)
	pw.Stop()
	time.Sleep(renderWaitTime)

	assert.Empty(t, renderOutput.String())
}

func TestProgress_RenderSomeTrackers_AndRemove(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionLeft)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1", Total: 1000, Units: UnitsDefault, RemoveOnCompletion: true})
	go trackSomething(pw, &Tracker{Message: "Downloading File    # 2", Total: 1000, Units: UnitsBytes, RemoveOnCompletion: true})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar, RemoveOnCompletion: true})
	renderAndWait(pw, false)
	out := renderOutput.String()

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`\d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms] \.\.\. Calculating Total   # 1`),
		regexp.MustCompile(`\d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms] \.\.\. Downloading File    # 2`),
		regexp.MustCompile(`\d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms] \.\.\. Transferring Amount # 3`),
	}
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}

	unexpectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	for _, unexpectedOutPattern := range unexpectedOutPatterns {
		if unexpectedOutPattern.MatchString(out) {
			assert.Fail(t, "Found a pattern in the Output which was not expected.", unexpectedOutPattern.String())
		}
	}

	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_DeferStart(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.Style().Visibility.Speed = true
	pw.SetOutputWriter(&renderOutput)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomethingDeferred(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. +0.00% \[\.{23}] \[\$0 in 0s]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms; \d+\.\d+\w+/s]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms; \d+\.\d+\w+/s]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[<#>.]{23}] \[\$\d+ in [\d.]+ms; \$\d+\.\d+\w+/s]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms; \d+\.\d+\w+/s]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms; \d+\.\d+\w+/s]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms; \$\d+\.\d+\w+/s]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_OnLeftSide(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionLeft)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`\d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms] \.\.\. Calculating Total   # 1`),
		regexp.MustCompile(`\d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms] \.\.\. Downloading File    # 2`),
		regexp.MustCompile(`\d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms] \.\.\. Transferring Amount # 3`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_OnRightSide(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithAutoStop(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetAutoStop(true)
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, true)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithCustomTrackerDeterminate(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)

	symbols := []string{"♠", "♥", "♦", "♣", "🂡", "🂱"}

	pw.Style().Renderer.TrackerDeterminate = func(value int64, total int64, maxLen int) string {
		v := float64(value) / float64(total)
		b := &strings.Builder{}
		fmt.Fprintf(b, "[")
		inner := maxLen - 2
		for i := 0; i < inner; i++ {
			delta := float64(i) / float64(inner)
			symbolIdx := int(delta * float64(len(symbols)))
			if symbolIdx >= len(symbols) {
				symbolIdx = len(symbols) - 1
			}
			if delta < v {
				fmt.Fprintf(b, "%s", symbols[symbolIdx])
			} else {
				fmt.Fprintf(b, " ")
			}
		}
		fmt.Fprintf(b, "]")
		return b.String()
	}

	go trackSomething(pw, &Tracker{Message: "Custom Tracker #1", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Custom Tracker #2", Total: 1000, Units: UnitsBytes})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Custom Tracker #1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Custom Tracker #2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithCustomTrackerIndeterminate(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)

	pw.Style().Renderer.TrackerIndeterminate = func(maxLen int) string {
		b := &strings.Builder{}
		fmt.Fprintf(b, "[")
		inner := maxLen - 2
		for i := 0; i < inner; i++ {
			if i == 0 {
				fmt.Fprintf(b, "★")
			} else {
				fmt.Fprintf(b, "☆")
			}
		}
		fmt.Fprintf(b, "]")
		return b.String()
	}

	go trackSomethingIndeterminate(pw, &Tracker{Message: "Indeterminate Tracker", Total: 0, Units: UnitsDefault})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Indeterminate Tracker \.\.\. done! \[\d+ in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithError(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomethingErrored(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\.  \?\?\?  \[[<#>.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. fail! \[\$\d+ in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithIndeterminateTracker(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomethingIndeterminate(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\.  \?\?\?  \[[<#>.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithLineWidth1(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetMessageLength(5)
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calc~ \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Down~ \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Tran~ \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calc~ \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Down~ \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Tran~ \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithLineWidth2(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetMessageLength(50)
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1\s{28}\.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2\s{28}\.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3\s{28}\.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1\s{28}\.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2\s{28}\.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3\s{28}\.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithoutOverallTracker_WithETA(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Visibility.ETA = true
	pw.Style().Visibility.TrackerOverall = false
	pw.Style().Options.ETAPrecision = time.Millisecond
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms; ~ETA: [\d]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms; ~ETA: [\d]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms; ~ETA: [\d]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithoutOverallTracker_WithSpeedOnLeft(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Options.SpeedPosition = PositionLeft
	pw.Style().Options.TimeOverallPrecision = time.Millisecond
	pw.Style().Visibility.Speed = true
	pw.Style().Visibility.TrackerOverall = false
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go func() {
		pw.Log("some information about something that happened at %s", time.Now().Format(time.RFC3339))
	}()
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+\.\d+\w+/s; \d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[[\d.]+(B|KB)/s; \d+(B|KB) in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+\.\d+\w+/s; \$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+\w+/s; \d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB/s; \d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+\w+/s; \$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithOverallTracker(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Options.TimeOverallPrecision = time.Millisecond
	pw.Style().Visibility.TrackerOverall = true
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go func() {
		pw.Log("some information about something that happened at %s", time.Now().Format(time.RFC3339))
	}()
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`\[[.#]+] \[[\d.ms]+; ~ETA: [\d.ms]+`),
		regexp.MustCompile(`some information about something that happened at \d\d\d\d`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithOverallTracker_WithoutETAOverall(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Options.TimeOverallPrecision = time.Millisecond
	pw.Style().Visibility.ETA = true
	pw.Style().Visibility.ETAOverall = false
	pw.Style().Visibility.TrackerOverall = true
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go func() {
		pw.Log("some information about something that happened at %s", time.Now().Format(time.RFC3339))
	}()
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`\[[.#]+] \[[\d.ms]+]`),
		regexp.MustCompile(`some information about something that happened at \d\d\d\d`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithOverallTracker_WithSpeedAndSpeedOverall(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Options.TimeOverallPrecision = time.Millisecond
	pw.Style().Visibility.Speed = true
	pw.Style().Visibility.SpeedOverall = true
	pw.Style().Visibility.TrackerOverall = true
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go func() {
		pw.Log("some information about something that happened at %s", time.Now().Format(time.RFC3339))
	}()
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms; \d+\.\d+\w+/s]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms; \d+\.\d+KB/s]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms; \$\d+\.\d+\w+/s]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms; \d+\.\d+K/s]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms; \d+\.\d+KB/s]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms; \$\d+\.\d+K/s]`),
		regexp.MustCompile(`\[[.#]+] \[[\d.ms]+; ~ETA: [\d.ms]+(; [\d.]+[\w/]+)?]`),
		regexp.MustCompile(`some information about something that happened at \d\d\d\d`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithOverallTracker_WithSpeedOverall_WithoutFormatter(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Options.SpeedOverallFormatter = nil
	pw.Style().Options.SpeedPosition = PositionLeft
	pw.Style().Options.TimeOverallPrecision = time.Millisecond
	pw.Style().Visibility.Speed = false
	pw.Style().Visibility.SpeedOverall = true
	pw.Style().Visibility.TrackerOverall = true
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go func() {
		pw.Log("some information about something that happened at %s", time.Now().Format(time.RFC3339))
	}()
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calculating Total   # 1 \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Downloading File    # 2 \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Transferring Amount # 3 \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`\[[.#]+] \[\d+.\d+\w+/s; [\d.ms]+; ~ETA: [\d.ms]+]`),
		regexp.MustCompile(`some information about something that happened at \d\d\d\d`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithPinnedMessages_MultiLines(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetMessageLength(5)
	pw.SetOutputWriter(&renderOutput)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Visibility.Pinned = true
	pw.SetPinnedMessages("PIN", "PIN2")
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`PIN`),
		regexp.MustCompile(`PIN2`),
		regexp.MustCompile(`Calc~ \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Down~ \.\.\. \d+\.\d+% \[[#.]{23}] \[\d+B in [\d.]+ms]`),
		regexp.MustCompile(`Tran~ \.\.\. \d+\.\d+% \[[#.]{23}] \[\$\d+ in [\d.]+ms]`),
		regexp.MustCompile(`Calc~ \.\.\. done! \[\d+\.\d+K in [\d.]+ms]`),
		regexp.MustCompile(`Down~ \.\.\. done! \[\d+\.\d+KB in [\d.]+ms]`),
		regexp.MustCompile(`Tran~ \.\.\. done! \[\$\d+\.\d+K in [\d.]+ms]`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithPinnedMessages_OneLine(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetMessageLength(5)
	pw.SetOutputWriter(&renderOutput)
	pw.SetTerminalWidth(10)
	pw.SetTrackerPosition(PositionRight)
	pw.Style().Visibility.Pinned = true
	pw.SetPinnedMessages("PINNED MESSAGE #1")
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`PINNED MES\n`),
		regexp.MustCompile(`Calc~ \.\.\. \n`),
		regexp.MustCompile(`Down~ \.\.\. \n`),
		regexp.MustCompile(`Tran~ \.\.\. \n`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderSomeTrackers_WithTerminalWidth(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetMessageLength(5)
	pw.SetOutputWriter(&renderOutput)
	pw.SetTerminalWidth(10)
	pw.SetTrackerPosition(PositionRight)
	go trackSomething(pw, &Tracker{Message: "Calculating Total   # 1\r", Total: 1000, Units: UnitsDefault})
	go trackSomething(pw, &Tracker{Message: "Downloading File\t# 2", Total: 1000, Units: UnitsBytes})
	go trackSomething(pw, &Tracker{Message: "Transferring Amount # 3", Total: 1000, Units: UnitsCurrencyDollar})
	renderAndWait(pw, false)

	expectedOutPatterns := []*regexp.Regexp{
		regexp.MustCompile(`Calc~ \.\.\. \n`),
		regexp.MustCompile(`Down~ \.\.\. \n`),
		regexp.MustCompile(`Tran~ \.\.\. \n`),
	}
	out := renderOutput.String()
	for _, expectedOutPattern := range expectedOutPatterns {
		if !expectedOutPattern.MatchString(out) {
			assert.Fail(t, "Failed to find a pattern in the Output.", expectedOutPattern.String())
		}
	}
	showOutputOnFailure(t, out)
}

func TestProgress_RenderTinyTrackerLength(t *testing.T) {
	// tracker lengths this small leave little or no room for the bar between
	// the default box characters; rendering should still not panic
	for _, trackerLength := range []int{2, 3} {
		renderOutput := outputWriter{}

		pw := generateWriter()
		pw.SetOutputWriter(&renderOutput)
		pw.SetTrackerLength(trackerLength)
		pw.Style().Chars.Indeterminate = IndeterminateIndicatorPacManChomp(time.Millisecond)
		go trackSomethingIndeterminate(pw, &Tracker{Message: "Tiny", Total: 1000, Units: UnitsDefault})
		renderAndWait(pw, false)
	}
}

// Default (StyleOptions.KeepTrackersTogether=false) preserves the pre-v6.7.8
// scrollback layout: newly-done -> log -> active.
func TestProgress_renderTrackers_DefaultMode_LogsBetweenNewlyDoneAndActive(t *testing.T) {
	out := &outputWriter{}
	pw := generateWriter()
	pw.SetOutputWriter(out)

	newlyDone := &Tracker{Message: "NEWLY-DONE-MARKER", Total: 100, Units: UnitsDefault}
	pw.AppendTracker(newlyDone)
	newlyDone.Increment(100)

	active := &Tracker{Message: "ACTIVE-MARKER", Total: 100, Units: UnitsDefault}
	pw.AppendTracker(active)
	active.Increment(50)

	pw.Log("LOG-MARKER")

	pwImpl := pw.(*Progress)
	pwImpl.initForRender()
	pwImpl.renderTrackers(0)

	output := out.String()
	newlyDonePos := strings.Index(output, "NEWLY-DONE-MARKER")
	logPos := strings.Index(output, "LOG-MARKER")
	activePos := strings.Index(output, "ACTIVE-MARKER")

	assert.Greater(t, newlyDonePos, -1, "newly-done tracker must appear")
	assert.Greater(t, logPos, -1, "log must appear")
	assert.Greater(t, activePos, -1, "active tracker must appear")

	assert.Less(t, newlyDonePos, logPos, "newly-done must render above log")
	assert.Less(t, logPos, activePos, "log must render above active tracker")

	showOutputOnFailure(t, output)
}

// Opt-in (StyleOptions.KeepTrackersTogether=true) keeps the post-v6.7.8 layout
// needed for SortByIndex to reorder done trackers: log -> done -> active.
func TestProgress_renderTrackers_KeepTrackersTogetherMode_LogsAboveAll(t *testing.T) {
	out := &outputWriter{}
	pw := generateWriter()
	pw.SetOutputWriter(out)
	pw.Style().Options.KeepTrackersTogether = true

	done := &Tracker{Message: "DONE-MARKER", Total: 100, Units: UnitsDefault}
	pw.AppendTracker(done)
	done.Increment(100)

	active := &Tracker{Message: "ACTIVE-MARKER", Total: 100, Units: UnitsDefault}
	pw.AppendTracker(active)
	active.Increment(50)

	pw.Log("LOG-MARKER")

	pwImpl := pw.(*Progress)
	pwImpl.initForRender()
	pwImpl.renderTrackers(0)

	output := out.String()
	donePos := strings.Index(output, "DONE-MARKER")
	logPos := strings.Index(output, "LOG-MARKER")
	activePos := strings.Index(output, "ACTIVE-MARKER")

	assert.Greater(t, donePos, -1, "done tracker must appear")
	assert.Greater(t, logPos, -1, "log must appear")
	assert.Greater(t, activePos, -1, "active tracker must appear")

	assert.Less(t, logPos, donePos, "log must render above the entire rewindable region")
	assert.Less(t, donePos, activePos, "done must render above active (default sort order)")

	showOutputOnFailure(t, output)
}

// Once a tracker moves into the done list in KeepTrackersTogether mode, it is
// re-rendered (and re-sorted) along with the active trackers on every
// subsequent frame until the writer is stopped.
func TestProgress_renderTrackers_KeepTrackersTogetherMode_RetainedDoneTrackers(t *testing.T) {
	out := &outputWriter{}
	pw := generateWriter()
	pw.SetOutputWriter(out)
	pw.SetSortBy(SortByIndex)
	pw.Style().Options.KeepTrackersTogether = true

	first := &Tracker{Message: "FIRST-MARKER", Total: 100, Units: UnitsDefault, Index: 1}
	second := &Tracker{Message: "SECOND-MARKER", Total: 100, Units: UnitsDefault, Index: 2}
	pw.AppendTracker(first)
	pw.AppendTracker(second)

	pwImpl := pw.(*Progress)
	pwImpl.initForRender()

	// frame 1: first tracker is done, second is still active
	first.Increment(100)
	second.Increment(50)
	renderLength := pwImpl.renderTrackers(0)
	output := out.String()
	assert.Contains(t, output, "FIRST-MARKER")
	assert.Contains(t, output, "SECOND-MARKER")
	assert.Less(t, strings.Index(output, "FIRST-MARKER"), strings.Index(output, "SECOND-MARKER"),
		"trackers must be ordered by index")
	assert.False(t, pwImpl.overallTracker.IsDone())

	// frame 2: the done tracker is now retained in the done list, and gets
	// re-rendered together with the still-active tracker
	renderLength = pwImpl.renderTrackers(renderLength)
	output = out.String()
	assert.Greater(t, strings.Count(output, "FIRST-MARKER"), 1,
		"done tracker must be re-rendered on the next frame")
	assert.Less(t, strings.LastIndex(output, "FIRST-MARKER"), strings.LastIndex(output, "SECOND-MARKER"),
		"trackers must remain ordered by index")

	// frame 3: all trackers done; the overall tracker gets marked done too
	second.Increment(50)
	pwImpl.renderTrackers(renderLength)
	assert.True(t, pwImpl.overallTracker.IsDone())

	showOutputOnFailure(t, out.String())
}

// An in-progress tracker with RemoveOnCompletion=true is still drawn on every
// frame, so the next frame must move the cursor back over it.
func TestProgress_renderTrackers_RemoveOnCompletion_ActiveTrackerIsRewound(t *testing.T) {
	for _, keepTogether := range []bool{false, true} {
		t.Run(fmt.Sprintf("KeepTrackersTogether=%v", keepTogether), func(t *testing.T) {
			out := &outputWriter{}
			pw := generateWriter()
			pw.SetOutputWriter(out)
			pw.Style().Options.KeepTrackersTogether = keepTogether

			tracker := &Tracker{Message: "ACTIVE-MARKER", Total: 100, Units: UnitsDefault, RemoveOnCompletion: true}
			pw.AppendTracker(tracker)
			tracker.Increment(10)

			pwImpl := pw.(*Progress)
			pwImpl.initForRender()
			renderLength := pwImpl.renderTrackers(0)

			before := len(out.String())
			tracker.Increment(10)
			pwImpl.renderTrackers(renderLength)
			secondFrame := out.String()[before:]

			assert.Equal(t, 1, strings.Count(secondFrame, "ACTIVE-MARKER"))
			assert.Equal(t, 1, strings.Count(secondFrame, text.CursorUp.Sprint()),
				"cursor must move up over the tracker rendered in the previous frame")

			showOutputOnFailure(t, out.String())
		})
	}
}

func TestProgress_renderTrackerStatsSpeed_DoneTrackerStable(t *testing.T) {
	pw := &Progress{}
	pw.Style().Visibility.Speed = true

	tracker := &Tracker{Total: 100, Units: UnitsDefault}
	tracker.mutex.Lock()
	tracker.timeStart = time.Now().Add(-2 * time.Second)
	tracker.timeStop = time.Now().Add(-1 * time.Second)
	tracker.value = 100
	tracker.done = true
	tracker.mutex.Unlock()

	var out1, out2 strings.Builder
	pw.renderTrackerStatsSpeed(&out1, tracker, renderHint{})
	time.Sleep(50 * time.Millisecond)
	pw.renderTrackerStatsSpeed(&out2, tracker, renderHint{})

	assert.NotEmpty(t, out1.String(), "expected non-empty speed output for a done tracker")
	assert.Equal(t, out1.String(), out2.String(),
		"speed display for a done tracker must not change between renders")
}

func TestProgress_RenderWithSortByIndex(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetSortBy(SortByIndex)
	pw.SetTrackerPosition(PositionRight)

	// Create trackers with explicit indices, added out of order
	tracker1 := &Tracker{Message: "Layer 1", Total: 1000, Units: UnitsDefault, Index: 1}
	tracker2 := &Tracker{Message: "Layer 2", Total: 1000, Units: UnitsBytes, Index: 2}
	tracker3 := &Tracker{Message: "Layer 3", Total: 1000, Units: UnitsCurrencyDollar, Index: 3}

	// Add trackers out of order
	go trackSomething(pw, tracker3)
	go trackSomething(pw, tracker1)
	go trackSomething(pw, tracker2)
	renderAndWait(pw, false)
	out := renderOutput.String()

	// Trackers should appear in index order (1, 2, 3) regardless of completion status
	// Find positions of each layer in the output
	pos1 := strings.Index(out, "Layer 1")
	pos2 := strings.Index(out, "Layer 2")
	pos3 := strings.Index(out, "Layer 3")

	assert.Greater(t, pos1, -1, "Layer 1 should be in output")
	assert.Greater(t, pos2, -1, "Layer 2 should be in output")
	assert.Greater(t, pos3, -1, "Layer 3 should be in output")

	// Layer 1 should appear before Layer 2, and Layer 2 before Layer 3
	assert.Less(t, pos1, pos2, "Layer 1 should appear before Layer 2")
	assert.Less(t, pos2, pos3, "Layer 2 should appear before Layer 3")

	showOutputOnFailure(t, out)
}

func TestProgress_RenderWithSortByIndex_MixedIndexedAndUnindexed(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetSortBy(SortByIndex)
	pw.SetTrackerPosition(PositionRight)

	// Create trackers with different indices, including Index=0
	tracker0 := &Tracker{Message: "Layer 0", Total: 1000, Units: UnitsCurrencyDollar, Index: 0}
	tracker1 := &Tracker{Message: "Layer 1", Total: 1000, Units: UnitsDefault, Index: 1}
	tracker2 := &Tracker{Message: "Layer 2", Total: 1000, Units: UnitsBytes, Index: 2}

	// Add trackers
	go trackSomething(pw, tracker2)
	go trackSomething(pw, tracker0)
	go trackSomething(pw, tracker1)
	renderAndWait(pw, false)
	out := renderOutput.String()

	// Trackers should appear in index order: 0, 1, 2
	pos0 := strings.Index(out, "Layer 0")
	pos1 := strings.Index(out, "Layer 1")
	pos2 := strings.Index(out, "Layer 2")

	assert.Greater(t, pos0, -1, "Layer 0 should be in output")
	assert.Greater(t, pos1, -1, "Layer 1 should be in output")
	assert.Greater(t, pos2, -1, "Layer 2 should be in output")

	// Index 0 should come before 1, and 1 before 2
	assert.Less(t, pos0, pos1, "Layer 0 should appear before Layer 1")
	assert.Less(t, pos1, pos2, "Layer 1 should appear before Layer 2")

	showOutputOnFailure(t, out)
}

func TestProgress_RenderWithSortByIndex_OutOfOrderCompletion(t *testing.T) {
	renderOutput := outputWriter{}

	pw := generateWriter()
	pw.SetOutputWriter(&renderOutput)
	pw.SetSortBy(SortByIndex)
	pw.SetTrackerPosition(PositionRight)

	// Create trackers with explicit indices
	tracker1 := &Tracker{Message: "Layer 1", Total: 100, Units: UnitsDefault, Index: 1}
	tracker2 := &Tracker{Message: "Layer 2", Total: 50, Units: UnitsBytes, Index: 2} // Smaller total, completes faster
	tracker3 := &Tracker{Message: "Layer 3", Total: 200, Units: UnitsCurrencyDollar, Index: 3}

	// Add trackers and let them complete at different rates
	go trackSomething(pw, tracker1)
	go trackSomething(pw, tracker2)
	go trackSomething(pw, tracker3)
	renderAndWait(pw, false)
	out := renderOutput.String()

	// Even though Layer 2 completes first (smaller total), it should still appear
	// in index order (1, 2, 3) in the output
	pos1 := strings.Index(out, "Layer 1")
	pos2 := strings.Index(out, "Layer 2")
	pos3 := strings.Index(out, "Layer 3")

	assert.Greater(t, pos1, -1, "Layer 1 should be in output")
	assert.Greater(t, pos2, -1, "Layer 2 should be in output")
	assert.Greater(t, pos3, -1, "Layer 3 should be in output")

	// Order should be maintained by index, not completion time
	assert.Less(t, pos1, pos2, "Layer 1 should appear before Layer 2 (by index)")
	assert.Less(t, pos2, pos3, "Layer 2 should appear before Layer 3 (by index)")

	showOutputOnFailure(t, out)
}

func TestProgress_OverallTracker_TrackerPastTotal(t *testing.T) {
	// a tracker past its total still counts as one full share of overall
	// progress, so two trackers at 150/100 and 0/100 are 50% overall, not 75%
	pw := Progress{}
	pw.initForRender()

	over := &Tracker{Total: 100, AutoStopDisabled: true}
	idle := &Tracker{Total: 100}
	pw.AppendTracker(over)
	pw.AppendTracker(idle)
	over.Increment(150)

	pw.extractDoneAndActiveTrackers()
	assert.InEpsilon(t, 50.0, pw.overallTracker.PercentDone(), 0.0001)
	assert.Equal(t, int64(overallTrackerUnits), over.overallProgress())
	assert.Equal(t, int64(0), idle.overallProgress())

	half := pw.generateTrackerStr(pw.overallTracker, 10, renderHint{isOverallTracker: true})
	assert.Equal(t, pw.generateTrackerStrDeterminate(50, 100, 10), half)
	assert.Equal(t, "[#####.....]", half)

	// 300/100 and 0/100 must stay at 50% as well, rather than filling the bar
	over.Increment(150)
	pw.extractDoneAndActiveTrackers()
	assert.InEpsilon(t, 50.0, pw.overallTracker.PercentDone(), 0.0001)
	assert.Equal(t, int64(overallTrackerUnits), over.overallProgress())

	half = pw.generateTrackerStr(pw.overallTracker, 10, renderHint{isOverallTracker: true})
	assert.Equal(t, "[#####.....]", half)
}

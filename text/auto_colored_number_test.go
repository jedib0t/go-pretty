package text

import "testing"

func TestAlignAutoColoredNumber(t *testing.T) {
	const value = "\x1b[31m-1.5\x1b[0m"
	if got := AlignAuto.Apply(value, 6); got != "  "+value {
		t.Fatalf("unexpected alignment: %q", got)
	}
}

package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A string that is no wider than the wrap length is returned unchanged: no
// word goes beyond the boundary, so there is nothing to break and nothing to
// move to the next line. The line break inside it stays where it is.
func TestWrapHard_unchangedWhenItFits(t *testing.T) {
	assert.Equal(t, "ab\ncd", WrapHard("ab\ncd", 4))
}

// Same for WrapSoft: it moves words that go beyond the boundary, and there are
// none here.
func TestWrapSoft_unchangedWhenItFits(t *testing.T) {
	assert.Equal(t, "ab\ncd", WrapSoft("ab\ncd", 4))
}

// A zero rune count gives back an empty string, and escape sequences around the
// text are not a reason to return them instead.
func TestRepeatAndTrim_zeroRunes(t *testing.T) {
	assert.Equal(t, "", RepeatAndTrim("Ghost", 0))
	assert.Equal(t, "", RepeatAndTrim("\x1b[33mGhost\x1b[0m", 0))
	assert.Equal(t, "", RepeatAndTrim("Ghost", -1))
}

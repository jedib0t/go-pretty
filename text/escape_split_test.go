package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEscSeqsMayHoldSpace(t *testing.T) {
	for _, test := range []struct {
		str  string
		want bool
	}{
		{"", false},
		{"one two", false},
		{"\x1b[31mone\x1b[0m two", false},
		{"\x1b[38;2;1;2;3mone two", false},
		{"\x1b[K", false},
		{"one \x1b", false},
		{"one \x1b[12", false},
		{"\x1b]0;title\a", true},
		{"\x1bPdata\x1b\\", true},
		{"\x1bXdata\x1b\\", true},
		{"\x1b^data\x1b\\", true},
		{"\x1b_data\x1b\\", true},
		{"\x1b[2 q", true},
		{"\x1b[1\tm", true},
		{"\x1b[\n", true},
		{"\x1b one", true},
		{"\x1b(B", true},
		{"\x1b[31m\x1b]0;title\a", true},
	} {
		assert.Equal(t, test.want, escSeqsMayHoldSpace(test.str), "%q", test.str)
	}
}

func TestExpandTabs(t *testing.T) {
	assert.Equal(t, "one two", expandTabs("one two"))
	assert.Equal(t, "one    two", expandTabs("one\ttwo"))
	assert.Equal(t, "\x1b[31mone    two\x1b[0m", expandTabs("\x1b[31mone\ttwo\x1b[0m"))
	assert.Equal(t, "\x1b]0;a\tb\aone    two", expandTabs("\x1b]0;a\tb\aone\ttwo"))
}

func TestEscapeSplit_SequencesWithSpaces(t *testing.T) {
	for _, prefix := range []string{
		"\x1b[2 q",
		"\x1bXa b\x1b\\",
		"\x1b^a\tb\x1b\\",
		"\x1b_a\n\nb\x1b\\",
	} {
		t.Run(prefix, func(t *testing.T) {
			assert.Equal(t, prefix+"abcd\nefgh", WrapHard(prefix+"abcdefgh", 4))
			assert.Equal(t, prefix+"abcd\nefgh", WrapSoft(prefix+"abcdefgh", 4))
			assert.Equal(t, prefix+"abcd\nefgh", WrapText(prefix+"abcdefgh", 4))
			assert.Equal(t, prefix+"one     two", AlignJustify.Apply(prefix+"one two", 11))
		})
	}
}

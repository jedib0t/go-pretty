package text

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
		{"\x1b[?25l", false}, // "?" is the last parameter byte
		{"\x1b[1@", false},   // "@" is the first final byte
		{"\x1b[1~", false},   // "~" is the last final byte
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

func TestFieldsWithEscSeqs(t *testing.T) {
	for _, test := range []struct {
		str  string
		want []string
	}{
		{"", []string{}},
		{" \t\n ", []string{}},
		{"one  two\nthree", []string{"one", "two", "three"}},
		// plain CSI sequences
		{"\x1b[31mone\x1b[0m two", []string{"\x1b[31mone\x1b[0m", "two"}},
		{"one \x1b[31m two", []string{"one", "\x1b[31mtwo"}},
		{"one \x1b[1m \x1b[31m\x1b[4m two", []string{"one", "\x1b[1m\x1b[31m\x1b[4mtwo"}},
		{"\x1b[31m one two", []string{"\x1b[31mone", "two"}},
		{"one two \x1b[0m", []string{"one", "two\x1b[0m"}},
		{"one \x1b[31m two \x1b[1m \x1b[0m", []string{"one", "\x1b[31mtwo\x1b[1m\x1b[0m"}},
		{" \x1b[31m \x1b[0m ", []string{"\x1b[31m\x1b[0m"}},
		{"one \x1b[12", []string{"one\x1b[12"}},
		{"one \x1b", []string{"one\x1b"}},
		{"one \x1b[31m\x1b", []string{"one\x1b[31m\x1b"}},
		{"one \x1b[?25l two", []string{"one", "\x1b[?25ltwo"}},
		// escape sequences that may have whitespace in them
		{"\x1b]0;a title\aone two", []string{"\x1b]0;a title\aone", "two"}},
		{"one \x1b]0;a title\a two", []string{"one", "\x1b]0;a title\atwo"}},
		{"one \x1b[2 q \x1b[31m  two", []string{"one", "\x1b[2 q\x1b[31mtwo"}},
		{"\x1b]0;a title\a one two", []string{"\x1b]0;a title\aone", "two"}},
		{"one two \x1b]0;a title\a", []string{"one", "two\x1b]0;a title\a"}},
		{"one two \x1b]0;a title\a \x1b[0m ", []string{"one", "two\x1b]0;a title\a\x1b[0m"}},
		{" \x1b]0;a title\a \x1b[0m ", []string{"\x1b]0;a title\a\x1b[0m"}},
		{"\x1b]0;a title\a ", []string{"\x1b]0;a title\a"}},
		// a link that is cut short right after the ESC of its ST
		{"one \x1b]8;;http://a.test\x1b", []string{"one\x1b]8;;http://a.test\x1b"}},
	} {
		got := fieldsWithEscSeqs(test.str)
		if len(test.want) == 0 {
			assert.Empty(t, got, "%q", test.str)
			continue
		}
		assert.Equal(t, test.want, got, "%q", test.str)
	}
}

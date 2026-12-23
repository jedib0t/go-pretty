package text

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	textTable = "+---+------+-------+------+\n| 1 | Arya | Stark | 3000 |\n+---+------+-------+------+"

	// colored text with nested escape codes: "{red}{bold}...{un-bold}...{reset}"
	textUnBold     = "\x1b[91m\x1b[1mBold Title\x1b[22m Regular Red Text\x1b[0m"
	expectedUnBold = "\x1b[91m\x1b[1mBold Title\x1b[22m Regular Red \x1b[0m\n\x1b[91mText\x1b[0m"

	// text with wide characters
	textWide     = "abcd甲乙丙丁abcd"
	expectedWide = "abcd甲乙丙\n丁abcd"

	// colored text with wide characters
	textWideColored     = "\x1b[22mabcd甲乙丙丁abcd\x1b[0m"
	expectedWideColored = "\x1b[22mabcd甲乙丙\n丁abcd\x1b[0m"
)

// TestWrap_ColorChanges ensures that a new line restarts the colors that a
// terminal would have in force at that point, and nothing else.
func TestWrap_ColorChanges(t *testing.T) {
	for _, wrap := range []struct {
		name string
		fn   func(string, int) string
	}{{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText}} {
		t.Run(wrap.name, func(t *testing.T) {
			// the last line of the output shows what got restarted
			lastLine := func(str string) string {
				lines := strings.Split(wrap.fn(str, 4), "\n")
				return lines[len(lines)-1]
			}

			// 24-bit colors: the components are not codes of their own
			assert.Equal(t, "\x1b[38;2;1;2;3mghi\x1b[0m", lastLine("\x1b[38;2;1;2;3mabc def ghi\x1b[0m"))
			assert.Equal(t, "\x1b[38;2;255;0;0mghi\x1b[0m", lastLine("\x1b[38;2;255;0;0mabc def ghi\x1b[0m"))
			assert.Equal(t, "\x1b[48;2;0;0;9mghi\x1b[0m", lastLine("\x1b[48;2;0;0;9mabc def ghi\x1b[0m"))
			// a color replaces the color before it
			assert.Equal(t, "\x1b[32mjkl\x1b[0m", lastLine("\x1b[31mabc \x1b[32mdef ghi jkl\x1b[0m"))
			// a reset in the same sequence as a color comes before the color
			assert.Equal(t, "\x1b[38;5;10mjkl\x1b[0m", lastLine("\x1b[1;31mabc \x1b[0;38;5;10mdef ghi jkl\x1b[0m"))
			// a reset without a parameter is a reset
			assert.Equal(t, "jkl", lastLine("\x1b[31mabc\x1b[m def ghi jkl"))
		})
	}
}

func TestWrap_CombinedAttributes(t *testing.T) {
	// a word that is broken keeps all the attributes on every line, and not
	// just the last one that was set
	for _, wrap := range []func(string, int) string{WrapHard, WrapSoft, WrapText} {
		assert.Equal(t, "\x1b[31m\x1b[1mab\x1b[0m\n\x1b[1;31mcd\x1b[0m", wrap("\x1b[31m\x1b[1mabcd\x1b[0m", 2))
		assert.Equal(t, "\x1b[31ma\x1b[1mb\x1b[0m\n\x1b[1;31mc\x1b[22md\x1b[0m\n\x1b[31mef\x1b[0m",
			wrap("\x1b[31ma\x1b[1mbc\x1b[22mdef\x1b[0m", 2))
	}
}

// TestWrap_ControlSequences ensures that the sequences that move the cursor or
// erase text are seen as escape sequences, like the ones that set colors, and
// that only the latter are restarted on a new line.
func TestWrap_ControlSequences(t *testing.T) {
	eraseLine, cursorUp := EraseLine.Sprint(), CursorUp.Sprint()
	for _, wrap := range []struct {
		name string
		fn   func(string, int) string
	}{{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText}} {
		t.Run(wrap.name, func(t *testing.T) {
			assert.Equal(t, eraseLine+"abcd\nefgh", wrap.fn(eraseLine+"abcdefgh", 4))
			assert.Equal(t, "\x1b[?25labcd\nef\x1b[2;3Hgh", wrap.fn("\x1b[?25labcdef\x1b[2;3Hgh", 4))
			assert.Equal(t, "\x1b[31mab"+cursorUp+"cd\x1b[0m\n\x1b[31mefgh\x1b[0m",
				wrap.fn("\x1b[31mab"+cursorUp+"cdefgh\x1b[0m", 4))

			for _, line := range strings.Split(wrap.fn("ab "+eraseLine+"cdefghij "+cursorUp+"kl mnopqr", 4), "\n") {
				assert.LessOrEqual(t, StringWidthWithoutEscSequences(line), 4, "line=%q", line)
			}
		})
	}
}

func TestWrap_EscapePayloadWhitespace(t *testing.T) {
	for _, wrapper := range []struct {
		name string
		wrap func(string, int) string
	}{
		{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText},
	} {
		for _, sequence := range []struct{ name, start, end string }{
			{"OSC BEL", "\x1b]0;", "\a"},
			{"OSC ST", "\x1b]0;", "\x1b\\"},
			{"DCS", "\x1bP", "\x1b\\"},
		} {
			for _, payload := range []string{"a b", "a\tb", "a\n\nb"} {
				t.Run(wrapper.name+"/"+sequence.name+"/"+fmt.Sprintf("%q", payload), func(t *testing.T) {
					prefix := sequence.start + payload + sequence.end
					assert.Equal(t, prefix+"abcd\nefgh", wrapper.wrap(prefix+"abcdefgh", 4))
				})
			}
		}
	}
}

func TestWrap_EscSeqReset(t *testing.T) {
	// a reset is final: the lines that follow must not bring the color back
	str := "\x1b[31mred text\x1b[0m and plain text"
	assert.Equal(t, "\x1b[31mred text\x1b[0m\nand plai\nn text", WrapHard(str, 8))
	assert.Equal(t, "\x1b[31mred text\x1b[0m\nand     \nplain   \ntext", WrapSoft(str, 8))
	assert.Equal(t, "\x1b[31mred text\x1b[0m\nand plai\nn text", WrapText(str, 8))

	// in the middle of a word that is broken
	assert.Equal(t, "\x1b[31ma b\x1b[0m\n\x1b[31mc\x1b[0mde\nf", WrapHard("\x1b[31ma bc\x1b[0mdef", 3))

	// and a color applies only from where it starts
	assert.Equal(t, "ab\nc\x1b[31md\x1b[0m", WrapHard("abc\x1b[31md\x1b[0m", 2))
	assert.Equal(t, "ab\nc\x1b[31md\x1b[0m\n\x1b[31mef\x1b[0m", WrapHard("abc\x1b[31mdef\x1b[0m", 2))
	assert.Equal(t, "ab\nc\x1b[31md\x1b[0m\n\x1b[31me\x1b[0m", WrapHard("abc\x1b[31mde", 2))
}

func TestWrap_EscSeqsBetweenSpaces(t *testing.T) {
	// escape sequences with whitespace around them have no width, and must
	// not leave the wrapped text with spaces (or lines) that the same text
	// without the escape sequences would not have
	wrappers := map[string]func(string, int) string{
		"WrapHard": WrapHard,
		"WrapSoft": WrapSoft,
		"WrapText": WrapText,
	}
	for _, str := range []string{
		"one \x1b[31m two three",
		"one  \x1b[1m \x1b[31m  two three",
		"\x1b[31m one two three",
		"one two three \x1b[0m",
		"\x1b[31mone two three \x1b[0m",
		"\x1b[31mone \x1b[0m two \x1b[32m three \x1b[0m",
		"one two \x1b[31m\n\x1b[0m three",
		"one \x1b]0;a title\a two three",
		"one two three \x1b]0;a title\a",
		"\x1b[2 q one \x1b[31m two three \x1b[0m",
		"世long\x1b[31mword  x \x1b[31m \x1b[31m界b\x1b[31me\x1b[31m\u0301\x1b[1;38;5;208m ",
	} {
		for name, wrap := range wrappers {
			for wrapLen := 1; wrapLen <= 14; wrapLen++ {
				assert.Equal(t, wrap(StripEscape(str), wrapLen), StripEscape(wrap(str, wrapLen)),
					"%s(%q, %d)", name, str, wrapLen)
			}
		}
	}

	// the escape sequences go with the word that follows them ...
	assert.Equal(t, "one\n\x1b[31mtwo\x1b[0m", WrapSoft("one \x1b[31m two", 3))
	assert.Equal(t, "one \x1b[31mt\x1b[0m\n\x1b[31mwo\x1b[0m", WrapHard("one \x1b[31m two", 5))
	// ... or with the last word, when none follows
	assert.Equal(t, "abcde\x1b[0m", WrapHard("abcde \x1b[0m", 5))
	assert.Equal(t, "abcde\x1b[0m", WrapSoft("abcde \x1b[0m", 5))
	assert.Equal(t, "\x1b[31mfoo \x1b[0m\n\x1b[31mbar\x1b[0m", WrapSoft("\x1b[31mfoo bar \x1b[0m", 4))
}

// TestWrap_GraphemeClusters ensures that a grapheme cluster (like an emoji with
// a skin tone) is moved to the next line as a whole when it does not fit in
// what is left of the line, and that it is split only if it is wider than a
// whole line.
func TestWrap_GraphemeClusters(t *testing.T) {
	thumbsUp := "\U0001F44D\U0001F3FD"                     // 4 columns
	family := "\U0001F468\u200D\U0001F469\u200D\U0001F467" // 6 columns
	flag := "\U0001F1E9\U0001F1EA"                         // 2 columns
	for _, wrap := range []struct {
		name string
		fn   func(string, int) string
	}{{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText}} {
		t.Run(wrap.name, func(t *testing.T) {
			assert.Equal(t, "ab\n"+thumbsUp+"\ncd", wrap.fn("ab"+thumbsUp+"cd", 4))
			assert.Equal(t, "a\n"+family, wrap.fn("a"+family, 6))
			assert.Equal(t, "ab\n"+flag+"c", wrap.fn("ab"+flag+"c", 3))
			assert.Equal(t, "abc\ne\u0301d", wrap.fn("abce\u0301d", 3))
			assert.Equal(t, "\x1b[31mab\x1b[0m\n\x1b[31m"+thumbsUp+"\x1b[0m\n\x1b[31mcd\x1b[0m",
				wrap.fn("\x1b[31mab"+thumbsUp+"cd\x1b[0m", 4))
			// wider than a whole line: split, to keep to the length
			assert.Equal(t, "\U0001F468\u200D\n\U0001F469\u200D\n\U0001F467", wrap.fn(family, 3))
			assert.Equal(t, "a\U0001F44D\n\U0001F3FDb", wrap.fn("a"+thumbsUp+"b", 3))
		})
	}
}

// TestWrap_MalformedSequences ensures that the text after an escape sequence
// that is cut short by a rune it cannot have is wrapped like any other text.
func TestWrap_MalformedSequences(t *testing.T) {
	for _, wrap := range []struct {
		name string
		fn   func(string, int) string
	}{{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText}} {
		t.Run(wrap.name, func(t *testing.T) {
			assert.Equal(t, "\x1b世界\nab", wrap.fn("\x1b世界ab", 4))
			assert.Equal(t, "\x1b[3世界\nab", wrap.fn("\x1b[3世界ab", 4))
			assert.Equal(t, "ab\x1bé \ncd", wrap.fn("ab\x1bé cd", 4))

			// the ESC that is left behind changes nothing about the wrapping
			for _, str := range []string{
				"ab\x1bé cd",
				"\x1b[31mab\x1bé cd efgh\x1b[0m",
				"\x1b]8;;http://a.test/\x1b\\ab\x1bé cd\x1b]8;;\x1b\\",
			} {
				without := strings.Replace(str, "\x1bé", "é", 1)
				assert.Equal(t, wrap.fn(without, 4), strings.Replace(wrap.fn(str, 4), "\x1bé", "é", 1), "str=%q", str)
			}
		})
	}
}

// TestWrap_SequencesCutShort ensures that a new line restarts the colors set by
// a sequence that follows one that an ESC cut short, and nothing of the latter.
func TestWrap_SequencesCutShort(t *testing.T) {
	for _, wrap := range []struct {
		name string
		fn   func(string, int) string
	}{{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText}} {
		t.Run(wrap.name, func(t *testing.T) {
			assert.Equal(t, "\x1b[3\x1b[31mabcd\x1b[0m\n\x1b[31mefgh\x1b[0m",
				wrap.fn("\x1b[3\x1b[31mabcdefgh", 4))
			assert.Equal(t, "\x1b(\x1b[31mabcd\x1b[0m\n\x1b[31mefgh\x1b[0m",
				wrap.fn("\x1b(\x1b[31mabcdefgh", 4))
			assert.Equal(t, "\x1b]0;title\x1b[31mabcd\x1b[0m\n\x1b[31mefgh\x1b[0m",
				wrap.fn("\x1b]0;title\x1b[31mabcdefgh", 4))
			// the ESC of an ST does not hide the colors set before the string
			assert.Equal(t, "\x1b[31m\x1b]0;title\x1b\\abcd\x1b[0m\n\x1b[31mefgh\x1b[0m",
				wrap.fn("\x1b[31m\x1b]0;title\x1b\\abcdefgh", 4))
		})
	}
}

func TestWrap_WideRunesNeverExceedWrapLen(t *testing.T) {
	wrapFuncs := map[string]func(string, int) string{
		"WrapHard": WrapHard,
		"WrapSoft": WrapSoft,
		"WrapText": WrapText,
	}
	for name, wrap := range wrapFuncs {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, "生\n命\n生\n命\n生\n命", wrap("生命生命生命", 3))
			assert.Equal(t, "a\n世\nb\n世", wrap("a世b世", 2))
			assert.Equal(t, "ab世\n世", wrap("ab世世", 4))
			assert.Equal(t, "\x1b[31m生\x1b[0m\n\x1b[31m命\x1b[0m\n\x1b[31m生\x1b[0m\n\x1b[31m命\x1b[0m",
				wrap("\x1b[31m生命生命\x1b[0m", 3))
			// a zero-width combining mark stays with its base rune
			assert.Equal(t, "abe\u0301\nd", wrap("abe\u0301d", 3))
			// a wide rune that can never fit is placed on a line of its own
			assert.Equal(t, "生\n命", wrap("生命", 1))

			for _, tc := range []struct {
				str     string
				wrapLen int
			}{
				{"生命生命生命", 3},
				{"ab 生命生命 cd", 3},
				{"生命 生命 生命", 5},
				{"abcd甲乙丙丁abcd", 5},
				{"\x1b[33m甲乙丙 丁 abc\x1b[0m", 3},
			} {
				for _, line := range strings.Split(wrap(tc.str, tc.wrapLen), "\n") {
					assert.LessOrEqual(t, StringWidthWithoutEscSequences(line), tc.wrapLen,
						"str=%q wrapLen=%d line=%q", tc.str, tc.wrapLen, line)
				}
			}
		})
	}
}

func ExampleWrapHard() {
	str := `The quick brown fox jumped over the lazy dog.

A big crocodile died empty-fanged, gulping horribly in jerking kicking little
motions. Nonchalant old Peter Quinn ruthlessly shot the under-water vermin with
Xavier yelling Zap!`
	strWrapped := WrapHard(str, 30)
	for idx, line := range strings.Split(strWrapped, "\n") {
		fmt.Printf("Line #%02d: '%s'\n", idx+1, line)
	}

	// Output: Line #01: 'The quick brown fox jumped ove'
	// Line #02: 'r the lazy dog.'
	// Line #03: ''
	// Line #04: 'A big crocodile died empty-fan'
	// Line #05: 'ged, gulping horribly in jerki'
	// Line #06: 'ng kicking little motions. Non'
	// Line #07: 'chalant old Peter Quinn ruthle'
	// Line #08: 'ssly shot the under-water verm'
	// Line #09: 'in with Xavier yelling Zap!'
}

func TestWrapHard(t *testing.T) {
	assert.Equal(t, "", WrapHard("Ghost", 0))
	assert.Equal(t, "G\nh\no\ns\nt", WrapHard("Ghost", 1))
	assert.Equal(t, "Gh\nos\nt", WrapHard("Ghost", 2))
	assert.Equal(t, "Gho\nst", WrapHard("Ghost", 3))
	assert.Equal(t, "Ghos\nt", WrapHard("Ghost", 4))
	assert.Equal(t, "Ghost", WrapHard("Ghost", 5))
	assert.Equal(t, "Ghost", WrapHard("Ghost", 6))
	assert.Equal(t, "Jo\nn \nSn\now", WrapHard("Jon\nSnow", 2))
	assert.Equal(t, "Jo\nn \nSn\now", WrapHard("Jon\nSnow\n", 2))
	assert.Equal(t, "Jon\nSno\nw", WrapHard("Jon\nSnow\n", 3))
	assert.Equal(t, "Jon i\ns a S\nnow", WrapHard("Jon is a Snow", 5))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\nSno\nw", WrapHard("\x1b[33mJon\x1b[0m\nSnow", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\nSno\nw", WrapHard("\x1b[33mJon\x1b[0m\nSnow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapHard("\x1b[33mJon Snow\x1b[0m", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapHard("\x1b[33mJon Snow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapHard("\x1b[33mJon Snow\n\x1b[0m", 3))

	assert.Equal(t, textTable, WrapHard(textTable, 27))
	assert.Equal(t, expectedUnBold, WrapHard(textUnBold, 23))
	assert.Equal(t, expectedWide, WrapHard(textWide, 10))
	assert.Equal(t, expectedWideColored, WrapHard(textWideColored, 10))
	// wide runes (width 2) must still wrap when wrapLen is odd, without any
	// line exceeding wrapLen: a rune that doesn't fit moves to the next line.
	assert.Equal(t, "世\n世\n世\n世\n世\n世", WrapHard("世世世世世世", 3))

	// text that fits is returned as it is, with its line breaks and spaces
	assert.Equal(t, "ab\ncd", WrapHard("ab\ncd", 4))
	assert.Equal(t, "a  b", WrapHard("a  b", 4))
	// a word that just fits in the rest of the line stays on it
	assert.Equal(t, "ab cd\nef", WrapHard("ab cd ef", 5))
	assert.Equal(t, "ab \x1b[31mcd\x1b[0m\nef", WrapHard("ab \x1b[31mcd\x1b[0m ef", 5))
	assert.Equal(t, "ab\u0301c\nde", WrapHard("ab\u0301c de", 3))
}

func TestWrapHard_ColoredWords(t *testing.T) {
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapHard("\x1b[33mJon Snow\x1b[0m", 3))
}

func ExampleWrapSoft() {
	str := `The quick brown fox jumped over the lazy dog.

A big crocodile died empty-fanged, gulping horribly in jerking kicking little
motions. Nonchalant old Peter Quinn ruthlessly shot the under-water vermin with
Xavier yelling Zap!`
	strWrapped := WrapSoft(str, 30)
	for idx, line := range strings.Split(strWrapped, "\n") {
		fmt.Printf("Line #%02d: '%s'\n", idx+1, line)
	}

	// Output: Line #01: 'The quick brown fox jumped    '
	// Line #02: 'over the lazy dog.'
	// Line #03: ''
	// Line #04: 'A big crocodile died          '
	// Line #05: 'empty-fanged, gulping horribly'
	// Line #06: 'in jerking kicking little     '
	// Line #07: 'motions. Nonchalant old Peter '
	// Line #08: 'Quinn ruthlessly shot the     '
	// Line #09: 'under-water vermin with Xavier'
	// Line #10: 'yelling Zap!'
}

func TestWrapSoft(t *testing.T) {
	assert.Equal(t, "", WrapSoft("Ghost", 0))
	assert.Equal(t, "G\nh\no\ns\nt", WrapSoft("Ghost", 1))
	assert.Equal(t, "Gh\nos\nt", WrapSoft("Ghost", 2))
	assert.Equal(t, "Gho\nst", WrapSoft("Ghost", 3))
	assert.Equal(t, "Ghos\nt", WrapSoft("Ghost", 4))
	assert.Equal(t, "Ghost", WrapSoft("Ghost", 5))
	assert.Equal(t, "Ghost", WrapSoft("Ghost", 6))
	assert.Equal(t, "Jo\nn \nSn\now", WrapSoft("Jon\nSnow", 2))
	assert.Equal(t, "Jo\nn \nSn\now", WrapSoft("Jon\nSnow\n", 2))
	assert.Equal(t, "Jon\nSno\nw", WrapSoft("Jon\nSnow\n", 3))
	assert.Equal(t, "Jon \nSnow", WrapSoft("Jon\nSnow", 4))
	assert.Equal(t, "Jon \nSnow", WrapSoft("Jon\nSnow\n", 4))
	assert.Equal(t, "Jon  \nis a \nSnow", WrapSoft("Jon is a Snow", 5))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\nSno\nw", WrapSoft("\x1b[33mJon\x1b[0m\nSnow", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\nSno\nw", WrapSoft("\x1b[33mJon\x1b[0m\nSnow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapSoft("\x1b[33mJon Snow\x1b[0m", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapSoft("\x1b[33mJon Snow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapSoft("\x1b[33mJon Snow\n\x1b[0m", 3))
	assert.Equal(t, "\x1b[33mJon \x1b[0m\n\x1b[33mSnow\x1b[0m", WrapSoft("\x1b[33mJon Snow\x1b[0m", 4))
	assert.Equal(t, "\x1b[33mJon \x1b[0m\n\x1b[33mSnow\x1b[0m\n\x1b[33m???\x1b[0m", WrapSoft("\x1b[33mJon Snow???\x1b[0m", 4))

	assert.Equal(t, textTable, WrapSoft(textTable, 27))
	assert.Equal(t, expectedUnBold, WrapSoft(textUnBold, 23))
	assert.Equal(t, expectedWide, WrapHard(textWide, 10))
	assert.Equal(t, expectedWideColored, WrapHard(textWideColored, 10))

	// text that fits is returned as it is, with its line breaks and spaces
	assert.Equal(t, "ab\ncd", WrapSoft("ab\ncd", 4))
	assert.Equal(t, "a  b", WrapSoft("a  b", 4))
	// a word as wide as a line goes on a line of its own, without a break
	assert.Equal(t, "ab   \ncdefg", WrapSoft("ab cdefg", 5))
	assert.Equal(t, "ab   \n\x1b[31mcdefg\x1b[0m", WrapSoft("ab \x1b[31mcdefg\x1b[0m", 5))
}

func ExampleWrapText() {
	str := `The quick brown fox jumped over the lazy dog.

A big crocodile died empty-fanged, gulping horribly in jerking kicking little
motions. Nonchalant old Peter Quinn ruthlessly shot the under-water vermin with
Xavier yelling Zap!`
	strWrapped := WrapText(str, 30)
	for idx, line := range strings.Split(strWrapped, "\n") {
		fmt.Printf("Line #%02d: '%s'\n", idx+1, line)
	}

	// Output: Line #01: 'The quick brown fox jumped ove'
	// Line #02: 'r the lazy dog.'
	// Line #03: ''
	// Line #04: 'A big crocodile died empty-fan'
	// Line #05: 'ged, gulping horribly in jerki'
	// Line #06: 'ng kicking little'
	// Line #07: 'motions. Nonchalant old Peter '
	// Line #08: 'Quinn ruthlessly shot the unde'
	// Line #09: 'r-water vermin with'
	// Line #10: 'Xavier yelling Zap!'
}

func TestWrapText(t *testing.T) {
	assert.Equal(t, "", WrapText("Ghost", 0))
	assert.Equal(t, "G\nh\no\ns\nt", WrapText("Ghost", 1))
	assert.Equal(t, "Gh\nos\nt", WrapText("Ghost", 2))
	assert.Equal(t, "Gho\nst", WrapText("Ghost", 3))
	assert.Equal(t, "Ghos\nt", WrapText("Ghost", 4))
	assert.Equal(t, "Ghost", WrapText("Ghost", 5))
	assert.Equal(t, "Ghost", WrapText("Ghost", 6))
	assert.Equal(t, "Jo\nn\nSn\now", WrapText("Jon\nSnow", 2))
	assert.Equal(t, "Jo\nn\nSn\now\n", WrapText("Jon\nSnow\n", 2))
	assert.Equal(t, "Jon\nSno\nw\n", WrapText("Jon\nSnow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\nSno\nw", WrapText("\x1b[33mJon\x1b[0m\nSnow", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\nSno\nw\n", WrapText("\x1b[33mJon\x1b[0m\nSnow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m", WrapText("\x1b[33mJon Snow\x1b[0m", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m\n", WrapText("\x1b[33mJon Snow\n", 3))
	assert.Equal(t, "\x1b[33mJon\x1b[0m\n\x1b[33mSno\x1b[0m\n\x1b[33mw\x1b[0m\n\x1b[0m", WrapText("\x1b[33mJon Snow\n\x1b[0m", 3))

	assert.Equal(t, textTable, WrapText(textTable, 27))
	assert.Equal(t, expectedUnBold, WrapText(textUnBold, 23))
	assert.Equal(t, expectedWide, WrapHard(textWide, 10))
	assert.Equal(t, expectedWideColored, WrapHard(textWideColored, 10))

	// text that fits is returned as it is, with its spaces
	assert.Equal(t, "a  b", WrapText("a  b", 4))
}

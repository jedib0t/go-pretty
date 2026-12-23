package text

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
)

func TestCursorSequences(t *testing.T) {
	// the Cursor type of this package emits CSI sequences that end in a byte
	// other than "m"; the helpers that measure, trim and pad text have to see
	// them as escape sequences, not as printable text
	cursorSeq, eraseSeq := CursorUp.Sprintn(3), EraseLine.Sprint()

	assert.Equal(t, 3, StringWidthWithoutEscSequences(cursorSeq+"abc"))
	assert.Equal(t, 3, StringWidthWithoutEscSequences(eraseSeq+"abc"))
	assert.Equal(t, 0, StringWidthWithoutEscSequences(cursorSeq))
	assert.Equal(t, 3, RuneCount(cursorSeq+"abc"))
	assert.Equal(t, 3, RuneWidthWithoutEscSequences(cursorSeq+"abc"))

	assert.Equal(t, 3, LongestLineLen(eraseSeq+"abc\ndef"))
	assert.Equal(t, 3, LongestLineLen(eraseSeq+"abc\ndef\n\x1b[31mxy\x1b[0m"))
	assert.Equal(t, 3, LongestLineLen(eraseSeq+"abc\n"+cursorSeq+"def"))

	assert.Equal(t, eraseSeq+"abc", Pad(eraseSeq+"abc", 3, ' '))
	assert.Equal(t, eraseSeq+"abc  ", Pad(eraseSeq+"abc", 5, ' '))

	assert.Equal(t, eraseSeq+"abc", Trim(eraseSeq+"abcdef", 3))
	// the sequences are kept while the visible text is trimmed
	assert.Equal(t, eraseSeq+"abc"+cursorSeq, Trim(eraseSeq+"abc"+cursorSeq+"def", 3))
	assert.Equal(t, cursorSeq+"abcd~", Snip(cursorSeq+"abcdef", 5, "~"))
	assert.Equal(t, cursorSeq+"a-b-c", InsertEveryN(cursorSeq+"abc", '-', 1))
	assert.Equal(t, cursorSeq+"ａｂｃ", Widen(cursorSeq+"abc"))
}

func ExampleInsertEveryN() {
	fmt.Printf("InsertEveryN(\"Ghost\", '-', 0): %#v\n", InsertEveryN("Ghost", '-', 0))
	fmt.Printf("InsertEveryN(\"Ghost\", '-', 1): %#v\n", InsertEveryN("Ghost", '-', 1))
	fmt.Printf("InsertEveryN(\"Ghost\", '-', 2): %#v\n", InsertEveryN("Ghost", '-', 2))
	fmt.Printf("InsertEveryN(\"Ghost\", '-', 3): %#v\n", InsertEveryN("Ghost", '-', 3))
	fmt.Printf("InsertEveryN(\"Ghost\", '-', 4): %#v\n", InsertEveryN("Ghost", '-', 4))
	fmt.Printf("InsertEveryN(\"Ghost\", '-', 5): %#v\n", InsertEveryN("Ghost", '-', 5))
	fmt.Printf("InsertEveryN(\"\\x1b[33mGhost\\x1b[0m\", '-', 0): %#v\n", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 0))
	fmt.Printf("InsertEveryN(\"\\x1b[33mGhost\\x1b[0m\", '-', 1): %#v\n", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 1))
	fmt.Printf("InsertEveryN(\"\\x1b[33mGhost\\x1b[0m\", '-', 2): %#v\n", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 2))
	fmt.Printf("InsertEveryN(\"\\x1b[33mGhost\\x1b[0m\", '-', 3): %#v\n", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 3))
	fmt.Printf("InsertEveryN(\"\\x1b[33mGhost\\x1b[0m\", '-', 4): %#v\n", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 4))
	fmt.Printf("InsertEveryN(\"\\x1b[33mGhost\\x1b[0m\", '-', 5): %#v\n", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 5))

	// Output: InsertEveryN("Ghost", '-', 0): "Ghost"
	// InsertEveryN("Ghost", '-', 1): "G-h-o-s-t"
	// InsertEveryN("Ghost", '-', 2): "Gh-os-t"
	// InsertEveryN("Ghost", '-', 3): "Gho-st"
	// InsertEveryN("Ghost", '-', 4): "Ghos-t"
	// InsertEveryN("Ghost", '-', 5): "Ghost"
	// InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 0): "\x1b[33mGhost\x1b[0m"
	// InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 1): "\x1b[33mG-h-o-s-t\x1b[0m"
	// InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 2): "\x1b[33mGh-os-t\x1b[0m"
	// InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 3): "\x1b[33mGho-st\x1b[0m"
	// InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 4): "\x1b[33mGhos-t\x1b[0m"
	// InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 5): "\x1b[33mGhost\x1b[0m"
}

func TestInsertEveryN(t *testing.T) {
	// zero-width runes (combining marks, newlines) never get a separator
	assert.Equal(t, "a-b-c\u0301", InsertEveryN("abc\u0301", '-', 1))
	assert.Equal(t, "a\u0301-b-c", InsertEveryN("a\u0301bc", '-', 1))
	assert.Equal(t, "a-b-c\n", InsertEveryN("abc\n", '-', 1))
	assert.Equal(t, "\u0301\n", InsertEveryN("\u0301\n", '-', 1))
	assert.Equal(t, "ab\u200b-cd", InsertEveryN("ab\u200bcd", '-', 2))
	// the count restarts on every line
	assert.Equal(t, "a-b\nc", InsertEveryN("ab\nc", '-', 1))
	assert.Equal(t, "ab-c\nab-c", InsertEveryN("abc\nabc", '-', 2))
	assert.Equal(t, "ab-c\r\nab-c", InsertEveryN("abc\r\nabc", '-', 2))
	assert.Equal(t, "\x1b[31mab-c\x1b[0m\nab-c", InsertEveryN("\x1b[31mabc\x1b[0m\nabc", '-', 2))
	// multi-byte runes
	assert.Equal(t, "é-a-b", InsertEveryN("éab", '-', 1))
	assert.Equal(t, "éa-b", InsertEveryN("éab", '-', 2))
	// wide runes; one crossing the N-th column gets the separator after it
	assert.Equal(t, "界-ab-c", InsertEveryN("界abc", '-', 2))
	assert.Equal(t, "a界-b", InsertEveryN("a界b", '-', 2))
	assert.Equal(t, "a界-bc-d", InsertEveryN("a界bcd", '-', 2))
	assert.Equal(t, "界-界", InsertEveryN("界界", '-', 1))
	// grapheme clusters are never split
	assert.Equal(t, "👨\u200d👩-x", InsertEveryN("👨\u200d👩x", '-', 2))
	assert.Equal(t, "👍🏽-x", InsertEveryN("👍🏽x", '-', 2))
	assert.Equal(t, "🇺🇸-🇯🇵", InsertEveryN("🇺🇸🇯🇵", '-', 1))
	// escape sequences
	assert.Equal(t, "\x1b[31mA-B-C-D-E-F\x1b[0m", InsertEveryN("\x1b[31mABCDEF\x1b[0m", '-', 1))
	assert.Equal(t, "\x1b[31m\u0301a-b\x1b[0m", InsertEveryN("\x1b[31m\u0301ab\x1b[0m", '-', 1))

	assert.Equal(t, "Ghost", InsertEveryN("Ghost", '-', 0))
	assert.Equal(t, "Gツhツoツsツt", InsertEveryN("Ghost", 'ツ', 1))
	assert.Equal(t, "G-h-o-s-t", InsertEveryN("Ghost", '-', 1))
	assert.Equal(t, "Gh-os-t", InsertEveryN("Ghost", '-', 2))
	assert.Equal(t, "Gho-st", InsertEveryN("Ghost", '-', 3))
	assert.Equal(t, "Ghos-t", InsertEveryN("Ghost", '-', 4))
	assert.Equal(t, "Ghost", InsertEveryN("Ghost", '-', 5))
	assert.Equal(t, "\x1b[33mGhost\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 0))
	assert.Equal(t, "\x1b[33mGツhツoツsツt\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", 'ツ', 1))
	assert.Equal(t, "\x1b[33mG-h-o-s-t\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 1))
	assert.Equal(t, "\x1b[33mGh-os-t\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 2))
	assert.Equal(t, "\x1b[33mGho-st\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 3))
	assert.Equal(t, "\x1b[33mGhos-t\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 4))
	assert.Equal(t, "\x1b[33mGhost\x1b[0m", InsertEveryN("\x1b[33mGhost\x1b[0m", '-', 5))
	assert.Equal(t, "G\x1b]8;;http://example.com\x1b\\-h-o-s-t\x1b]8;;\x1b\\", InsertEveryN("G\x1b]8;;http://example.com\x1b\\host\x1b]8;;\x1b\\", '-', 1))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\G-h-o-s-t\x1b]8;;\x1b\\", InsertEveryN("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", '-', 1))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\G-h-o-s\x1b]8;;\x1b\\-t", InsertEveryN("\x1b]8;;http://example.com\x1b\\Ghos\x1b]8;;\x1b\\t", '-', 1))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Gツhツoツsツt\x1b]8;;\x1b\\", InsertEveryN("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 'ツ', 1))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Ghツosツt\x1b]8;;\x1b\\", InsertEveryN("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 'ツ', 2))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", InsertEveryN("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", '-', 5))
}

func ExampleLongestLineLen() {
	fmt.Printf("LongestLineLen(\"\"): %d\n", LongestLineLen(""))
	fmt.Printf("LongestLineLen(\"\\n\\n\"): %d\n", LongestLineLen("\n\n"))
	fmt.Printf("LongestLineLen(\"Ghost\"): %d\n", LongestLineLen("Ghost"))
	fmt.Printf("LongestLineLen(\"Ghostツ\"): %d\n", LongestLineLen("Ghostツ"))
	fmt.Printf("LongestLineLen(\"Winter\\nIs\\nComing\"): %d\n", LongestLineLen("Winter\nIs\nComing"))
	fmt.Printf("LongestLineLen(\"Mother\\nOf\\nDragons\"): %d\n", LongestLineLen("Mother\nOf\nDragons"))
	fmt.Printf("LongestLineLen(\"\\x1b[33mMother\\x1b[0m\\nOf\\nDragons\"): %d\n", LongestLineLen("\x1b[33mMother\x1b[0m\nOf\nDragons"))

	// Output: LongestLineLen(""): 0
	// LongestLineLen("\n\n"): 0
	// LongestLineLen("Ghost"): 5
	// LongestLineLen("Ghostツ"): 7
	// LongestLineLen("Winter\nIs\nComing"): 6
	// LongestLineLen("Mother\nOf\nDragons"): 7
	// LongestLineLen("\x1b[33mMother\x1b[0m\nOf\nDragons"): 7
}

func TestLongestLineLen(t *testing.T) {
	assert.Equal(t, 0, LongestLineLen(""))
	assert.Equal(t, 0, LongestLineLen("\n\n"))
	assert.Equal(t, 5, LongestLineLen("Ghost"))
	assert.Equal(t, 7, LongestLineLen("Ghostツ"))
	assert.Equal(t, 6, LongestLineLen("Winter\nIs\nComing"))
	assert.Equal(t, 7, LongestLineLen("Mother\nOf\nDragons"))
	assert.Equal(t, 7, LongestLineLen("\x1b[33mMother\x1b[0m\nOf\nDragons"))
	assert.Equal(t, 7, LongestLineLen("Mother\nOf\n\x1b]8;;http://example.com\x1b\\Dragons\x1b]8;;\x1b\\"))
	assert.Equal(t, 10, LongestLineLen(Hyperlink("C:\\Windows", "C:\\Windows")))
}

func TestLongHyperlinkInterrupted(t *testing.T) {
	prefix := "\x1b]8;;"
	// The ESC that starts a new sequence lands just beyond the buffer limit.
	input := prefix + strings.Repeat("x", escSeqMaxLength-len(prefix)) + "\x1b[31mvisible"
	assert.Equal(t, 7, StringWidthWithoutEscSequences(input))
	assert.Equal(t, "visible", StripEscape(input))
	es := EscSeqParser{}
	assert.Equal(t, "\x1b[31m", es.ParseString(input))
}

func TestLongHyperlinkText(t *testing.T) {
	for _, terminator := range []struct {
		name, value string
	}{
		{"ST", "\x1b\\"},
		{"BEL", "\a"},
	} {
		for _, length := range []int{100, escSeqMaxLength - 1, escSeqMaxLength, escSeqMaxLength + 1, escSeqMaxLength + 2, 3 * escSeqMaxLength} {
			t.Run(fmt.Sprintf("%s/%d", terminator.name, length), func(t *testing.T) {
				prefix := "\x1b]8;id=docs;https://example.com/"
				start := prefix + strings.Repeat("x", length-len(prefix)-len(terminator.value)) + terminator.value
				end := "\x1b]8;;" + terminator.value
				link := start + "世界" + end

				assert.Equal(t, 4, StringWidthWithoutEscSequences(link))
				assert.Equal(t, 12, LongestLineLen("See "+link+" now\nnext"))
				assert.Equal(t, "See 世界 now\nnext", StripEscape("See "+link+" now\nnext"))
				assert.Equal(t, start+"世"+end, Trim(link, 2))
			})
		}
	}
}

func TestOverrideRuneWidthEastAsianWidth(t *testing.T) {
	originalValue := rwCondition.EastAsianWidth
	defer func() {
		rwCondition.EastAsianWidth = originalValue
	}()

	// Box drawing characters (U+2500-U+257F) are now always reported as width 1,
	// regardless of the EastAsianWidth setting. This fixes alignment issues
	// that previously occurred when LANG was set to something like 'zh_CN.UTF-8'.
	// Previously, '╋' would be reported as width 2 when EastAsianWidth was true.
	OverrideRuneWidthEastAsianWidth(true)
	assert.Equal(t, 1, StringWidthWithoutEscSequences("╋"), "Box drawing character should always be width 1, even when EastAsianWidth is true")
	OverrideRuneWidthEastAsianWidth(false)
	assert.Equal(t, 1, StringWidthWithoutEscSequences("╋"), "Box drawing character should always be width 1, even when EastAsianWidth is false")

	// Verify that block elements (U+2580-U+259F) are also handled correctly.
	// These are used in progress indicators and should always be width 1.
	OverrideRuneWidthEastAsianWidth(true)
	assert.Equal(t, 1, StringWidthWithoutEscSequences("█"), "Block element should always be width 1, even when EastAsianWidth is true")
	assert.Equal(t, 1, StringWidthWithoutEscSequences("▒"), "Block element should always be width 1, even when EastAsianWidth is true")
	assert.Equal(t, 1, StringWidthWithoutEscSequences("▓"), "Block element should always be width 1, even when EastAsianWidth is true")
	OverrideRuneWidthEastAsianWidth(false)
	assert.Equal(t, 1, StringWidthWithoutEscSequences("█"), "Block element should always be width 1, even when EastAsianWidth is false")
	assert.Equal(t, 1, StringWidthWithoutEscSequences("▒"), "Block element should always be width 1, even when EastAsianWidth is false")
	assert.Equal(t, 1, StringWidthWithoutEscSequences("▓"), "Block element should always be width 1, even when EastAsianWidth is false")

	// The first and the last rune of each of those ranges.
	OverrideRuneWidthEastAsianWidth(true)
	for _, r := range []rune{'\u2500', '\u257f', '\u2580', '\u259f'} {
		assert.Equal(t, 1, RuneWidth(r), "%U", r)
	}
	OverrideRuneWidthEastAsianWidth(false)

	// Verify that actual East Asian characters are still handled correctly.
	// Note: The runewidth library reports 'ツ' as width 2 regardless of the
	// EastAsianWidth setting, as it's inherently a full-width character.
	OverrideRuneWidthEastAsianWidth(true)
	assert.Equal(t, 2, StringWidthWithoutEscSequences("ツ"), "East Asian character should be width 2")
	OverrideRuneWidthEastAsianWidth(false)
	assert.Equal(t, 2, StringWidthWithoutEscSequences("ツ"), "East Asian character should be width 2")

	// StringWidth has to agree with RuneWidth and StringWidthWithoutEscSequences
	// on box drawing and block element characters.
	for _, eastAsianWidth := range []bool{true, false} {
		OverrideRuneWidthEastAsianWidth(eastAsianWidth)
		for _, str := range []string{"╋", "█", "▒", "▓", "┌──┐", "│ツ│"} {
			assert.Equal(t, StringWidthWithoutEscSequences(str), StringWidth(str),
				"StringWidth(%q) should match StringWidthWithoutEscSequences with EastAsianWidth=%v", str, eastAsianWidth)
		}
		assert.Equal(t, 4, StringWidth("┌──┐"), "Box drawing characters should always be width 1")
		assert.Equal(t, 4, StringWidth("│ツ│"), "East Asian characters should still be width 2")

		// A Prepend character joins the box drawing character after it into one
		// grapheme cluster. Counting per cluster keeps the two in one cell
		// rather than charging for each separately.
		assert.Equal(t, 4, StringWidth("aツ\u0600─"),
			"a Prepend before a box drawing character should still be one cluster with EastAsianWidth=%v", eastAsianWidth)
	}
	OverrideRuneWidthEastAsianWidth(false)
}

func ExamplePad() {
	fmt.Printf("%#v\n", Pad("Ghost", 0, ' '))
	fmt.Printf("%#v\n", Pad("Ghost", 3, ' '))
	fmt.Printf("%#v\n", Pad("Ghost", 5, ' '))
	fmt.Printf("%#v\n", Pad("\x1b[33mGhost\x1b[0m", 7, '-'))
	fmt.Printf("%#v\n", Pad("\x1b[33mGhost\x1b[0m", 10, '.'))
	fmt.Printf("%#v\n", Pad("Ghost", 10, '界'))

	// Output: "Ghost"
	// "Ghost"
	// "Ghost"
	// "\x1b[33mGhost\x1b[0m--"
	// "\x1b[33mGhost\x1b[0m....."
	// "Ghost界界"
}

func TestPad(t *testing.T) {
	assert.Equal(t, "Ghost", Pad("Ghost", 0, ' '))
	assert.Equal(t, "Ghost", Pad("Ghost", 3, ' '))
	assert.Equal(t, "Ghost", Pad("Ghost", 5, ' '))
	assert.Equal(t, "Ghost  ", Pad("Ghost", 7, ' '))
	assert.Equal(t, "Ghost.....", Pad("Ghost", 10, '.'))
	assert.Equal(t, "\x1b[33mGhost\x1b[0  ", Pad("\x1b[33mGhost\x1b[0", 7, ' '))
	assert.Equal(t, "\x1b[33mGhost\x1b[0.....", Pad("\x1b[33mGhost\x1b[0", 10, '.'))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\  ", Pad("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 7, ' '))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\.....", Pad("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 10, '.'))
	assert.Equal(t, "Ghost界界", Pad("Ghost", 9, '界'))
	assert.Equal(t, "Ghost界界", Pad("Ghost", 10, '界'))
	assert.Equal(t, "界界界", Pad("界", 6, '界'))
	assert.Equal(t, "Ghost", Pad("Ghost", 7, '\u0301'))
}

func ExampleProcessCRLF() {
	fmt.Printf("%#v\n", ProcessCRLF("abc"))
	fmt.Printf("%#v\n", ProcessCRLF("abc\r\ndef"))
	fmt.Printf("%#v\n", ProcessCRLF("abc\r\ndef\rghi"))
	fmt.Printf("%#v\n", ProcessCRLF("abc\r\ndef\rghi\njkl"))
	fmt.Printf("%#v\n", ProcessCRLF("abc\r\ndef\rghi\njkl\r"))
	fmt.Printf("%#v\n", ProcessCRLF("abc\r\ndef\rghi\rjkl\rmn"))

	// Output: "abc"
	// "abc\ndef"
	// "abc\nghi"
	// "abc\nghi\njkl"
	// "abc\nghi\njkl"
	// "abc\nmnl"
}

func TestProcessCRLF(t *testing.T) {
	assert.Equal(t, "abc", ProcessCRLF("abc"))
	assert.Equal(t, "abc\ndef", ProcessCRLF("abc\r\ndef"))
	assert.Equal(t, "abc\nghi", ProcessCRLF("abc\r\ndef\rghi"))
	assert.Equal(t, "abc\nghi\njkl", ProcessCRLF("abc\r\ndef\rghi\njkl"))
	assert.Equal(t, "abc\nghi\njkl", ProcessCRLF("abc\r\ndef\rghi\njkl\r"))
	assert.Equal(t, "abc\nmnl", ProcessCRLF("abc\r\ndef\rghi\rjkl\rmn"))
}

func ExampleRepeatAndTrim() {
	fmt.Printf("RepeatAndTrim(\"\", 5): %#v\n", RepeatAndTrim("", 5))
	fmt.Printf("RepeatAndTrim(\"Ghost\", 0): %#v\n", RepeatAndTrim("Ghost", 0))
	fmt.Printf("RepeatAndTrim(\"Ghost\", 3): %#v\n", RepeatAndTrim("Ghost", 3))
	fmt.Printf("RepeatAndTrim(\"Ghost\", 5): %#v\n", RepeatAndTrim("Ghost", 5))
	fmt.Printf("RepeatAndTrim(\"Ghost\", 7): %#v\n", RepeatAndTrim("Ghost", 7))
	fmt.Printf("RepeatAndTrim(\"Ghost\", 10): %#v\n", RepeatAndTrim("Ghost", 10))

	// Output: RepeatAndTrim("", 5): ""
	// RepeatAndTrim("Ghost", 0): ""
	// RepeatAndTrim("Ghost", 3): "Gho"
	// RepeatAndTrim("Ghost", 5): "Ghost"
	// RepeatAndTrim("Ghost", 7): "GhostGh"
	// RepeatAndTrim("Ghost", 10): "GhostGhost"
}

func TestRepeatAndTrim(t *testing.T) {
	assert.Equal(t, "", RepeatAndTrim("", 5))
	assert.Equal(t, "", RepeatAndTrim("Ghost", 0))
	assert.Equal(t, "Gho", RepeatAndTrim("Ghost", 3))
	assert.Equal(t, "Ghost", RepeatAndTrim("Ghost", 5))
	assert.Equal(t, "GhostGh", RepeatAndTrim("Ghost", 7))
	assert.Equal(t, "GhostGhost", RepeatAndTrim("Ghost", 10))
	assert.Equal(t, "───", RepeatAndTrim("─", 3))
	assert.Equal(t, "", RepeatAndTrim("Ghost", -5))
	assert.Equal(t, "", RepeatAndTrim("\x1b[33mGhost\x1b[0m", 0))
	// the display width is what counts, not the number of runes
	assert.Equal(t, "生命生", RepeatAndTrim("生命", 6))
	assert.Equal(t, "生命", RepeatAndTrim("生命", 5))
	assert.Equal(t, "", RepeatAndTrim("生", 1))
	assert.Equal(t, "e\u0301e\u0301e\u0301", RepeatAndTrim("e\u0301", 3))
	assert.Equal(t, "\u0301", RepeatAndTrim("\u0301", 5))
	// escape sequences around the text are used once, around the repeated text
	assert.Equal(t, "\x1b[31mxxxxx\x1b[0m", RepeatAndTrim("\x1b[31mx\x1b[0m", 5))
	assert.Equal(t, "\x1b[31mxy\x1b[0m", RepeatAndTrim("\x1b[31mxyz\x1b[0m", 2))
	assert.Equal(t, "\x1b[31mxyz\x1b[0m", RepeatAndTrim("\x1b[31mxyz\x1b[0m", 3))
	assert.Equal(t, "\x1b[31mxyzxyzx\x1b[0m", RepeatAndTrim("\x1b[31mxyz\x1b[0m", 7))
	assert.Equal(t, "\x1b[31mababa", RepeatAndTrim("\x1b[31mab", 5))
	assert.Equal(t, "aba\x1b[0m", RepeatAndTrim("ab\x1b[0m", 3))
	assert.Equal(t, "\x1b[31m\x1b[0m", RepeatAndTrim("\x1b[31m\x1b[0m", 5))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\GhostGh\x1b]8;;\x1b\\",
		RepeatAndTrim("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 7))
	// escape sequences within the text are repeated along with the text
	assert.Equal(t, "\x1b[31ma\x1b[34mb\x1b[31ma\x1b[34mb\x1b[31ma\x1b[34m\x1b[0m",
		RepeatAndTrim("\x1b[31ma\x1b[34mb\x1b[0m", 5))
	assert.Equal(t, "\x1b[31ma\x1b[34mb\x1b[0m", RepeatAndTrim("\x1b[31ma\x1b[34mb\x1b[0m", 2))
}

func ExampleRuneCount() {
	fmt.Printf("RuneCount(\"\"): %d\n", RuneCount(""))
	fmt.Printf("RuneCount(\"Ghost\"): %d\n", RuneCount("Ghost"))
	fmt.Printf("RuneCount(\"Ghostツ\"): %d\n", RuneCount("Ghostツ"))
	fmt.Printf("RuneCount(\"\\x1b[33mGhost\\x1b[0m\"): %d\n", RuneCount("\x1b[33mGhost\x1b[0m"))
	fmt.Printf("RuneCount(\"\\x1b[33mGhost\\x1b[0\"): %d\n", RuneCount("\x1b[33mGhost\x1b[0"))

	// Output: RuneCount(""): 0
	// RuneCount("Ghost"): 5
	// RuneCount("Ghostツ"): 7
	// RuneCount("\x1b[33mGhost\x1b[0m"): 5
	// RuneCount("\x1b[33mGhost\x1b[0"): 5
}

func TestRuneCount(t *testing.T) {
	assert.Equal(t, 0, RuneCount(""))
	assert.Equal(t, 5, RuneCount("Ghost"))
	assert.Equal(t, 7, RuneCount("Ghostツ"))
	assert.Equal(t, 5, RuneCount("\x1b[33mGhost\x1b[0m"))
	assert.Equal(t, 5, RuneCount("\x1b[33mGhost\x1b[0"))
	assert.Equal(t, 5, RuneCount("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\"))
}

func ExampleRuneWidth() {
	fmt.Printf("RuneWidth('A'): %d\n", RuneWidth('A'))
	fmt.Printf("RuneWidth('ツ'): %d\n", RuneWidth('ツ'))
	fmt.Printf("RuneWidth('⊙'): %d\n", RuneWidth('⊙'))
	fmt.Printf("RuneWidth('︿'): %d\n", RuneWidth('︿'))
	fmt.Printf("RuneWidth(rune(27)): %d\n", RuneWidth(rune(27))) // ANSI escape sequence

	// Output: RuneWidth('A'): 1
	// RuneWidth('ツ'): 2
	// RuneWidth('⊙'): 1
	// RuneWidth('︿'): 2
	// RuneWidth(rune(27)): 0
}

func TestRuneWidth(t *testing.T) {
	assert.Equal(t, 1, RuneWidth('A'))
	assert.Equal(t, 2, RuneWidth('ツ'))
	assert.Equal(t, 1, RuneWidth('⊙'))
	assert.Equal(t, 2, RuneWidth('︿'))
	assert.Equal(t, 0, RuneWidth(rune(27))) // ANSI escape sequence
}

func TestRuneWidth_ASCII(t *testing.T) {
	originalValue := rwCondition.EastAsianWidth
	defer func() {
		rwCondition.EastAsianWidth = originalValue
	}()

	// the shortcut for ASCII must agree with runewidth, whatever the locale
	for _, eastAsianWidth := range []bool{false, true} {
		OverrideRuneWidthEastAsianWidth(eastAsianWidth)
		for r := rune(-1); r < utf8.RuneSelf; r++ {
			assert.Equal(t, rwCondition.RuneWidth(r), RuneWidth(r),
				"rune %#x with EastAsianWidth=%v", r, eastAsianWidth)
		}
	}
}

func TestRuneWidth_NonSpacingMarks(t *testing.T) {
	// marks drawn on the letter before them take no cell of their own
	for _, tc := range []struct {
		word  string
		width int
	}{
		{"\u0645\u064f\u062d\u064e\u0645\u0651\u064e\u062f", 4}, // Arabic: 4 letters, 4 harakat
		{"\u0627\u0644\u0642\u0631\u0622\u0646\u064f", 6},       // Arabic: 6 letters, 1 haraka
		{"\u05e9\u05b8\u05c1\u05dc\u05d5\u05b9\u05dd", 4},       // Hebrew: 4 letters, 3 points
		{"\u0915\u093c\u0915\u093c", 2},                         // Devanagari: ka+nukta, twice
		{"\u0e17\u0e35\u0e48", 1},                               // Thai: letter, vowel sign, tone mark
	} {
		assert.Equal(t, tc.width, StringWidthWithoutEscSequences(tc.word), "word=%q", tc.word)
		assert.Equal(t, tc.width, StringWidth(tc.word), "word=%q", tc.word)
		assert.Equal(t, tc.word, Trim(tc.word, tc.width), "word=%q", tc.word)
	}
}

func ExampleRuneWidthWithoutEscSequences() {
	fmt.Printf("RuneWidthWithoutEscSequences(\"\"): %d\n", RuneWidthWithoutEscSequences(""))
	fmt.Printf("RuneWidthWithoutEscSequences(\"Ghost\"): %d\n", RuneWidthWithoutEscSequences("Ghost"))
	fmt.Printf("RuneWidthWithoutEscSequences(\"Ghostツ\"): %d\n", RuneWidthWithoutEscSequences("Ghostツ"))
	fmt.Printf("RuneWidthWithoutEscSequences(\"\\x1b[33mGhost\\x1b[0m\"): %d\n", RuneWidthWithoutEscSequences("\x1b[33mGhost\x1b[0m"))
	fmt.Printf("RuneWidthWithoutEscSequences(\"\\x1b[33mGhost\\x1b[0\"): %d\n", RuneWidthWithoutEscSequences("\x1b[33mGhost\x1b[0"))

	// Output: RuneWidthWithoutEscSequences(""): 0
	// RuneWidthWithoutEscSequences("Ghost"): 5
	// RuneWidthWithoutEscSequences("Ghostツ"): 7
	// RuneWidthWithoutEscSequences("\x1b[33mGhost\x1b[0m"): 5
	// RuneWidthWithoutEscSequences("\x1b[33mGhost\x1b[0"): 5
}

func TestRuneWidthWithoutEscSequences(t *testing.T) {
	assert.Equal(t, 0, RuneWidthWithoutEscSequences(""))
	assert.Equal(t, 5, RuneWidthWithoutEscSequences("Ghost"))
	assert.Equal(t, 7, RuneWidthWithoutEscSequences("Ghostツ"))
	assert.Equal(t, 5, RuneWidthWithoutEscSequences("\x1b[33mGhost\x1b[0m"))
	assert.Equal(t, 5, RuneWidthWithoutEscSequences("\x1b[33mGhost\x1b[0"))
	assert.Equal(t, 5, RuneWidthWithoutEscSequences("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\"))
}

func ExampleSnip() {
	fmt.Printf("Snip(\"Ghost\", 0, \"~\"): %#v\n", Snip("Ghost", 0, "~"))
	fmt.Printf("Snip(\"Ghost\", 1, \"~\"): %#v\n", Snip("Ghost", 1, "~"))
	fmt.Printf("Snip(\"Ghost\", 3, \"~\"): %#v\n", Snip("Ghost", 3, "~"))
	fmt.Printf("Snip(\"Ghost\", 5, \"~\"): %#v\n", Snip("Ghost", 5, "~"))
	fmt.Printf("Snip(\"Ghost\", 7, \"~\"): %#v\n", Snip("Ghost", 7, "~"))
	fmt.Printf("Snip(\"\\x1b[33mGhost\\x1b[0m\", 7, \"~\"): %#v\n", Snip("\x1b[33mGhost\x1b[0m", 7, "~"))

	// Output: Snip("Ghost", 0, "~"): "Ghost"
	// Snip("Ghost", 1, "~"): "~"
	// Snip("Ghost", 3, "~"): "Gh~"
	// Snip("Ghost", 5, "~"): "Ghost"
	// Snip("Ghost", 7, "~"): "Ghost"
	// Snip("\x1b[33mGhost\x1b[0m", 7, "~"): "\x1b[33mGhost\x1b[0m"
}

func TestSnip(t *testing.T) {
	assert.Equal(t, "Ghost", Snip("Ghost", 0, "~"))
	assert.Equal(t, "~", Snip("Ghost", 1, "~"))
	assert.Equal(t, "Gh~", Snip("Ghost", 3, "~"))
	assert.Equal(t, "Ghost", Snip("Ghost", 5, "~"))
	assert.Equal(t, "Ghost", Snip("Ghost", 7, "~"))
	// indicators wider than the target must also be trimmed
	assert.Equal(t, ".", Snip("Ghost", 1, "..."))
	assert.Equal(t, "..", Snip("Ghost", 2, "..."))
	assert.Equal(t, "\x1b[33m..\x1b[0m", Snip("Ghost", 2, "\x1b[33m...\x1b[0m"))
	assert.Equal(t, "G", Snip("Ghost", 1, "生命"))
	assert.Equal(t, "G生", Snip("Ghost", 3, "生命"))
	assert.Equal(t, "Ghost", Snip("Ghost", 5, "......"))
	assert.Equal(t, "\x1b[33mGhost\x1b[0m", Snip("\x1b[33mGhost\x1b[0m", 7, "~"))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", Snip("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 7, "~"))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Gh\x1b]8;;\x1b\\~", Snip("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 3, "~"))
	assert.Equal(t, "\x1b[33m\x1b]8;;http://example.com\x1b\\Gh\x1b]8;;\x1b\\\x1b[0m~", Snip("\x1b[33m\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\\x1b[0m", 3, "~"))
	// wide East Asian characters count as two columns
	assert.Equal(t, "生命~", Snip("生命生命生命", 5, "~"))
	assert.Equal(t, "生命生命", Snip("生命生命", 8, "~"))
	// grapheme clusters are never cut in the middle
	assert.Equal(t, "~", Snip("\U0001F468\u200D\U0001F469\u200D\U0001F467", 3, "~"))
	assert.Equal(t, "a~", Snip("a\U0001F468\u200D\U0001F469\u200D\U0001F467", 3, "~"))
}

func ExampleStringWidth() {
	fmt.Printf("StringWidth(\"Ghost 生命\"): %d\n", StringWidth("Ghost 生命"))
	fmt.Printf("StringWidth(\"\\x1b[33mGhost 生命\\x1b[0m\"): %d\n", StringWidth("\x1b[33mGhost 生命\x1b[0m"))

	// Output: StringWidth("Ghost 生命"): 10
	// StringWidth("\x1b[33mGhost 生命\x1b[0m"): 17
}

func TestStringWidth(t *testing.T) {
	assert.Equal(t, 10, StringWidth("Ghost 生命"))
	assert.Equal(t, 17, StringWidth("\x1b[33mGhost 生命\x1b[0m"))
	assert.Equal(t, 4, StringWidth("┌──┐"))
	// a cluster is as wide as the first rune in it with a width: the Syriac
	// abbreviation mark has none, and goes with the letter after it
	assert.Equal(t, 1, StringWidth("\u070fa"))
}

func ExampleStringWidthWithoutEscSequences() {
	fmt.Printf("StringWidthWithoutEscSequences(\"\"): %d\n", StringWidthWithoutEscSequences(""))
	fmt.Printf("StringWidthWithoutEscSequences(\"Ghost\"): %d\n", StringWidthWithoutEscSequences("Ghost"))
	fmt.Printf("StringWidthWithoutEscSequences(\"Ghostツ\"): %d\n", StringWidthWithoutEscSequences("Ghostツ"))
	fmt.Printf("StringWidthWithoutEscSequences(\"\\x1b[33mGhost\\x1b[0m\"): %d\n", StringWidthWithoutEscSequences("\x1b[33mGhost\x1b[0m"))
	fmt.Printf("StringWidthWithoutEscSequences(\"\\x1b[33mGhost\\x1b[0\"): %d\n", StringWidthWithoutEscSequences("\x1b[33mGhost\x1b[0"))
	fmt.Printf("StringWidthWithoutEscSequences(\"Ghost 生命\"): %d\n", StringWidthWithoutEscSequences("Ghost 生命"))
	fmt.Printf("StringWidthWithoutEscSequences(\"\\x1b[33mGhost 生命\\x1b[0m\"): %d\n", StringWidthWithoutEscSequences("\x1b[33mGhost 生命\x1b[0m"))

	// Output: StringWidthWithoutEscSequences(""): 0
	// StringWidthWithoutEscSequences("Ghost"): 5
	// StringWidthWithoutEscSequences("Ghostツ"): 7
	// StringWidthWithoutEscSequences("\x1b[33mGhost\x1b[0m"): 5
	// StringWidthWithoutEscSequences("\x1b[33mGhost\x1b[0"): 5
	// StringWidthWithoutEscSequences("Ghost 生命"): 10
	// StringWidthWithoutEscSequences("\x1b[33mGhost 生命\x1b[0m"): 10
}

func TestStringWidthWithoutEscSequences(t *testing.T) {
	assert.Equal(t, 0, StringWidthWithoutEscSequences(""))
	assert.Equal(t, 5, StringWidthWithoutEscSequences("Ghost"))
	assert.Equal(t, 7, StringWidthWithoutEscSequences("Ghostツ"))
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b[33mGhost\x1b[0m"))
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b[33mGhost\x1b[0"))
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\"))
	assert.Equal(t, 10, StringWidthWithoutEscSequences("Ghost 生命"))
	assert.Equal(t, 10, StringWidthWithoutEscSequences("\x1b[33mGhost 生命\x1b[0m"))
}

func TestStringWidthWithoutEscSequences_LoneEscapeSequences(t *testing.T) {
	// ESC sequences that are neither CSI nor OSI ("ESC 7" saves the cursor,
	// "ESC c" resets the terminal, "ESC ( B" picks a charset) must not make
	// the text that follows them invisible to measurement and cutting
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b7Ghost"))
	assert.Equal(t, 3, StringWidthWithoutEscSequences("a\x1bQbc"))
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b(Bworld"))
	assert.Equal(t, "\x1bcHel", Trim("\x1bcHello", 3))

	// the title of the window, as set by a shell prompt, takes no space
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b]0;user@host: ~\aGhost"))
	assert.Equal(t, "\x1b]0;user@host: ~\aGho", Trim("\x1b]0;user@host: ~\aGhost", 3))

	// a rune that an escape sequence cannot have is text, and so is what
	// follows it
	assert.Equal(t, 7, StringWidthWithoutEscSequences("\x1b世界Jon"))
	assert.Equal(t, "\x1b世", Trim("\x1b世界Jon", 3))
	assert.Equal(t, "\x1b[3世界J", Trim("\x1b[3世界Jon", 5))
	assert.Equal(t, "\x1b世界..", Pad("\x1b世界", 6, '.'))
	assert.Equal(t, "\x1bé-J-o-n", InsertEveryN("\x1béJon", '-', 1))
	assert.Equal(t, "\x1b世Ｊｏｎ", Widen("\x1b世Jon"))

	// only the rune right after the ESC decides the kind of sequence: after an
	// intermediate byte, the runes that would start a string or a CSI sequence
	// are final bytes like any other
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b(XGhost"))
	assert.Equal(t, 5, StringWidthWithoutEscSequences("\x1b#PGhost"))
	assert.Equal(t, 8, StringWidthWithoutEscSequences("\x1b([31mGhost"))
}

func ExampleTrim() {
	fmt.Printf("Trim(\"Ghost\", 0): %#v\n", Trim("Ghost", 0))
	fmt.Printf("Trim(\"Ghost\", 3): %#v\n", Trim("Ghost", 3))
	fmt.Printf("Trim(\"Ghost\", 6): %#v\n", Trim("Ghost", 6))
	fmt.Printf("Trim(\"\\x1b[33mGhost\\x1b[0m\", 0): %#v\n", Trim("\x1b[33mGhost\x1b[0m", 0))
	fmt.Printf("Trim(\"\\x1b[33mGhost\\x1b[0m\", 3): %#v\n", Trim("\x1b[33mGhost\x1b[0m", 3))
	fmt.Printf("Trim(\"\\x1b[33mGhost\\x1b[0m\", 6): %#v\n", Trim("\x1b[33mGhost\x1b[0m", 6))

	// Output: Trim("Ghost", 0): ""
	// Trim("Ghost", 3): "Gho"
	// Trim("Ghost", 6): "Ghost"
	// Trim("\x1b[33mGhost\x1b[0m", 0): ""
	// Trim("\x1b[33mGhost\x1b[0m", 3): "\x1b[33mGho\x1b[0m"
	// Trim("\x1b[33mGhost\x1b[0m", 6): "\x1b[33mGhost\x1b[0m"
}

func TestTrim(t *testing.T) {
	assert.Equal(t, "", Trim("Ghost", 0))
	assert.Equal(t, "Gho", Trim("Ghost", 3))
	assert.Equal(t, "Ghost", Trim("Ghost", 6))
	assert.Equal(t, "\x1b[33mGho\x1b[0m", Trim("\x1b[33mGhost\x1b[0m", 3))
	assert.Equal(t, "\x1b[33mGhost\x1b[0m", Trim("\x1b[33mGhost\x1b[0m", 6))
	assert.Equal(t, "\x1b]8;;http://example.com\x1b\\Gho\x1b]8;;\x1b\\", Trim("\x1b]8;;http://example.com\x1b\\Ghost\x1b]8;;\x1b\\", 3))
	// wide East Asian characters count as two columns
	assert.Equal(t, "生", Trim("生命生命", 3))
	assert.Equal(t, "生命", Trim("生命生命", 4))
	assert.Equal(t, "aツ", Trim("aツb", 3))
	assert.Equal(t, "", Trim("ツ", 1))
	assert.Equal(t, "\x1b[33m生命\x1b[0m", Trim("\x1b[33m生命生命\x1b[0m", 4))
	// grapheme clusters are never cut in the middle
	family := "\U0001F468\u200D\U0001F469\u200D\U0001F467"
	assert.Equal(t, "", Trim(family, 2))
	assert.Equal(t, "", Trim(family, 5))
	assert.Equal(t, family, Trim(family, 6))
	assert.Equal(t, "a", Trim("a"+family, 3))
	assert.Equal(t, "a"+family, Trim("a"+family+"b", 7))
	assert.Equal(t, "e\u0301", Trim("e\u0301x", 1))
	assert.Equal(t, "\x1b[33m\x1b[0m", Trim("\x1b[33m"+family+"\x1b[0m", 2))
	assert.Equal(t, "\x1b[33m"+family+"\x1b[0m", Trim("\x1b[33m"+family+"\x1b[0m", 6))
	// text is cut between clusters whatever the mix of scripts around the cut
	assert.Equal(t, "aあ", Trim("aあ生", 3))
	assert.Equal(t, "生a", Trim("生aツ", 3))
	assert.Equal(t, "한글", Trim("한글한글", 5))
	assert.Equal(t, "か\u3099", Trim("か\u3099き", 3))
	assert.Equal(t, "生", Trim("生"+family, 7))
	assert.Equal(t, "a\r\nb", Trim("a\r\nbc", 2))
	// invalid UTF-8 is measured as the replacement character and kept as it is
	assert.Equal(t, "a\xff", Trim("a\xffb", 2))
}

// TestTrim_Segmentation ensures that Trim, which only segments the text into
// grapheme clusters where it has to, returns what it would return if it had
// segmented all of the text.
func TestTrim_Segmentation(t *testing.T) {
	trimSegmented := func(str string, maxLen int) string {
		var out strings.Builder
		outLen, esp, state := 0, EscSeqParser{}, -1
		for len(str) > 0 {
			var cluster string
			cluster, str, _, state = uniseg.FirstGraphemeClusterInString(str, state)
			for idx, sChr := range cluster {
				if esp.ParseRune(sChr) {
					out.WriteRune(sChr)
					continue
				}
				visible := cluster[idx:]
				if outLen += StringWidthWithoutEscSequences(visible); outLen > maxLen {
					return out.String() + trailingEscSequences(str, &esp)
				}
				out.WriteString(visible)
				break
			}
		}
		return out.String()
	}

	pieces := []string{
		"a", "b", " ", "Ghost", "\t", "\r\n", "e\u0301", "é", "я", "©", "\u0301", "\u200d", "\u0600", "─", "\xff",
		"生", "命", "ツ", "、", "あ", "か\u3099", "ー", "ｶﾞ", "한", "가\u11a8", "\u1100\u1161\u11a8", "क्षि",
		"\U0001F468\u200D\U0001F469\u200D\U0001F467", "\U0001F1E9\U0001F1EA", "\U0001F44D\U0001F3FD", "\u2764\ufe0f",
		"\x1b[33m", "\x1b[0m", "\x1b[1;38;5;208m", "\x1b[K", "\x1b[3", "\x1b",
		"\x1b]8;;http://example.com/é\x1b\\", "\x1b]8;;\x1b\\", "\x1b]8;;http://example.com\x07",
	}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 20000; i++ {
		var sb strings.Builder
		for numPieces := rng.Intn(12); numPieces > 0; numPieces-- {
			sb.WriteString(pieces[rng.Intn(len(pieces))])
		}
		str, maxLen := sb.String(), 1+rng.Intn(16)
		if expected, actual := trimSegmented(str, maxLen), Trim(str, maxLen); expected != actual {
			t.Fatalf("Trim(%+q, %d): expected %+q, got %+q", str, maxLen, expected, actual)
		}
	}
}

// TestTrim_StandaloneRunes ensures that every rune Trim regards as standalone
// is a grapheme cluster of its own next to every kind of standalone rune.
func TestTrim_StandaloneRunes(t *testing.T) {
	assert.False(t, isStandaloneRune('ー'))
	assert.False(t, isStandaloneRune('\u0301'))
	assert.False(t, isStandaloneRune('\U0001F467'))
	assert.False(t, isStandaloneRune('\u00ad')) // soft hyphen
	assert.False(t, isStandaloneRune('\u0483')) // combining Cyrillic titlo

	samples := []rune{'a', ' ', '\n', '\r', '\x1b', '\x7f', '、', 'あ', 'ア', '生', '한', '─', '█', '©', 'é', 'ʰ', 'λ', 'я'}
	for r := rune(0); r <= 0xD7A3; r++ {
		if !isStandaloneRune(r) {
			continue
		}
		for _, sample := range samples {
			for _, pair := range []string{string(r) + string(sample), string(sample) + string(r)} {
				if pair == "\r\n" {
					continue // the one exception; see isStandaloneRune
				}
				cluster, rest, _, _ := uniseg.FirstGraphemeClusterInString(pair, -1)
				if cluster+rest != pair || rest == "" {
					t.Fatalf("%+q is a single grapheme cluster", pair)
				}
			}
		}
	}
}

func ExampleWiden() {
	fmt.Printf("Widen(\"Ghost 生命\"): %#v\n", Widen("Ghost 生命"))
	fmt.Printf("Widen(\"\\x1b[33mGhost 生命\\x1b[0m\"): %#v\n", Widen("\x1b[33mGhost 生命\x1b[0m"))

	// Output: Widen("Ghost 生命"): "Ｇｈｏｓｔ\u3000生命"
	// Widen("\x1b[33mGhost 生命\x1b[0m"): "\x1b[33mＧｈｏｓｔ\u3000生命\x1b[0m"
}

func TestWiden(t *testing.T) {
	assert.Equal(t, "Ｇｈｏｓｔ　生命", Widen("Ghost 生命"))
	assert.Equal(t, "\x1b[33mＧｈｏｓｔ　生命\x1b[0m", Widen("\x1b[33mGhost 生命\x1b[0m"))
}

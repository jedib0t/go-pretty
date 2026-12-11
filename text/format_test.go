package text

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func ExampleFormat_Apply() {
	fmt.Printf("FormatDefault: %#v\n", FormatDefault.Apply("jon Snow"))
	fmt.Printf("FormatLower  : %#v\n", FormatLower.Apply("jon Snow"))
	fmt.Printf("FormatTitle  : %#v\n", FormatTitle.Apply("jon Snow"))
	fmt.Printf("FormatUpper  : %#v\n", FormatUpper.Apply("jon Snow"))
	fmt.Println()
	fmt.Printf("FormatDefault (w/EscSeq): %#v\n", FormatDefault.Apply(Bold.Sprint("jon Snow")))
	fmt.Printf("FormatLower   (w/EscSeq): %#v\n", FormatLower.Apply(Bold.Sprint("jon Snow")))
	fmt.Printf("FormatTitle   (w/EscSeq): %#v\n", FormatTitle.Apply(Bold.Sprint("jon Snow")))
	fmt.Printf("FormatUpper   (w/EscSeq): %#v\n", FormatUpper.Apply(Bold.Sprint("jon Snow")))

	// Output: FormatDefault: "jon Snow"
	// FormatLower  : "jon snow"
	// FormatTitle  : "Jon Snow"
	// FormatUpper  : "JON SNOW"
	//
	// FormatDefault (w/EscSeq): "\x1b[1mjon Snow\x1b[0m"
	// FormatLower   (w/EscSeq): "\x1b[1mjon snow\x1b[0m"
	// FormatTitle   (w/EscSeq): "\x1b[1mJon Snow\x1b[0m"
	// FormatUpper   (w/EscSeq): "\x1b[1mJON SNOW\x1b[0m"
}

func TestFormat_Apply(t *testing.T) {
	text := "A big croc0dile; Died - Empty_fanged ツ \u2008."
	assert.Equal(t, text, FormatDefault.Apply(text))
	assert.Equal(t, "a big croc0dile; died - empty_fanged ツ \u2008.", FormatLower.Apply(text))
	assert.Equal(t, "A Big Croc0dile; Died - Empty_fanged ツ \u2008.", FormatTitle.Apply(text))
	assert.Equal(t, "A BIG CROC0DILE; DIED - EMPTY_FANGED ツ \u2008.", FormatUpper.Apply(text))
	// the first and last ASCII letters and digits do not start a new word, and
	// the last ASCII rune (DEL) does
	assert.Equal(t, "X0y X9y Xay Xzy XAy XZy X_y X\x7fY", FormatTitle.Apply("x0y x9y xay xzy xAy xZy x_y x\x7fy"))

	// test with escape sequences
	text = Colors{Bold}.Sprint(text)
	assert.Equal(t, "\x1b[1mA big croc0dile; Died - Empty_fanged ツ \u2008.\x1b[0m", FormatDefault.Apply(text))
	assert.Equal(t, "\x1b[1ma big croc0dile; died - empty_fanged ツ \u2008.\x1b[0m", FormatLower.Apply(text))
	assert.Equal(t, "\x1b[1mA Big Croc0dile; Died - Empty_fanged ツ \u2008.\x1b[0m", FormatTitle.Apply(text))
	assert.Equal(t, "\x1b[1mA BIG CROC0DILE; DIED - EMPTY_FANGED ツ \u2008.\x1b[0m", FormatUpper.Apply(text))
}

func TestFormat_ApplyEscapeSequences(t *testing.T) {
	for _, test := range []struct {
		name, prefix, suffix string
	}{
		{"cursor", CursorUp.Sprintn(2), ""},
		{"erase", EraseLine.Sprint(), ""},
		{"hyperlink ST", "\x1b]8;;https://example.com/CaseSensitive\x1b\\", "\x1b]8;;\x1b\\"},
		{"hyperlink BEL", "\x1b]8;;https://example.com/CaseSensitive\a", "\x1b]8;;\a"},
		{"window title", "\x1b]0;My Terminal\a", ""},
		{"DCS", "\x1bPMy Payload\x1b\\", ""},
		{"charset", "\x1b(B", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := test.prefix + "hello WORLD" + test.suffix
			assert.Equal(t, input, FormatDefault.Apply(input))
			assert.Equal(t, test.prefix+"hello world"+test.suffix, FormatLower.Apply(input))
			assert.Equal(t, test.prefix+"Hello WORLD"+test.suffix, FormatTitle.Apply(input))
			assert.Equal(t, test.prefix+"HELLO WORLD"+test.suffix, FormatUpper.Apply(input))
		})
	}

	// Escape bytes inside a word must not introduce a title-case boundary.
	assert.Equal(t, "Hel\x1b[31mlo World", FormatTitle.Apply("hel\x1b[31mlo world"))
}

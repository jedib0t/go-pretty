package progress

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/stretchr/testify/assert"
)

func assertIndicatorPositions(t *testing.T, f IndeterminateIndicatorGenerator, expectedPositions []int) {
	for idx, expectedPosition := range expectedPositions {
		actual := f(10)
		assert.Equal(t, expectedPosition, actual.Position, fmt.Sprintf("expectedPositions[%d]", idx))
	}
}

func TestIndeterminateIndicatorColoredDominoes(t *testing.T) {
	maxLen := 10
	colorize := func(s string) string {
		s = strings.ReplaceAll(s, "/", text.FgHiGreen.Sprint("/"))
		s = strings.ReplaceAll(s, "\\", text.FgHiBlack.Sprint("\\"))
		return s
	}

	expectedTexts := []string{
		colorize(`\\\\\\\\\\`),
		colorize(`/\\\\\\\\\`),
		colorize(`//\\\\\\\\`),
		colorize(`///\\\\\\\`),
		colorize(`////\\\\\\`),
		colorize(`/////\\\\\`),
		colorize(`//////\\\\`),
		colorize(`///////\\\`),
		colorize(`////////\\`),
		colorize(`/////////\`),
		colorize(`//////////`),
		colorize(`/////////\`),
		colorize(`////////\\`),
		colorize(`///////\\\`),
		colorize(`//////\\\\`),
		colorize(`/////\\\\\`),
		colorize(`////\\\\\\`),
		colorize(`///\\\\\\\`),
		colorize(`//\\\\\\\\`),
		colorize(`/\\\\\\\\\`),
		colorize(`\\\\\\\\\\`),
		colorize(`/\\\\\\\\\`),
		colorize(`//\\\\\\\\`),
		colorize(`///\\\\\\\`),
		colorize(`////\\\\\\`),
		colorize(`/////\\\\\`),
		colorize(`//////\\\\`),
		colorize(`///////\\\`),
		colorize(`////////\\`),
		colorize(`/////////\`),
	}

	out := strings.Builder{}
	f := IndeterminateIndicatorColoredDominoes(time.Microsecond*10, text.FgHiGreen, text.FgHiBlack)
	for idx, expectedText := range expectedTexts {
		actual := f(maxLen)
		assert.Equal(t, 0, actual.Position, fmt.Sprintf("expectedTexts[%d]", idx))
		assert.Equal(t, expectedText, actual.Text, fmt.Sprintf("expectedTexts[%d]", idx))
		out.WriteString(fmt.Sprintf("`%v`,\n", actual.Text))
		time.Sleep(time.Microsecond * 10)
	}
	if t.Failed() {
		fmt.Println(out.String())
	}
}

func TestIndeterminateIndicatorDominoes(t *testing.T) {
	maxLen := 10
	expectedTexts := []string{
		`\\\\\\\\\\`,
		`/\\\\\\\\\`,
		`//\\\\\\\\`,
		`///\\\\\\\`,
		`////\\\\\\`,
		`/////\\\\\`,
		`//////\\\\`,
		`///////\\\`,
		`////////\\`,
		`/////////\`,
		`//////////`,
		`/////////\`,
		`////////\\`,
		`///////\\\`,
		`//////\\\\`,
		`/////\\\\\`,
		`////\\\\\\`,
		`///\\\\\\\`,
		`//\\\\\\\\`,
		`/\\\\\\\\\`,
		`\\\\\\\\\\`,
		`/\\\\\\\\\`,
		`//\\\\\\\\`,
		`///\\\\\\\`,
		`////\\\\\\`,
		`/////\\\\\`,
		`//////\\\\`,
		`///////\\\`,
		`////////\\`,
		`/////////\`,
	}

	out := strings.Builder{}
	f := IndeterminateIndicatorDominoes(time.Microsecond * 10)
	for idx, expectedText := range expectedTexts {
		actual := f(maxLen)
		assert.Equal(t, 0, actual.Position, fmt.Sprintf("expectedTexts[%d]", idx))
		assert.Equal(t, expectedText, actual.Text, fmt.Sprintf("expectedTexts[%d]", idx))
		out.WriteString(fmt.Sprintf("`%v`,\n", actual.Text))
		time.Sleep(time.Microsecond * 10)
	}
	if t.Failed() {
		fmt.Println(out.String())
	}
}

func TestIndeterminateIndicatorMovingBackAndForth(t *testing.T) {
	maxLen := 10
	indicator := "<=>"
	expectedPositions := []int{
		0, 1, 2, 3, 4, 5, 6, 7, 6, 5, 4, 3, 2, 1,
		0, 1, 2, 3, 4, 5, 6, 7, 6, 5, 4, 3, 2, 1,
	}

	f := IndeterminateIndicatorMovingBackAndForth(indicator, time.Microsecond*10)
	for idx, expectedPosition := range expectedPositions {
		actual := f(maxLen)
		assert.Equal(t, expectedPosition, actual.Position, fmt.Sprintf("expectedPositions[%d]", idx))
		time.Sleep(time.Microsecond * 10)
	}
}

func Test_indeterminateIndicatorMovingBackAndForth(t *testing.T) {
	tests := []struct {
		name              string
		indicator         string
		expectedPositions []int
	}{
		{
			name:      "1 char",
			indicator: "?",
			expectedPositions: []int{
				0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 8, 7, 6, 5, 4, 3, 2, 1,
				0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 8, 7, 6, 5, 4, 3, 2, 1,
			},
		},
		{
			name:      "2 chars",
			indicator: "<>",
			expectedPositions: []int{
				0, 1, 2, 3, 4, 5, 6, 7, 8, 7, 6, 5, 4, 3, 2, 1,
				0, 1, 2, 3, 4, 5, 6, 7, 8, 7, 6, 5, 4, 3, 2, 1,
			},
		},
		{
			name:      "3 chars",
			indicator: "<=>",
			expectedPositions: []int{
				0, 1, 2, 3, 4, 5, 6, 7, 6, 5, 4, 3, 2, 1,
				0, 1, 2, 3, 4, 5, 6, 7, 6, 5, 4, 3, 2, 1,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertIndicatorPositions(t, indeterminateIndicatorMovingBackAndForth(tc.indicator), tc.expectedPositions)
		})
	}
}

func TestIndeterminateIndicatorMovingLeftToRight(t *testing.T) {
	maxLen := 10
	indicator := "?"
	expectedPositions := []int{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
	}

	f := IndeterminateIndicatorMovingLeftToRight(indicator, time.Microsecond*10)
	for idx, expectedPosition := range expectedPositions {
		actual := f(maxLen)
		assert.Equal(t, expectedPosition, actual.Position, fmt.Sprintf("expectedPositions[%d]", idx))
		time.Sleep(time.Microsecond * 10)
	}
}

func Test_indeterminateIndicatorMovingLeftToRight(t *testing.T) {
	tests := []struct {
		name              string
		indicator         string
		expectedPositions []int
	}{
		{
			name:      "1 char",
			indicator: "?",
			expectedPositions: []int{
				0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
				0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
			},
		},
		{
			name:      "2 chars",
			indicator: "<>",
			expectedPositions: []int{
				0, 1, 2, 3, 4, 5, 6, 7, 8,
				0, 1, 2, 3, 4, 5, 6, 7, 8,
			},
		},
		{
			name:      "3 chars",
			indicator: "<=>",
			expectedPositions: []int{
				0, 1, 2, 3, 4, 5, 6, 7,
				0, 1, 2, 3, 4, 5, 6, 7,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertIndicatorPositions(t, indeterminateIndicatorMovingLeftToRight(tc.indicator), tc.expectedPositions)
		})
	}
}

func TestIndeterminateIndicatorMovingRightToLeft(t *testing.T) {
	maxLen := 10
	indicator := "?"
	expectedPositions := []int{
		9, 8, 7, 6, 5, 4, 3, 2, 1, 0,
		9, 8, 7, 6, 5, 4, 3, 2, 1, 0,
	}

	f := IndeterminateIndicatorMovingRightToLeft(indicator, time.Microsecond*10)
	for idx, expectedPosition := range expectedPositions {
		actual := f(maxLen)
		assert.Equal(t, expectedPosition, actual.Position, fmt.Sprintf("expectedPositions[%d]", idx))
		time.Sleep(time.Microsecond * 10)
	}
}

func Test_indeterminateIndicatorMovingRightToLeft(t *testing.T) {
	tests := []struct {
		name              string
		indicator         string
		expectedPositions []int
	}{
		{
			name:      "1 char",
			indicator: "?",
			expectedPositions: []int{
				9, 8, 7, 6, 5, 4, 3, 2, 1, 0,
				9, 8, 7, 6, 5, 4, 3, 2, 1, 0,
			},
		},
		{
			name:      "2 chars",
			indicator: "<>",
			expectedPositions: []int{
				8, 7, 6, 5, 4, 3, 2, 1, 0,
				8, 7, 6, 5, 4, 3, 2, 1, 0,
			},
		},
		{
			name:      "3 chars",
			indicator: "<=>",
			expectedPositions: []int{
				7, 6, 5, 4, 3, 2, 1, 0,
				7, 6, 5, 4, 3, 2, 1, 0,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertIndicatorPositions(t, indeterminateIndicatorMovingRightToLeft(tc.indicator), tc.expectedPositions)
		})
	}
}

func TestIndeterminateIndicatorPacMan(t *testing.T) {
	maxLen := 10
	expectedTexts := []string{
		"ᗧ         ",
		" ᗧ        ",
		"  ᗧ       ",
		"   ᗧ      ",
		"    ᗧ     ",
		"     ᗧ    ",
		"      ᗧ   ",
		"       ᗧ  ",
		"        ᗧ ",
		"         ᗧ",
		"        ᗤ ",
		"       ᗤ  ",
		"      ᗤ   ",
		"     ᗤ    ",
		"    ᗤ     ",
		"   ᗤ      ",
		"  ᗤ       ",
		" ᗤ        ",
		"ᗤ         ",
		" ᗧ        ",
		"  ᗧ       ",
		"   ᗧ      ",
		"    ᗧ     ",
		"     ᗧ    ",
		"      ᗧ   ",
		"       ᗧ  ",
		"        ᗧ ",
		"         ᗧ",
	}

	out := strings.Builder{}
	f := IndeterminateIndicatorPacMan(time.Microsecond * 10)
	for idx, expectedText := range expectedTexts {
		actual := f(maxLen)
		assert.Equal(t, expectedText, actual.Text, fmt.Sprintf("expectedTexts[%d]", idx))
		out.WriteString(fmt.Sprintf("%#v,\n", actual.Text))
		time.Sleep(time.Microsecond * 10)
	}
	if t.Failed() {
		fmt.Println(out.String())
	}
}

func TestIndeterminateIndicatorPacManChomp(t *testing.T) {
	maxLen := 10
	colorize := func(s string) string {
		s = strings.ReplaceAll(s, "·", text.FgWhite.Sprint("·"))
		s = strings.ReplaceAll(s, "●", text.FgHiYellow.Sprint("●"))
		s = strings.ReplaceAll(s, "ɔ", text.FgHiYellow.Sprint("ɔ"))
		s = strings.ReplaceAll(s, "c", text.FgHiYellow.Sprint("c"))
		return s
	}

	expectedTexts := []string{
		colorize(" c········"),
		colorize("  c·······"),
		colorize("   ●······"),
		colorize("    ●·····"),
		colorize("     ●····"),
		colorize("      c···"),
		colorize("       c··"),
		colorize("        c·"),
		colorize("·········●"),
		colorize("········● "),
		colorize("·······●  "),
		colorize("······ɔ   "),
		colorize("·····ɔ    "),
		colorize("····ɔ     "),
		colorize("···●      "),
		colorize("··●       "),
		colorize("·●        "),
		colorize("c·········"),
		colorize(" c········"),
		colorize("  c·······"),
		colorize("   ●······"),
		colorize("    ●·····"),
		colorize("     ●····"),
		colorize("      c···"),
		colorize("       c··"),
		colorize("        c·"),
		colorize("·········●"),
		colorize("········● "),
	}

	out := strings.Builder{}
	f := IndeterminateIndicatorPacManChomp(time.Microsecond * 10)
	for idx, expectedText := range expectedTexts {
		actual := f(maxLen)
		assert.Equal(t, expectedText, actual.Text, fmt.Sprintf("expectedTexts[%d]", idx))
		out.WriteString(fmt.Sprintf("%#v,\n", actual.Text))
		time.Sleep(time.Microsecond * 10)
	}
	if t.Failed() {
		fmt.Println(out.String())
	}
}

func TestIndeterminateIndicatorPacManChomp_TinyMaxLen(t *testing.T) {
	generator := IndeterminateIndicatorPacManChomp(time.Duration(0))

	// bar lengths too small to animate in should not cause a panic
	for _, maxLen := range []int{-1, 0, 1, 2} {
		for idx := 0; idx < 5; idx++ {
			assert.NotPanics(t, func() {
				generator(maxLen)
			}, "maxLen=%d", maxLen)
		}
	}

	// a 1-char bar still has something in it
	for idx := 0; idx < 5; idx++ {
		assert.NotEmpty(t, generator(1).Text)
	}
}

func TestIndeterminateIndicators_TinyAndShrinkingMaxLen(t *testing.T) {
	generators := []struct {
		name string
		make func() IndeterminateIndicatorGenerator
	}{
		{"Dominoes", func() IndeterminateIndicatorGenerator { return IndeterminateIndicatorDominoes(0) }},
		{"ColoredDominoes", func() IndeterminateIndicatorGenerator {
			return IndeterminateIndicatorColoredDominoes(0, text.FgHiGreen, text.FgHiBlack)
		}},
		{"PacMan", func() IndeterminateIndicatorGenerator { return IndeterminateIndicatorPacMan(0) }},
		{"MovingBackAndForth", func() IndeterminateIndicatorGenerator {
			return IndeterminateIndicatorMovingBackAndForth("<=>", 0)
		}},
		{"MovingLeftToRight", func() IndeterminateIndicatorGenerator {
			return IndeterminateIndicatorMovingLeftToRight("<=>", 0)
		}},
		{"MovingRightToLeft", func() IndeterminateIndicatorGenerator {
			return IndeterminateIndicatorMovingRightToLeft("<=>", 0)
		}},
	}

	for _, tc := range generators {
		t.Run(tc.name, func(t *testing.T) {
			for _, maxLen := range []int{-1, 0, 1, 2, 3} {
				gen := tc.make()
				for i := 0; i < 6; i++ {
					var ind IndeterminateIndicator
					assert.NotPanics(t, func() {
						ind = gen(maxLen)
					}, "maxLen=%d iter=%d", maxLen, i)
					assert.GreaterOrEqual(t, ind.Position, 0, "maxLen=%d iter=%d", maxLen, i)
					if maxLen <= 0 {
						assert.Equal(t, 0, ind.Position, "maxLen=%d iter=%d", maxLen, i)
						assert.Empty(t, ind.Text, "maxLen=%d iter=%d", maxLen, i)
					} else {
						assert.LessOrEqual(t, ind.Position+text.StringWidthWithoutEscSequences(ind.Text), maxLen,
							"maxLen=%d iter=%d", maxLen, i)
					}
				}
			}

			// Shrinking maxLen mid-animation must also stay in bounds without panicking.
			gen := tc.make()
			for i := 0; i < 5; i++ {
				gen(10)
			}
			for i := 0; i < 4; i++ {
				var ind IndeterminateIndicator
				assert.NotPanics(t, func() {
					ind = gen(3)
				}, "shrunk iter=%d", i)
				assert.GreaterOrEqual(t, ind.Position, 0)
				assert.LessOrEqual(t, ind.Position+text.StringWidthWithoutEscSequences(ind.Text), 3)
			}
		})
	}
}

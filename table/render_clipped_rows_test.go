package table

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/stretchr/testify/assert"
)

func newClippedRowsTable(rows []Row) Writer {
	tw := NewWriter()
	tw.AppendHeader(Row{"ID", "Notes"})
	tw.AppendRows(rows)
	tw.SetColumnConfigs([]ColumnConfig{{Number: 2, WidthMax: 5, WidthMaxEnforcer: text.WrapSoft}})
	tw.Style().Size.WidthMax = 8
	return tw
}

func TestTable_Render_ClippedWideCharacters(t *testing.T) {
	render := func(widthMax int, colors text.Colors) string {
		tw := NewWriter()
		tw.SetStyle(StyleLight)
		tw.Style().Size.WidthMax = widthMax
		tw.SetColumnConfigs([]ColumnConfig{{Number: 2, Colors: colors}})
		tw.AppendHeader(Row{"ID", "City"})
		tw.AppendRow(Row{1, "東京都"})
		tw.AppendRow(Row{2, "London"})
		return tw.Render()
	}

	t.Run("marker stays aligned", func(t *testing.T) {
		compareOutput(t, render(12, nil), `
┌────┬──── ≈
│ ID │ CIT ≈
├────┼──── ≈
│  1 │ 東  ≈
│  2 │ Lon ≈
└────┴──── ≈`)
	})

	t.Run("every width", func(t *testing.T) {
		for widthMax := 3; widthMax <= 15; widthMax++ {
			for _, colors := range []text.Colors{nil, {text.FgRed}} {
				for _, line := range strings.Split(render(widthMax, colors), "\n") {
					assert.Equal(t, widthMax, text.StringWidthWithoutEscSequences(line), "WidthMax=%d: %q", widthMax, line)
				}
			}
		}
	})
}

func TestTable_Render_SkipEmptyRowsWhenClipped(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{{"1", "alpha beta gamma"}, {"2", "delta"}})
		const original = `+----+ ~
| ID | ~
+----+ ~
| 1  | ~
|    | ~
|    | ~
| 2  | ~
+----+ ~`
		compareOutput(t, tw.Render(), original)

		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		compareOutput(t, tw.Render(), `+----+ ~
| ID | ~
+----+ ~
| 1  | ~
| 2  | ~
+----+ ~`)

		tw.Style().Options.SkipEmptyRowsWhenClipped = false
		compareOutput(t, tw.Render(), original)
	})

	t.Run("colors", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{{
			"\x1b[31m|\x1b[0m\n\x1b[32m~\x1b[0m",
			"\x1b[34malpha beta gamma\x1b[0m",
		}})
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		out := tw.Render()
		assert.Contains(t, out, "\x1b[31m")
		compareOutput(t, text.StripEscape(out), `+----+ ~
| ID | ~
+----+ ~
| |  | ~
| ~  | ~
+----+ ~`)
	})

	t.Run("five columns", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendHeader(Row{"G", "A", "B", "C", "D"})
		tw.AppendRows([]Row{
			{"g", "1", "ab\ncd", "aaa bbb ccc", "ddd eee fff"},
			{"g", "2", "x", "ggg hhh", "iii jjj"},
		})
		tw.AppendFooter(Row{"", "", "F", "", ""})
		tw.SetColumnConfigs([]ColumnConfig{
			{Number: 1, AutoMerge: true},
			{Number: 4, WidthMax: 3, WidthMaxEnforcer: text.WrapSoft},
			{Number: 5, WidthMax: 3, WidthMaxEnforcer: text.WrapSoft},
		})
		tw.Style().Size.WidthMax = 16
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		compareOutput(t, tw.Render(), `+---+---+----+ ~
| G | A | B  | ~
+---+---+----+ ~
| g | 1 | ab | ~
|   |   | cd | ~
|   | 2 | x  | ~
+---+---+----+ ~
|   |   | F  | ~
+---+---+----+ ~`)
	})

	t.Run("merged block", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{
			{"g1", "alpha beta gamma delta"},
			{"g1", "alpha beta gamma delta"},
			{"g1", "alpha beta gamma delta"},
		})
		tw.SetColumnConfigs([]ColumnConfig{
			{Number: 1, AutoMerge: true},
			{Number: 2, AutoMerge: true, WidthMax: 5, WidthMaxEnforcer: text.WrapSoft},
		})
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		compareOutput(t, tw.Render(), `+----+ ~
| ID | ~
+----+ ~
| g1 | ~
|    | ~
|    | ~
+----+ ~`)
	})

	t.Run("pager", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{{"1", "alpha beta gamma"}, {"2", "delta theta"}})
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		pg := tw.Pager(PageSize(2))
		compareOutput(t, pg.Render(), `+----+ ~
| ID | ~
+----+ ~
| 1  | ~
| 2  | ~
+----+ ~`)
		assert.Equal(t, pg.Render(), pg.Next())
		assert.Equal(t, 1, pg.Location())

		tw.AppendRow(Row{"3", "extra words"})
		pg = tw.Pager(PageSize(2))
		assert.Equal(t, `
+----+ ~
| ID | ~
+----+ ~
| 3  | ~
+----+ ~`, pg.GoTo(2))
		assert.Equal(t, pg.Render(), pg.Next())
		assert.Equal(t, 2, pg.Location())
	})

	t.Run("pager with merge", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{
			{"g1", "alpha beta"}, {"g1", "gamma delta"}, {"g1", "theta omega"},
		})
		tw.SetColumnConfigs([]ColumnConfig{
			{Number: 1, AutoMerge: true},
			{Number: 2, WidthMax: 5, WidthMaxEnforcer: text.WrapSoft},
		})
		tw.AppendFooter(Row{"F", "total"})
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		pg := tw.Pager(PageSize(2))
		assert.Equal(t, `
+----+ ~
| ID | ~
+----+ ~
| g1 | ~
+----+ ~
| F  | ~
+----+ ~`, pg.GoTo(2))
		assert.Equal(t, pg.Render(), pg.Next())
		assert.Equal(t, 2, pg.Location())
	})

	t.Run("pager with multi-line merge clipped", func(t *testing.T) {
		// every retained line starts a new page, where a merged value is visible
		// again; only the lines left with nothing but clipped content are dropped
		tw := newClippedRowsTable([]Row{
			{"x\ny", "alpha beta gamma"}, {"x\ny", "alpha beta gamma"}, {"x\ny", "alpha beta gamma"},
		})
		tw.SetColumnConfigs([]ColumnConfig{
			{Number: 1, AutoMerge: true},
			{Number: 2, WidthMax: 5, WidthMaxEnforcer: text.WrapSoft},
		})
		tw.SetPageSize(1)
		pageBlank := `+----+ ~
| ID | ~
+----+ ~
|    | ~
+----+ ~`
		pageX := strings.Replace(pageBlank, "|    |", "| x  |", 1)
		pageY := strings.Replace(pageBlank, "|    |", "| y  |", 1)
		compareOutput(t, tw.Render(), strings.Join([]string{
			pageX, pageY, pageBlank, pageX, pageY, pageBlank, pageX, pageY, pageBlank,
		}, "\n\n"))

		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		compareOutput(t, tw.Render(), strings.Join([]string{
			pageX, pageY, pageX, pageY, pageX, pageY,
		}, "\n\n"))
	})

	t.Run("preserve empty continuation", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{{"1\n\n2", "alpha\n\nbeta"}})
		tw.SetColumnConfigs([]ColumnConfig{{
			Number: 2, WidthMax: 5,
			WidthMaxEnforcer: func(value string, _ int) string { return value },
		}})
		original := tw.Render()
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		compareOutput(t, tw.Render(), `+----+ ~
| ID | ~
+----+ ~
| 1  | ~
|    | ~
| 2  | ~
+----+ ~`)
		assert.Equal(t, original, tw.Render())
	})

	t.Run("preserve rows", func(t *testing.T) {
		tests := []struct {
			name     string
			rows     []Row
			merge    bool
			expected string
		}{
			{
				name:  "vertical merge",
				rows:  []Row{{"g1", "alpha beta"}, {"g1", "gamma"}, {"g1", "delta"}},
				merge: true,
				expected: `+----+ ~
| ID | ~
+----+ ~
| g1 | ~
|    | ~
|    | ~
+----+ ~`,
			},
			{
				name: "literal structural characters",
				rows: []Row{{"|", "alpha beta"}, {"~", "gamma delta"}},
				expected: `+----+ ~
| ID | ~
+----+ ~
| |  | ~
| ~  | ~
+----+ ~`,
			},
			{
				name: "structural characters in a continuation",
				rows: []Row{{"|\n~", "alpha beta gamma"}},
				expected: `+----+ ~
| ID | ~
+----+ ~
| |  | ~
| ~  | ~
+----+ ~`,
			},
			{
				name: "empty logical row",
				rows: []Row{{"1", "alpha"}, {"", ""}, {"2", "beta"}},
				expected: `+----+ ~
| ID | ~
+----+ ~
| 1  | ~
|    | ~
| 2  | ~
+----+ ~`,
			},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				tw := newClippedRowsTable(test.rows)
				if test.merge {
					tw.SetColumnConfigs([]ColumnConfig{
						{Number: 1, AutoMerge: true},
						{Number: 2, WidthMax: 5, WidthMaxEnforcer: text.WrapSoft},
					})
				}
				tw.Style().Options.SkipEmptyRowsWhenClipped = true
				compareOutput(t, tw.Render(), test.expected)
			})
		}
	})

	t.Run("unchanged output", func(t *testing.T) {
		// the option must not change the output of these tables
		assertUnchanged := func(t *testing.T, tw Writer) {
			original := tw.Render()
			tw.Style().Options.SkipEmptyRowsWhenClipped = true
			assert.Equal(t, original, tw.Render())
		}

		t.Run("header and footer", func(t *testing.T) {
			tw := newClippedRowsTable([]Row{{"1", "alpha"}})
			tw.ResetHeaders()
			tw.AppendHeader(Row{"ID", "header words"})
			tw.AppendFooter(Row{"F", "footer words"})
			assertUnchanged(t, tw)
		})

		t.Run("pager with multi-line merge", func(t *testing.T) {
			// nothing is clipped here; the merged multi-line value has to be split
			// into lines on every page
			tw := NewWriter()
			tw.AppendHeader(Row{"ID", "Notes"})
			tw.AppendRows([]Row{{"x\ny", "a"}, {"x\ny", "b"}, {"x\ny", "c"}})
			tw.SetColumnConfigs([]ColumnConfig{{Number: 1, AutoMerge: true}})
			tw.Style().Size.WidthMax = 80
			tw.SetPageSize(2)
			assertUnchanged(t, tw)
		})

		for _, width := range []int{0, 100} {
			for _, pageSize := range []int{0, 2} {
				for _, separateRows := range []bool{false, true} {
					name := fmt.Sprintf("width=%d pageSize=%d separateRows=%t", width, pageSize, separateRows)
					t.Run(name, func(t *testing.T) {
						tw := newClippedRowsTable([]Row{{"1", "alpha beta"}, {"2", "gamma"}, {"3", "delta"}})
						tw.AppendFooter(Row{"F", "footer"})
						tw.Style().Size.WidthMax = width
						tw.Style().Options.SeparateRows = separateRows
						tw.SetPageSize(pageSize)
						assertUnchanged(t, tw)
					})
				}
			}
		}
	})

	t.Run("wide characters", func(t *testing.T) {
		tw := newClippedRowsTable([]Row{{"1", "界界界"}})
		tw.ResetHeaders()
		tw.AppendHeader(Row{"ID", "N"})
		tw.SetColumnConfigs([]ColumnConfig{{Number: 2, WidthMax: 2, WidthMaxEnforcer: text.WrapHard}})
		tw.Style().Size.WidthMax = 10
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		compareOutput(t, tw.Render(), `+----+-- ~
| ID | N ~
+----+-- ~
| 1  |   ~
+----+-- ~`)
	})
}

func TestTable_Render_UnfinishedRowWidth(t *testing.T) {
	for _, tc := range []struct {
		name, marker, prefix string
	}{
		{"wide", "界", "| abcd"},
		{"combining", "e\u0301", "| abcde"},
		{"colored", "\x1b[31m~\x1b[0m", "| abcde"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tw := NewWriter()
			tw.Style().Size.WidthMax = 8
			tw.Style().Box.UnfinishedRow = tc.marker
			tw.AppendRow(Row{"abcdefgh"})

			out := tw.Render()
			assert.Contains(t, out, tc.prefix+tc.marker)
			for _, line := range strings.Split(out, "\n") {
				assert.Equal(t, 8, text.StringWidthWithoutEscSequences(line))
			}
		})
	}
}

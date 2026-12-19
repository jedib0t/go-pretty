package table

import (
	"encoding/csv"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTable_RenderCSV(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(testHeader)
	tw.AppendRows(testRows)
	tw.AppendRow(testRowMultiLine)
	tw.AppendRow(testRowTabs)
	tw.AppendFooter(testFooter)
	tw.SetCaption(testCaption)
	tw.SetTitle(testTitle1)

	compareOutput(t, tw.RenderCSV(), `
Game of Thrones
#,First Name,Last Name,Salary,
1,Arya,Stark,3000,
20,Jon,Snow,2000,"You know nothing, Jon Snow!"
300,Tyrion,Lannister,5000,
0,Winter,Is,0,"Coming.
The North Remembers!
This is known."
0,Valar,Morghulis,0,Faceless    Men
,,Total,10000,
A Song of Ice and Fire`)
}

func TestTable_RenderCSV_AutoIndex(t *testing.T) {
	tw := NewWriter()
	for rowIdx := 0; rowIdx < 10; rowIdx++ {
		row := make(Row, 10)
		for colIdx := 0; colIdx < 10; colIdx++ {
			row[colIdx] = fmt.Sprintf("%s%d", AutoIndexColumnID(colIdx), rowIdx+1)
		}
		tw.AppendRow(row)
	}
	for rowIdx := 0; rowIdx < 1; rowIdx++ {
		row := make(Row, 10)
		for colIdx := 0; colIdx < 10; colIdx++ {
			row[colIdx] = AutoIndexColumnID(colIdx) + "F"
		}
		tw.AppendFooter(row)
	}
	tw.SetAutoIndex(true)
	tw.SetStyle(StyleLight)

	compareOutput(t, tw.RenderCSV(), `
,A,B,C,D,E,F,G,H,I,J
1,A1,B1,C1,D1,E1,F1,G1,H1,I1,J1
2,A2,B2,C2,D2,E2,F2,G2,H2,I2,J2
3,A3,B3,C3,D3,E3,F3,G3,H3,I3,J3
4,A4,B4,C4,D4,E4,F4,G4,H4,I4,J4
5,A5,B5,C5,D5,E5,F5,G5,H5,I5,J5
6,A6,B6,C6,D6,E6,F6,G6,H6,I6,J6
7,A7,B7,C7,D7,E7,F7,G7,H7,I7,J7
8,A8,B8,C8,D8,E8,F8,G8,H8,I8,J8
9,A9,B9,C9,D9,E9,F9,G9,H9,I9,J9
10,A10,B10,C10,D10,E10,F10,G10,H10,I10,J10
,AF,BF,CF,DF,EF,FF,GF,HF,IF,JF`)
}

func TestTable_RenderCSV_DoubleQuotes(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(Row{"Name", "Quote"})
	tw.AppendRow(Row{"Jaime", `she said "hi" to me`})

	// double-quotes inside a quoted field are escaped per RFC 4180
	compareOutput(t, tw.RenderCSV(), `
Name,Quote
Jaime,"she said ""hi"" to me"`)
}

func TestTable_RenderCSV_Empty(t *testing.T) {
	tw := NewWriter()
	assert.Empty(t, tw.RenderCSV())
}

// testEmptyFieldsCases are tables with empty fields and rows that should
// survive a round-trip through a CSV/TSV reader.
var testEmptyFieldsCases = []struct {
	name         string
	header       Row
	rows         []Row
	footer       Row
	hiddenColumn int
	autoIndex    bool
	want         [][]string
}{
	{
		name: "single empty field",
		rows: []Row{{""}},
		want: [][]string{{""}},
	},
	{
		name: "leading, consecutive, middle and trailing empty rows",
		rows: []Row{{""}, {""}, {"first"}, {""}, {"last"}, {""}},
		want: [][]string{{""}, {""}, {"first"}, {""}, {"last"}, {""}},
	},
	{
		name:   "empty header and footer",
		header: Row{""},
		rows:   []Row{{"value"}},
		footer: Row{""},
		want:   [][]string{{""}, {"value"}, {""}},
	},
	{
		name:         "one visible column",
		rows:         []Row{{"", "hidden"}, {"value", "hidden"}, {"", "hidden"}},
		hiddenColumn: 2,
		want:         [][]string{{""}, {"value"}, {""}},
	},
	{
		name: "multiple columns",
		rows: []Row{{"", ""}, {"value", ""}},
		want: [][]string{{"", ""}, {"value", ""}},
	},
	{
		name:      "auto index",
		rows:      []Row{{""}, {"value"}},
		autoIndex: true,
		want:      [][]string{{"", "A"}, {"1", ""}, {"2", "value"}},
	},
	{
		name: "rows without fields",
		rows: []Row{{}, {"first"}, {}, {"last"}, {}},
		want: [][]string{{""}, {"first"}, {""}, {"last"}, {""}},
	},
	{
		name: "rows without fields in multiple columns",
		rows: []Row{{}, {"a", "b", "c"}, {"a"}, {}},
		want: [][]string{{"", "", ""}, {"a", "b", "c"}, {"a", "", ""}, {"", "", ""}},
	},
	{
		name:   "header and footer without fields",
		header: Row{},
		rows:   []Row{{"a", "b"}},
		footer: Row{},
		want:   [][]string{{"", ""}, {"a", "b"}, {"", ""}},
	},
	{
		name:         "row left without fields by a hidden column",
		rows:         []Row{{"hidden", "value"}, {"hidden"}},
		hiddenColumn: 1,
		want:         [][]string{{"value"}, {""}},
	},
	{
		name:      "rows without fields with auto index",
		header:    Row{},
		rows:      []Row{{"a", "b"}, {}, {"c"}},
		footer:    Row{},
		autoIndex: true,
		want:      [][]string{{"", "", ""}, {"1", "a", "b"}, {"2", "", ""}, {"3", "c", ""}, {"", "", ""}},
	},
}

// testEmptyFields renders all the testEmptyFieldsCases with the given render
// function, and verifies that the output parses back as the expected records.
func testEmptyFields(t *testing.T, render func(tw Writer) string, parse func(out string) ([][]string, error)) {
	for _, tc := range testEmptyFieldsCases {
		t.Run(tc.name, func(t *testing.T) {
			tw := NewWriter()
			if tc.header != nil {
				tw.AppendHeader(tc.header)
			}
			tw.AppendRows(tc.rows)
			if tc.footer != nil {
				tw.AppendFooter(tc.footer)
			}
			if tc.hiddenColumn != 0 {
				tw.SetColumnConfigs([]ColumnConfig{{Number: tc.hiddenColumn, Hidden: true}})
			}
			tw.SetAutoIndex(tc.autoIndex)

			records, err := parse(render(tw))
			assert.NoError(t, err)
			assert.Equal(t, tc.want, records)
		})
	}
}

func TestTable_RenderCSV_EmptyFields(t *testing.T) {
	testEmptyFields(t,
		func(tw Writer) string { return tw.RenderCSV() },
		func(out string) ([][]string, error) {
			return csv.NewReader(strings.NewReader(out)).ReadAll()
		},
	)

	tw := NewWriter()
	tw.AppendRows([]Row{{""}, {"value"}, {}})
	assert.Equal(t, "\"\"\nvalue\n\"\"", tw.RenderCSV())

	tw.SetAutoIndex(true)
	assert.Equal(t, ",A\n1,\n2,value\n3,", tw.RenderCSV())
}

func TestTable_RenderCSV_FieldProtection(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(Row{"Name", "Formula"})
	tw.AppendRow(Row{"Petyr", "=cmd|'/c calc'!A1"})
	tw.AppendRow(Row{"Varys", "@SUM(A1)"})
	tw.AppendRow(Row{"Bran", "+1234"})
	tw.AppendRow(Row{"Sansa", "-1234"})
	tw.AppendRow(Row{"Tormund", "1234"})

	// disabled by default
	compareOutput(t, tw.RenderCSV(), `
Name,Formula
Petyr,=cmd|'/c calc'!A1
Varys,@SUM(A1)
Bran,+1234
Sansa,-1234
Tormund,1234`)

	// formula triggers get neutralized with a single-quote prefix
	tw.Style().CSV.FieldProtection = true
	compareOutput(t, tw.RenderCSV(), `
Name,Formula
Petyr,'=cmd|'/c calc'!A1
Varys,'@SUM(A1)
Bran,'+1234
Sansa,'-1234
Tormund,1234`)
}

func TestTable_RenderCSV_HiddenColumns(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(testHeader)
	tw.AppendRows(testRows)
	tw.AppendFooter(testFooter)

	// ensure sorting is done before hiding the columns
	tw.SortBy([]SortBy{
		{Name: "Salary", Mode: DscNumeric},
	})

	t.Run("every column hidden", func(t *testing.T) {
		tw.SetColumnConfigs(generateColumnConfigsWithHiddenColumns([]int{0, 1, 2, 3, 4}))

		compareOutput(t, tw.RenderCSV(), "")
	})

	t.Run("first column hidden", func(t *testing.T) {
		tw.SetColumnConfigs(generateColumnConfigsWithHiddenColumns([]int{0}))

		compareOutput(t, tw.RenderCSV(), `
First Name,Last Name,Salary,
>>Tyrion,Lannister<<,5013,
>>Arya,Stark<<,3013,
>>Jon,Snow<<,2013,"~You know nothing, Jon Snow!~"
,Total,10000,`)
	})

	t.Run("column hidden in the middle", func(t *testing.T) {
		tw.SetColumnConfigs(generateColumnConfigsWithHiddenColumns([]int{1}))

		compareOutput(t, tw.RenderCSV(), `
#,Last Name,Salary,
307,Lannister<<,5013,
8,Stark<<,3013,
27,Snow<<,2013,"~You know nothing, Jon Snow!~"
,Total,10000,`)
	})

	t.Run("last column hidden", func(t *testing.T) {
		tw.SetColumnConfigs(generateColumnConfigsWithHiddenColumns([]int{4}))

		compareOutput(t, tw.RenderCSV(), `
#,First Name,Last Name,Salary
307,>>Tyrion,Lannister<<,5013
8,>>Arya,Stark<<,3013
27,>>Jon,Snow<<,2013
,,Total,10000`)
	})
}

func TestTable_RenderCSV_RoundTrip(t *testing.T) {
	rows := []Row{
		{"Jon", `quoted "text" here`},
		{"Arya", "comma, separated"},
		{"Bran", "multi\nline"},
	}
	tw := NewWriter()
	tw.AppendHeader(Row{"Name", "Value"})
	tw.AppendRows(rows)

	// the output should be parseable by a standards-compliant CSV reader
	records, err := csv.NewReader(strings.NewReader(tw.RenderCSV())).ReadAll()
	assert.NoError(t, err)
	if assert.Len(t, records, len(rows)+1) {
		for idx, row := range rows {
			assert.Equal(t, fmt.Sprint(row[0]), records[idx+1][0])
			assert.Equal(t, fmt.Sprint(row[1]), records[idx+1][1])
		}
	}
}

func TestTable_RenderCSV_CarriageReturns(t *testing.T) {
	tw := NewWriter()
	tw.AppendRow(Row{"one\rtwo", "end\r"})
	tw.AppendRow(Row{"\rstart", "a\r\nb"})

	records, err := csv.NewReader(strings.NewReader(tw.RenderCSV())).ReadAll()
	assert.NoError(t, err)
	assert.Equal(t, [][]string{{"one\rtwo", "end\r"}, {"\rstart", "a\nb"}}, records)

	tw.Style().CSV.FieldProtection = true
	records, err = csv.NewReader(strings.NewReader(tw.RenderCSV())).ReadAll()
	assert.NoError(t, err)
	assert.Equal(t, [][]string{{"one\rtwo", "end\r"}, {"'\rstart", "a\nb"}}, records)
}

func TestTable_RenderCSV_Sorted(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(testHeader)
	tw.AppendRows(testRows)
	tw.AppendRow(Row{11, "Sansa", "Stark", 6000})
	tw.AppendFooter(testFooter)
	tw.SortBy([]SortBy{{Name: "Last Name", Mode: Asc}, {Name: "First Name", Mode: Asc}})

	compareOutput(t, tw.RenderCSV(), `
#,First Name,Last Name,Salary,
300,Tyrion,Lannister,5000,
20,Jon,Snow,2000,"You know nothing, Jon Snow!"
1,Arya,Stark,3000,
11,Sansa,Stark,6000,
,,Total,10000,`)
}

func TestTable_RenderCSV_SuppressTrailingSpaces(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(Row{"Name ", "Value "})
	tw.AppendRows([]Row{
		{"a \nb", "x "},
		{"c ", "x, "},
		{"d", " "},
	})
	tw.SetTitle("Title ")
	expected := tw.RenderCSV()

	// CSV has no padding, so the trailing spaces are content and are kept
	tw.SuppressTrailingSpaces()
	assert.Equal(t, expected, tw.RenderCSV())

	t.Run("single column", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendRows([]Row{{" "}, {"value "}, {"\u2003"}, {"a \nb "}})
		tw.SuppressTrailingSpaces()

		records, err := csv.NewReader(strings.NewReader(tw.RenderCSV())).ReadAll()
		assert.NoError(t, err)
		assert.Equal(t, [][]string{{" "}, {"value "}, {"\u2003"}, {"a \nb "}}, records)
	})
}

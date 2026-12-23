package table

import (
	"fmt"
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_compareNumbers_IntegerTies(t *testing.T) {
	for _, pair := range [][2]string{
		{"1700000000000000000", "1700000000000000001"},
		{"-9007199254740993", "-9007199254740992"},
		{"18446744073709551615", "18446744073709551616"},
		{"0999999999999999999", "1000000000000000000"},
		{"999999999999999999", "1000000000000000000"},
		{"-0", "00"},
		{"1e1", "010"},
		{"9007199254740992.0", "009007199254740993"},
	} {
		a, b := pair[0], pair[1]
		x, _ := parseNumber(a)
		y, _ := parseNumber(b)
		assert.Equal(t, x, y, "expected a float64 tie for %q and %q", a, b)
		want := exactNumber(a, x).Cmp(exactNumber(b, y))
		assert.Equal(t, want, compareNumbers(x, y, a, b), "%q vs %q", a, b)
		assert.Equal(t, -want, compareNumbers(y, x, b, a), "%q vs %q", b, a)
	}
}

func Test_exactNumber(t *testing.T) {
	assert.Equal(t, "9007199254740993", exactNumber("9007199254740993", 9007199254740992).RatString())
	assert.Equal(t, "1/10", exactNumber("0.1", 0.1).RatString())
	// falls back to the float64 value for text big.Rat cannot parse
	assert.Equal(t, big.NewRat(3, 2), exactNumber("one and a half", 1.5))
}

func TestTable_SortByWithRowConfig(t *testing.T) {
	tw := NewWriter()
	tw.AppendHeader(Row{"#", "Col1", "Col2"})
	tw.AppendRow(Row{3, "C", "C"})
	tw.AppendRow(Row{1, "A", "A"}, RowConfig{AutoMerge: true})
	tw.AppendRow(Row{2, "B", "B"})
	tw.SetStyle(StyleDefault)

	// sorting moves row 1 to the top along with its AutoMerge config
	tw.SortBy([]SortBy{{Number: 1, Mode: AscNumeric}})
	assert.Equal(t, `+---+------+------+
| # | COL1 | COL2 |
+---+------+------+
| 1 |      A      |
| 2 | B    | B    |
| 3 | C    | C    |
+---+------+------+`, tw.Render())

	// combining FilterBy and SortBy keeps RowConfig on the matching row
	tw.FilterBy([]FilterBy{{Number: 1, Operator: LessThan, Value: 3}})
	tw.SortBy([]SortBy{{Number: 1, Mode: DscNumeric}})
	assert.Equal(t, `+---+------+------+
| # | COL1 | COL2 |
+---+------+------+
| 2 | B    | B    |
| 1 |      A      |
+---+-------------+`, tw.Render())

	// clearing SortBy and FilterBy restores original order and config
	tw.FilterBy(nil)
	tw.SortBy(nil)
	assert.Equal(t, `+---+------+------+
| # | COL1 | COL2 |
+---+------+------+
| 3 | C    | C    |
| 1 |      A      |
| 2 | B    | B    |
+---+------+------+`, tw.Render())
}

func TestTable_sortRows_CustomLess(t *testing.T) {
	t.Run("AllReturnValues", func(t *testing.T) {
		table := Table{}
		table.AppendRows([]Row{
			{"c", "zebra"},
			{"a", "apple"},
			{"b", "banana"},
			{"b", "broccoli"},
		})
		table.initForRenderRows()
		table.SortBy([]SortBy{{
			Number: 1,
			CustomLess: func(iVal string, jVal string) int {
				if iVal < jVal {
					return -1
				}
				if iVal > jVal {
					return 1
				}
				return 0
			},
		}})
		assert.Equal(t, []int{1, 2, 3, 0}, table.getSortedRowIndices())
	})

	t.Run("EqualValuesContinueToNextColumn", func(t *testing.T) {
		table := Table{}
		table.AppendRows([]Row{
			{"same", "zebra"},
			{"same", "apple"},
			{"same", "banana"},
		})
		table.initForRenderRows()
		table.SortBy([]SortBy{
			{
				Number: 1,
				CustomLess: func(iVal string, jVal string) int {
					return 0 // All equal, continue to next column
				},
			},
			{Number: 2, Mode: Asc},
		})
		assert.Equal(t, []int{1, 2, 0}, table.getSortedRowIndices())
	})

	t.Run("WithColumnName", func(t *testing.T) {
		table := Table{}
		table.AppendHeader(Row{"Value", "Other"})
		table.AppendRows([]Row{
			{"zebra", "item"},
			{"apple", "item"},
			{"banana", "item"},
		})
		table.initForRenderRows()
		table.SortBy([]SortBy{{
			Name: "Value",
			CustomLess: func(iVal string, jVal string) int {
				if iVal < jVal {
					return -1
				}
				if iVal > jVal {
					return 1
				}
				return 0
			},
		}})
		assert.Equal(t, []int{1, 2, 0}, table.getSortedRowIndices())
	})
}

func TestTable_sortRows_IgnoreCase(t *testing.T) {
	// values that differ only in case are ordered by their case: upper-case
	// first going up, and lower-case first going down
	for _, test := range []struct {
		rows     []Row
		mode     SortMode
		expected []int
	}{
		{[]Row{{"A"}, {"a"}, {"B"}, {"b"}}, Asc, []int{0, 1, 2, 3}},
		{[]Row{{"A"}, {"a"}, {"B"}, {"b"}}, Dsc, []int{3, 2, 1, 0}},
		{[]Row{{"b"}, {"B"}, {"a"}, {"A"}}, Asc, []int{3, 2, 1, 0}},
		{[]Row{{"b"}, {"B"}, {"a"}, {"A"}}, Dsc, []int{0, 1, 2, 3}},
	} {
		table := Table{}
		table.AppendRows(test.rows)
		table.SetStyle(StyleDefault)
		table.initForRenderRows()

		table.SortBy([]SortBy{{Number: 1, Mode: test.mode, IgnoreCase: true}})
		assert.Equal(t, test.expected, table.getSortedRowIndices(), "%v %v", test.rows, test.mode)
	}
}

func TestTable_sortRows_InvalidMode(t *testing.T) {
	table := Table{}
	table.AppendRows([]Row{
		{1, "Arya", "Stark", 3000},
		{11, "Sansa", "Stark", 3000},
		{20, "Jon", "Snow", 2000, "You know nothing, Jon Snow!"},
		{300, "Tyrion", "Lannister", 5000},
	})
	table.SetStyle(StyleDefault)
	table.initForRenderRows()

	// sort by "First Name"
	table.SortBy([]SortBy{{Number: 2, Mode: AscNumeric}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())
}

func TestTable_sortRows_KeepsOrderOfEqualRows(t *testing.T) {
	table := Table{}
	var expected []int
	for idx := 0; idx < 40; idx++ {
		table.AppendRow(Row{idx, idx % 2})
	}
	for idx := 0; idx < 40; idx += 2 {
		expected = append(expected, idx)
	}
	for idx := 1; idx < 40; idx += 2 {
		expected = append(expected, idx)
	}
	table.SetStyle(StyleDefault)
	table.initForRenderRows()

	// rows with the same value in column #2 must keep their original order
	table.SortBy([]SortBy{{Number: 2, Mode: Asc}})
	assert.Equal(t, expected, table.getSortedRowIndices())
}

func TestTable_sortRows_MissingCells(t *testing.T) {
	table := Table{}
	table.AppendRows([]Row{
		{1, "Arya", "Stark", 3000, 9},
		{11, "Sansa", "Stark", 3000},
		{20, "Jon", "Snow", 2000, "You know nothing, Jon Snow!"},
		{300, "Tyrion", "Lannister", 5000, 7},
	})
	table.SetStyle(StyleDefault)
	table.initForRenderRows()

	// sort by "First Name"
	table.SortBy([]SortBy{{Number: 5, Mode: Asc}})
	assert.Equal(t, []int{1, 3, 0, 2}, table.getSortedRowIndices())
}

func TestTable_sortRows_MixedMode(t *testing.T) {
	table := Table{}
	table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
	table.AppendRows([]Row{
		/* 0 */ {1, "Arya", "Stark", 3000, 4},
		/* 1 */ {11, "Sansa", "Stark", 3000},
		/* 2 */ {20, "Jon", "Snow", 2000, "You know nothing, Jon Snow!"},
		/* 3 */ {300, "Tyrion", "Lannister", 5000, -7.54},
		/* 4 */ {400, "Jamie", "Lannister", 5000, nil},
		/* 5 */ {500, "Tywin", "Lannister", 5000, "-7.540"},
	})
	table.SetStyle(StyleDefault)
	table.initForRenderRows()

	// sort by nothing
	assert.Equal(t, []int{0, 1, 2, 3, 4, 5}, table.getSortedRowIndices())

	// sort column #5 in Ascending order alphabetically and then numerically
	table.SortBy([]SortBy{{Number: 5, Mode: AscAlphaNumeric}, {Number: 1, Mode: AscNumeric}})
	assert.Equal(t, []int{1, 4, 2, 3, 5, 0}, table.getSortedRowIndices())

	// sort column #5 in Ascending order numerically and then alphabetically
	table.SortBy([]SortBy{{Number: 5, Mode: AscNumericAlpha}, {Number: 1, Mode: AscNumeric}})
	assert.Equal(t, []int{3, 5, 0, 1, 4, 2}, table.getSortedRowIndices())

	// sort column #5 in Descending order alphabetically and then numerically
	table.SortBy([]SortBy{{Number: 5, Mode: DscAlphaNumeric}, {Number: 1, Mode: AscNumeric}})
	assert.Equal(t, []int{2, 4, 1, 0, 3, 5}, table.getSortedRowIndices())

	// sort column #5 in Descending order numerically and then alphabetically
	table.SortBy([]SortBy{{Number: 5, Mode: DscNumericAlpha}, {Number: 1, Mode: AscNumeric}})
	assert.Equal(t, []int{0, 3, 5, 2, 4, 1}, table.getSortedRowIndices())
}

func TestTable_sortRows_NumericPrecision(t *testing.T) {
	table := Table{}
	table.AppendRows([]Row{
		/* 0 */ {"9007199254740993"}, // 2^53 + 1, same float64 as 2^53
		/* 1 */ {uint64(9007199254740992)},
		/* 2 */ {"0.10000000000000000001"}, // same float64 as 0.1
		/* 3 */ {0.1},
		/* 4 */ {"1.00000000000000001"}, // same float64 as 1
		/* 5 */ {1},
		/* 6 */ {"1.0"}, // equal to 1
		/* 7 */ {int64(-9007199254740993)},
		/* 8 */ {"-9007199254740992"},
		/* 9 */ {"9.007199254740993e15"}, // equal to 2^53 + 1
		/* 10 */ {"0x1p53"}, // equal to 2^53
		/* 11 */ {"Inf"},
		/* 12 */ {"+Inf"},
	})
	table.initForRenderRows()

	// values that parse to the same float64 are ordered by their exact value,
	// and values that are exactly equal keep the order they were appended in
	expectedAsc := []int{7, 8, 3, 2, 5, 6, 4, 1, 10, 0, 9, 11, 12}
	expectedDsc := []int{11, 12, 0, 9, 1, 10, 4, 5, 6, 2, 3, 8, 7}
	for _, mode := range []SortMode{AscNumeric, AscAlphaNumeric, AscNumericAlpha} {
		table.SortBy([]SortBy{{Number: 1, Mode: mode}})
		assert.Equal(t, expectedAsc, table.getSortedRowIndices(), "mode %v", mode)
	}
	for _, mode := range []SortMode{DscNumeric, DscAlphaNumeric, DscNumericAlpha} {
		table.SortBy([]SortBy{{Number: 1, Mode: mode}})
		assert.Equal(t, expectedDsc, table.getSortedRowIndices(), "mode %v", mode)
	}
}

func TestTable_sortRows_NumericWithNonNumericCells(t *testing.T) {
	table := Table{}
	table.AppendRows([]Row{
		/* 0 */ {3, "c"},
		/* 1 */ {"", "z"},
		/* 2 */ {1, "a"},
		/* 3 */ {"N/A", "m"},
		/* 4 */ {2, "b"},
		/* 5 */ {math.NaN(), "k"},
	})
	table.initForRenderRows()

	// numbers are sorted, non-numeric cells (incl. NaN) come last in both
	// directions and are ordered by the next column
	table.SortBy([]SortBy{{Number: 1, Mode: AscNumeric}, {Number: 2, Mode: Asc}})
	assert.Equal(t, []int{2, 4, 0, 5, 3, 1}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 1, Mode: DscNumeric}, {Number: 2, Mode: Asc}})
	assert.Equal(t, []int{0, 4, 2, 5, 3, 1}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 1, Mode: AscNumeric}, {Number: 2, Mode: Dsc}})
	assert.Equal(t, []int{2, 4, 0, 1, 3, 5}, table.getSortedRowIndices())

	// NaN is not a number in the mixed modes either
	table.SortBy([]SortBy{{Number: 1, Mode: AscNumericAlpha}})
	assert.Equal(t, []int{2, 4, 0, 1, 3, 5}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 1, Mode: DscAlphaNumeric}})
	assert.Equal(t, []int{5, 3, 1, 0, 4, 2}, table.getSortedRowIndices())
}

func TestTable_sortRows_WithName(t *testing.T) {
	table := Table{}
	table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
	table.AppendRows([]Row{
		{1, "Arya", "Stark", 3000},
		{11, "Sansa", "Stark", 3000},
		{20, "Jon", "Snow", 2000, "You know nothing, Jon Snow!"},
		{300, "Tyrion", "Lannister", 5000},
	})
	table.SetStyle(StyleDefault)
	table.initForRenderRows()

	// sort by nothing
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	// sort by "#"
	table.SortBy([]SortBy{{Name: "#", Mode: AscNumeric}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "#", Mode: DscNumeric}})
	assert.Equal(t, []int{3, 2, 1, 0}, table.getSortedRowIndices())

	// sort by First Name, Last Name
	table.SortBy([]SortBy{{Name: "First Name", Mode: Asc}, {Name: "Last Name", Mode: Asc}})
	assert.Equal(t, []int{0, 2, 1, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "First Name", Mode: Asc}, {Name: "Last Name", Mode: Dsc}})
	assert.Equal(t, []int{0, 2, 1, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "First Name", Mode: Dsc}, {Name: "Last Name", Mode: Asc}})
	assert.Equal(t, []int{3, 1, 2, 0}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "First Name", Mode: Dsc}, {Name: "Last Name", Mode: Dsc}})
	assert.Equal(t, []int{3, 1, 2, 0}, table.getSortedRowIndices())

	// sort by Last Name, First Name
	table.SortBy([]SortBy{{Name: "Last Name", Mode: Asc}, {Name: "First Name", Mode: Asc}})
	assert.Equal(t, []int{3, 2, 0, 1}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "Last Name", Mode: Asc}, {Name: "First Name", Mode: Dsc}})
	assert.Equal(t, []int{3, 2, 1, 0}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "Last Name", Mode: Dsc}, {Name: "First Name", Mode: Asc}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "Last Name", Mode: Dsc}, {Name: "First Name", Mode: Dsc}})
	assert.Equal(t, []int{1, 0, 2, 3}, table.getSortedRowIndices())

	// sort by Unknown Column
	table.SortBy([]SortBy{{Name: "Last Name", Mode: Dsc}, {Name: "Foo Bar", Mode: Dsc}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	// sort by Salary
	table.SortBy([]SortBy{{Name: "Salary", Mode: AscNumeric}})
	assert.Equal(t, []int{2, 0, 1, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Name: "Salary", Mode: DscNumeric}})
	assert.Equal(t, []int{3, 0, 1, 2}, table.getSortedRowIndices())

	table.SortBy(nil)
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())
}

func TestTable_sortRows_WithNameAndHeaderTransformer(t *testing.T) {
	table := Table{}
	table.AppendHeader(Row{"First Name", "Salary"})
	table.AppendRows([]Row{
		{"Arya", 3000},
		{"Jon", 2000},
		{"Tyrion", 5000},
	})
	table.SetColumnConfigs([]ColumnConfig{{
		Name: "Salary",
		TransformerHeader: func(val interface{}) string {
			return fmt.Sprintf("%v ($)", val)
		},
	}})
	table.SetStyle(StyleDefault)
	table.initForRenderColumnConfigs()
	table.initForRenderRows()

	// the name of the column as appended, as used by ColumnConfig
	table.SortBy([]SortBy{{Name: "Salary", Mode: AscNumeric}})
	assert.Equal(t, []int{1, 0, 2}, table.getSortedRowIndices())

	// the name of the column as rendered keeps working
	table.SortBy([]SortBy{{Name: "Salary ($)", Mode: DscNumeric}})
	assert.Equal(t, []int{2, 0, 1}, table.getSortedRowIndices())
}

func TestTable_sortRows_WithoutName(t *testing.T) {
	table := Table{}
	table.AppendRows([]Row{
		{1, "Arya", "Stark", 3000},
		{11, "Sansa", "Stark", 3000},
		{20, "Jon", "Snow", 2000, "You know nothing, Jon Snow!"},
		{300, "Tyrion", "Lannister", 5000},
	})
	table.SetStyle(StyleDefault)
	table.initForRenderRows()

	// sort by nothing
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	// sort by "#"
	table.SortBy([]SortBy{{Number: 1, Mode: AscNumeric}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 1, Mode: DscNumeric}})
	assert.Equal(t, []int{3, 2, 1, 0}, table.getSortedRowIndices())

	// sort by First Name, Last Name
	table.SortBy([]SortBy{{Number: 2, Mode: Asc}, {Number: 3, Mode: Asc}})
	assert.Equal(t, []int{0, 2, 1, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 2, Mode: Asc}, {Number: 3, Mode: Dsc}})
	assert.Equal(t, []int{0, 2, 1, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 2, Mode: Dsc}, {Number: 3, Mode: Asc}})
	assert.Equal(t, []int{3, 1, 2, 0}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 2, Mode: Dsc}, {Number: 3, Mode: Dsc}})
	assert.Equal(t, []int{3, 1, 2, 0}, table.getSortedRowIndices())

	// sort by Last Name, First Name
	table.SortBy([]SortBy{{Number: 3, Mode: Asc}, {Number: 2, Mode: Asc}})
	assert.Equal(t, []int{3, 2, 0, 1}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 3, Mode: Asc}, {Number: 2, Mode: Dsc}})
	assert.Equal(t, []int{3, 2, 1, 0}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 3, Mode: Dsc}, {Number: 2, Mode: Asc}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 3, Mode: Dsc}, {Number: 2, Mode: Dsc}})
	assert.Equal(t, []int{1, 0, 2, 3}, table.getSortedRowIndices())

	// sort by Unknown Column
	table.SortBy([]SortBy{{Number: 3, Mode: Dsc}, {Number: 99, Mode: Dsc}})
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())

	// sort by Salary
	table.SortBy([]SortBy{{Number: 4, Mode: AscNumeric}})
	assert.Equal(t, []int{2, 0, 1, 3}, table.getSortedRowIndices())

	table.SortBy([]SortBy{{Number: 4, Mode: DscNumeric}})
	assert.Equal(t, []int{3, 0, 1, 2}, table.getSortedRowIndices())

	table.SortBy(nil)
	assert.Equal(t, []int{0, 1, 2, 3}, table.getSortedRowIndices())
}

package table

import (
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_exactNumber(t *testing.T) {
	assert.Equal(t, "9007199254740993", exactNumber("9007199254740993", 9007199254740992).RatString())
	assert.Equal(t, "1/10", exactNumber("0.1", 0.1).RatString())
	// falls back to the float64 value for text big.Rat cannot parse
	assert.Equal(t, big.NewRat(3, 2), exactNumber("one and a half", 1.5))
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

func TestTable_sortRows_NumericOverflow(t *testing.T) {
	table := Table{}
	table.AppendRows([]Row{
		/* 0 */ {"1e999"}, // finite, but overflows float64
		/* 1 */ {"2"},
		/* 2 */ {"-1e999"}, // finite, but overflows float64
		/* 3 */ {"Inf"},
		/* 4 */ {"-Inf"},
		/* 5 */ {"abc"},
		/* 6 */ {"1e308"},
		/* 7 */ {"2e999"},
		/* 8 */ {"-2e999"},
		/* 9 */ {"Infinity"},
	})
	table.initForRenderRows()

	// numbers beyond the float64 range keep their numeric place: below
	// +Inf, above -Inf, and ordered against each other by exact value;
	// non-numeric cells still come last in the numeric modes
	expectedAsc := []int{4, 8, 2, 1, 6, 0, 7, 3, 9, 5}
	expectedDsc := []int{3, 9, 7, 0, 6, 1, 2, 8, 4, 5}
	for _, mode := range []SortMode{AscNumeric, AscAlphaNumeric, AscNumericAlpha} {
		table.SortBy([]SortBy{{Number: 1, Mode: mode}})
		if mode == AscAlphaNumeric {
			// alphanumeric cells come before numeric ones in this mode
			assert.Equal(t, []int{5, 4, 8, 2, 1, 6, 0, 7, 3, 9}, table.getSortedRowIndices(), "mode %v", mode)
		} else {
			assert.Equal(t, expectedAsc, table.getSortedRowIndices(), "mode %v", mode)
		}
	}
	for _, mode := range []SortMode{DscNumeric, DscAlphaNumeric, DscNumericAlpha} {
		table.SortBy([]SortBy{{Number: 1, Mode: mode}})
		if mode == DscAlphaNumeric {
			assert.Equal(t, []int{5, 3, 9, 7, 0, 6, 1, 2, 8, 4}, table.getSortedRowIndices(), "mode %v", mode)
		} else {
			assert.Equal(t, expectedDsc, table.getSortedRowIndices(), "mode %v", mode)
		}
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

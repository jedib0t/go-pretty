package table

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTable_calculateNumColumnsFromRaw(t *testing.T) {
	t.Run("WithFooter", func(t *testing.T) {
		table := Table{}
		table.AppendHeader(Row{"#", "Name"})
		table.AppendRows([]Row{
			{1, "Arya"},
			{2, "Jon"},
		})
		table.AppendFooter(Row{"Total", "Count", "Extra", "Column"})
		table.SetStyle(StyleDefault)
		table.initForRenderRows()

		table.calculateNumColumnsFromRaw()
		assert.Equal(t, 4, table.numColumns)
	})

	t.Run("WithMultipleHeaders", func(t *testing.T) {
		table := Table{}
		table.AppendHeader(Row{"#", "Name"})
		table.AppendHeader(Row{"ID", "First", "Last", "Extra"})
		table.AppendRows([]Row{
			{1, "Arya"},
			{2, "Jon"},
		})
		table.SetStyle(StyleDefault)
		table.initForRenderRows()

		table.calculateNumColumnsFromRaw()
		assert.Equal(t, 4, table.numColumns)
	})
}

func TestTable_FilterFloat32(t *testing.T) {
	table := Table{}
	for _, value := range []float32{0.1, 0.7} {
		matches := func(op FilterOperator) bool {
			return table.matchesFilterRaw(Row{value}, FilterBy{Number: 1, Operator: op, Value: value})
		}
		assert.False(t, matches(LessThan), "%v < itself", value)
		assert.False(t, matches(GreaterThan), "%v > itself", value)
		assert.True(t, matches(LessThanOrEqual), "%v <= itself", value)
		assert.True(t, matches(GreaterThanOrEqual), "%v >= itself", value)
	}

	for _, cell := range []interface{}{"0.1", "0.10", float64(0.1)} {
		filter := FilterBy{Number: 1, Operator: LessThan, Value: float32(0.1)}
		assert.False(t, table.matchesFilterRaw(Row{cell}, filter), "%T(0.1) < float32(0.1)", cell)
		filter.Operator = LessThanOrEqual
		assert.True(t, table.matchesFilterRaw(Row{cell}, filter), "%T(0.1) <= float32(0.1)", cell)
	}
}

func TestTable_FilterInvalidRegexLiteral(t *testing.T) {
	for _, tc := range []struct {
		op   FilterOperator
		want []Row
	}{
		{RegexMatch, []Row{{"A["}, {"a["}}},
		{RegexNotMatch, []Row{{"other"}}},
	} {
		table := Table{}
		table.AppendRows([]Row{{"A["}, {"other"}, {"a["}})
		table.FilterBy([]FilterBy{{Number: 1, Operator: tc.op, Value: "a[", IgnoreCase: true}})
		table.initForRenderRows()
		assert.Equal(t, tc.want, table.rowsRawFiltered)
	}
}

func TestTable_FilterNumericCompatibility(t *testing.T) {
	for _, test := range []struct {
		name  string
		cell  interface{}
		value interface{}
		want  bool
	}{
		{"decimal", 1.5, float32(1.25), true},
		{"exponent", "1e3", "999", true},
		{"positive-infinity", math.Inf(1), int64(math.MaxInt64), true},
		{"infinite-threshold", int64(math.MaxInt64), math.Inf(1), false},
		{"nan-cell", math.NaN(), 0, false},
		{"nan-threshold", 1, math.NaN(), false},
		{"invalid-cell", "invalid", 0, false},
		{"invalid-threshold", 1, "invalid", false},
		{"overflow-cell", "1e999", 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			table := Table{}
			assert.Equal(t, test.want, table.matchesFilterRaw(Row{test.cell}, FilterBy{
				Number: 1, Operator: GreaterThan, Value: test.value,
			}))
		})
	}
}

func TestTable_FilterNumericPrecision(t *testing.T) {
	for _, values := range []struct {
		name      string
		low, high interface{}
	}{
		{"int64", int64(9007199254740992), int64(9007199254740993)},
		{"negative", int64(-9007199254740993), int64(-9007199254740992)},
		{"max-int64", int64(math.MaxInt64 - 1), int64(math.MaxInt64)},
		{"max-uint64", uint64(math.MaxUint64 - 1), uint64(math.MaxUint64)},
		{"string", "9007199254740992", "9007199254740993"},
		{"timestamps", "1700000000.000000001", "1700000000.000000002"},
		{"negative-decimal", "-1.00000000000000001", -1},
		{"exponent", int64(9007199254740992), "9.007199254740993e15"},
	} {
		t.Run(values.name, func(t *testing.T) {
			for _, test := range []struct {
				name      string
				operator  FilterOperator
				threshold interface{}
				want      []Row
			}{
				{"greater", GreaterThan, values.low, []Row{{values.high}}},
				{"greater-or-equal", GreaterThanOrEqual, values.high, []Row{{values.high}}},
				{"less", LessThan, values.high, []Row{{values.low}}},
				{"less-or-equal", LessThanOrEqual, values.low, []Row{{values.low}}},
			} {
				t.Run(test.name, func(t *testing.T) {
					table := Table{}
					table.AppendHeader(Row{"ID"})
					table.AppendRows([]Row{{values.low}, {values.high}})
					table.FilterBy([]FilterBy{{Number: 1, Operator: test.operator, Value: test.threshold}})
					table.initForRenderRows()
					assert.Equal(t, test.want, table.rowsRawFiltered)
				})
			}
		})
	}
}

func TestTable_FilterRows(t *testing.T) {
	t.Run("BasicOperators", func(t *testing.T) {
		t.Run("Equal", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: Equal, Value: "Jon"}})
			table.initForRenderRows()

			assert.Equal(t, 1, len(table.rowsRawFiltered))
			assert.Equal(t, "Jon", table.rowsRawFiltered[0][1])
		})

		t.Run("NotEqual", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: NotEqual, Value: "Jon"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("GreaterThan", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 4, Operator: GreaterThan, Value: 2000}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("LessThan", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 4, Operator: LessThan, Value: 4000}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("GreaterThanOrEqual", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 4, Operator: GreaterThanOrEqual, Value: 3000}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("LessThanOrEqual", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 4, Operator: LessThanOrEqual, Value: 3000}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})
	})

	t.Run("StringOperations", func(t *testing.T) {
		t.Run("Contains", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: Contains, Value: "on"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("NotContains", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: NotContains, Value: "on"}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("StartsWith", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: StartsWith, Value: "T"}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("EndsWith", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: EndsWith, Value: "a"}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})
	})

	t.Run("RegexOperations", func(t *testing.T) {
		t.Run("RegexMatch", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: RegexMatch, Value: "^[JT]"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("RegexNotMatch", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: RegexNotMatch, Value: "^[JT]"}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("InvalidRegex", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "Jon"},
				{3, "Tyrion"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: RegexMatch, Value: "[", IgnoreCase: false}})
			table.initForRenderRows()
			assert.Empty(t, table.rowsRawFiltered)
		})
	})

	t.Run("CaseSensitivity", func(t *testing.T) {
		t.Run("Equal", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: Equal, Value: "JON", IgnoreCase: true}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("Contains", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "JON"},
				{3, "Tyrion"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: Contains, Value: "jon", IgnoreCase: true}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("StartsWith", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "JON"},
				{3, "Tyrion"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: StartsWith, Value: "j", IgnoreCase: true}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("EndsWith", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "JON"},
				{3, "Tyrion"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: EndsWith, Value: "n", IgnoreCase: true}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("RegexMatch", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "JON"},
				{3, "Tyrion"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: RegexMatch, Value: "^j", IgnoreCase: true}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})
	})

	t.Run("NumericTypes", func(t *testing.T) {
		t.Run("Int", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
				{3, "300"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: GreaterThan, Value: int(150)}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("Int64", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
				{3, "300"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: GreaterThan, Value: int64(150)}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("Float32", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
				{3, "300"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: LessThan, Value: float32(250.5)}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("Float64", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100.5"},
				{2, "200.5"},
				{3, "300.5"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: LessThan, Value: float64(250.0)}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("StringNumeric", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 4, Operator: GreaterThan, Value: "2500"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("NonNumericCellValue", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name", "Value"})
			table.AppendRows([]Row{
				{1, "Arya", "abc"},
				{2, "Jon", "200"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 3, Operator: GreaterThan, Value: 100}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("NonNumericFilterValue", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
			})
			table.SetStyle(StyleDefault)

			type customType struct{ val int }
			table.FilterBy([]FilterBy{{Number: 2, Operator: GreaterThan, Value: customType{val: 150}}})
			table.initForRenderRows()
			assert.Empty(t, table.rowsRawFiltered)
		})

		t.Run("StringFilterValueInvalid", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: GreaterThan, Value: "not-a-number"}})
			table.initForRenderRows()
			assert.Empty(t, table.rowsRawFiltered)
		})

		t.Run("DefaultCaseParsable", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 2, Operator: GreaterThan, Value: uint8(150)}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("DefaultCaseUnparsable", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Value"})
			table.AppendRows([]Row{
				{1, "100"},
				{2, "200"},
			})
			table.SetStyle(StyleDefault)

			type unparsableType struct {
				Field string
			}
			table.FilterBy([]FilterBy{{Number: 2, Operator: GreaterThan, Value: unparsableType{Field: "150"}}})
			table.initForRenderRows()
			assert.Empty(t, table.rowsRawFiltered)
		})
	})

	t.Run("EdgeCases", func(t *testing.T) {
		t.Run("InvalidColumn", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 99, Operator: Equal, Value: "test"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("InvalidColumnIndexNegative", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "Jon"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 0, Operator: Equal, Value: "test"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("ColumnIndexOutOfBounds", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "Jon"},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 10, Operator: Equal, Value: "test"}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("RowWithFewerColumns", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", 3000},
				{2, "Jon"},
				{300, "Tyrion", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 3, Operator: GreaterThan, Value: 2000}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
			assert.Equal(t, "Arya", table.rowsRawFiltered[0][1])
			assert.Equal(t, "Tyrion", table.rowsRawFiltered[1][1])
		})

		t.Run("InvalidOperator", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name"})
			table.AppendRows([]Row{
				{1, "Arya"},
				{2, "Jon"},
			})
			table.SetStyle(StyleDefault)

			invalidFilter := FilterBy{Number: 2, Operator: FilterOperator(999), Value: "Arya"}
			table.FilterBy([]FilterBy{invalidFilter})
			table.initForRenderRows()
			assert.Empty(t, table.rowsRawFiltered)
		})

		t.Run("NoFilters", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.initForRenderRows()
			assert.Equal(t, 3, len(table.rowsRawFiltered))
		})
	})

	t.Run("SpecialFeatures", func(t *testing.T) {
		t.Run("MultipleFilters", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
				{400, "Sansa", "Stark", 3000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{
				{Number: 4, Operator: GreaterThanOrEqual, Value: 3000},
				{Number: 3, Operator: Contains, Value: "Stark"},
			})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("CustomFilter", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{
				Number: 2,
				CustomFilter: func(cellValue string) bool {
					return len(cellValue) > 3
				},
			}})
			table.initForRenderRows()
			assert.Equal(t, 2, len(table.rowsRawFiltered))
		})

		t.Run("ByName", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Name: "First Name", Operator: Equal, Value: "Jon"}})
			table.initForRenderRows()
			assert.Equal(t, 1, len(table.rowsRawFiltered))
		})

		t.Run("WithSorting", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "First Name", "Last Name", "Salary"})
			table.AppendRows([]Row{
				{1, "Arya", "Stark", 3000},
				{20, "Jon", "Snow", 2000},
				{300, "Tyrion", "Lannister", 5000},
				{400, "Sansa", "Stark", 2500},
			})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 4, Operator: GreaterThan, Value: 2000}})
			table.SortBy([]SortBy{{Number: 4, Mode: AscNumeric}})
			table.initForRenderRows()

			assert.Equal(t, 3, len(table.rows))
			assert.Equal(t, "2500", table.rows[0][3])
			assert.Equal(t, "3000", table.rows[1][3])
			assert.Equal(t, "5000", table.rows[2][3])
		})

		t.Run("WithSeparators", func(t *testing.T) {
			table := Table{}
			table.AppendHeader(Row{"#", "Name", "Salary"})
			table.AppendRow(Row{1, "Arya", 3000})
			table.AppendSeparator()
			table.AppendRow(Row{20, "Jon", 2000})
			table.AppendRow(Row{300, "Tyrion", 5000})
			table.AppendSeparator()
			table.AppendRow(Row{400, "Sansa", 2500})
			table.SetStyle(StyleDefault)

			table.FilterBy([]FilterBy{{Number: 3, Operator: GreaterThan, Value: 2000}})
			table.initForRenderRows()

			assert.Equal(t, 3, len(table.rowsRawFiltered))
			assert.True(t, table.separators[0])
			assert.True(t, table.separators[1])
			assert.False(t, table.separators[2])
		})

		t.Run("WithSeparatorsRenderedAgain", func(t *testing.T) {
			tw := NewWriter()
			tw.AppendHeader(Row{"#", "Name"})
			tw.AppendRow(Row{1, "Arya"})
			tw.AppendRow(Row{2, "Jon"})
			tw.AppendSeparator()
			tw.AppendRow(Row{3, "Tyrion"})
			tw.SetStyle(StyleDefault)

			tw.FilterBy([]FilterBy{{Number: 1, Operator: GreaterThan, Value: 1}})
			expectedFiltered := `+---+--------+
| # | NAME   |
+---+--------+
| 2 | Jon    |
+---+--------+
| 3 | Tyrion |
+---+--------+`
			assert.Equal(t, expectedFiltered, tw.Render())
			assert.Equal(t, expectedFiltered, tw.Render())

			tw.FilterBy(nil)
			assert.Equal(t, `+---+--------+
| # | NAME   |
+---+--------+
| 1 | Arya   |
| 2 | Jon    |
+---+--------+
| 3 | Tyrion |
+---+--------+`, tw.Render())

			// a separator appended after a filtered render follows the last row
			tw.FilterBy([]FilterBy{{Number: 1, Operator: GreaterThan, Value: 1}})
			_ = tw.Render()
			tw.AppendRow(Row{4, "Sansa"})
			tw.AppendSeparator()
			tw.AppendRow(Row{5, "Bran"})
			tw.FilterBy(nil)
			assert.Equal(t, `+---+--------+
| # | NAME   |
+---+--------+
| 1 | Arya   |
| 2 | Jon    |
+---+--------+
| 3 | Tyrion |
| 4 | Sansa  |
+---+--------+
| 5 | Bran   |
+---+--------+`, tw.Render())
		})

		t.Run("WithRowConfig", func(t *testing.T) {
			tw := NewWriter()
			tw.AppendHeader(Row{"#", "Col1", "Col2"})
			tw.AppendRow(Row{1, "A", "A"})
			tw.AppendRow(Row{2, "B", "B"}, RowConfig{AutoMerge: true})
			tw.AppendRow(Row{3, "C", "C"})
			tw.SetStyle(StyleDefault)

			// filtering out row 1 keeps AutoMerge on row 2 and not on row 3
			tw.FilterBy([]FilterBy{{Number: 1, Operator: GreaterThan, Value: 1}})
			expectedFiltered := `+---+------+------+
| # | COL1 | COL2 |
+---+------+------+
| 2 |      B      |
| 3 | C    | C    |
+---+------+------+`
			assert.Equal(t, expectedFiltered, tw.Render())
			assert.Equal(t, expectedFiltered, tw.Render())

			// removing the filter restores AutoMerge to row 2 only
			tw.FilterBy(nil)
			assert.Equal(t, `+---+------+------+
| # | COL1 | COL2 |
+---+------+------+
| 1 | A    | A    |
| 2 |      B      |
| 3 | C    | C    |
+---+------+------+`, tw.Render())

			// appending a row with RowConfig after a filtered render attaches it to the new row
			tw.FilterBy([]FilterBy{{Number: 1, Operator: GreaterThan, Value: 1}})
			_ = tw.Render()
			tw.AppendRow(Row{4, "D", "D"}, RowConfig{AutoMerge: true})
			tw.FilterBy(nil)
			assert.Equal(t, `+---+------+------+
| # | COL1 | COL2 |
+---+------+------+
| 1 | A    | A    |
| 2 |      B      |
| 3 | C    | C    |
| 4 |      D      |
+---+-------------+`, tw.Render())
		})
	})
}

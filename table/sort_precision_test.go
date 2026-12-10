package table

import (
	"encoding/csv"
	"reflect"
	"strings"
	"testing"
)

func TestRenderCSVSortPreservesLargeIntegerOrder(t *testing.T) {
	const smaller = "9007199254740992"
	const larger = "9007199254740993"
	for _, tc := range []struct {
		name   string
		mode   SortMode
		first  string
		second string
		want   string
	}{
		{"ascending", AscNumeric, larger, smaller, smaller + "\n" + larger},
		{"descending", DscNumeric, smaller, larger, larger + "\n" + smaller},
		{"mixed", AscAlphaNumeric, larger, smaller, smaller + "\n" + larger},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tw := NewWriter()
			tw.AppendRows([]Row{{tc.first}, {tc.second}})
			tw.SortBy([]SortBy{{Number: 1, Mode: tc.mode}})
			if got := tw.RenderCSV(); got != tc.want {
				t.Fatalf("RenderCSV() = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestRenderCSVSortKeepsLargeMixedNumericValuesInOrder(t *testing.T) {
	tw := NewWriter()
	tw.AppendRows([]Row{
		{uint64(9007199254740993), "larger unsigned"},
		{"9007199254740992.5", "decimal"},
		{int64(-9007199254740992), "larger negative"},
		{int64(-9007199254740993), "smaller negative"},
		{float64(9007199254740992), "float"},
		{"9.007199254740992e15", "scientific"},
		{int64(9007199254740992), "signed"},
		{uint64(9007199254740992), "unsigned"},
		{"0x1p53", "hex"},
		{"NaN", "nan"},
		{"n/a", "not a number"},
	})
	tw.SortBy([]SortBy{{Number: 1, Mode: AscNumeric}})

	records, err := csv.NewReader(strings.NewReader(tw.RenderCSV())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(records))
	for _, record := range records {
		got = append(got, record[1])
	}
	want := []string{
		"smaller negative", "larger negative", "float", "scientific", "signed",
		"unsigned", "hex", "decimal", "larger unsigned", "nan", "not a number",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("row order = %q; want %q", got, want)
	}
}

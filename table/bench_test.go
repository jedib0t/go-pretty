package table

import (
	"fmt"
	"testing"
)

var benchResultStr string

func benchGenerateTable(numRows int, numCols int) Writer {
	header := make(Row, numCols)
	for colIdx := range header {
		header[colIdx] = fmt.Sprintf("Column #%d", colIdx+1)
	}

	tw := NewWriter()
	tw.AppendHeader(header)
	for rowIdx := 0; rowIdx < numRows; rowIdx++ {
		row := make(Row, numCols)
		for colIdx := range row {
			row[colIdx] = fmt.Sprintf("value %d-%d", rowIdx+1, colIdx+1)
		}
		tw.AppendRow(row)
	}
	return tw
}

func benchGenerateTableSmall() Writer {
	tw := NewWriter()
	tw.AppendHeader(testHeader)
	tw.AppendRows(testRows)
	tw.AppendFooter(testFooter)
	tw.SetCaption(testCaption)
	return tw
}

func BenchmarkTable_Filter_InvalidRegex(b *testing.B) {
	tw := benchGenerateTable(1000, 3)
	tw.FilterBy([]FilterBy{{Number: 1, Operator: RegexMatch, Value: "["}})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResultStr = tw.Render()
	}
}

func BenchmarkTable_Filter_RegexMatch(b *testing.B) {
	tw := benchGenerateTable(1000, 3)
	tw.FilterBy([]FilterBy{
		{Number: 1, Operator: RegexMatch, Value: `^value [0-9]?[02468]0?-1$`},
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResultStr = tw.Render()
	}
}

func BenchmarkTable_Render(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchResultStr = benchGenerateTableSmall().Render()
	}
}

func BenchmarkTable_RenderCSV(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchResultStr = benchGenerateTableSmall().RenderCSV()
	}
}

func BenchmarkTable_RenderHTML(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchResultStr = benchGenerateTableSmall().RenderHTML()
	}
}

func BenchmarkTable_RenderLarge(b *testing.B) {
	tw := benchGenerateTable(1000, 10)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResultStr = tw.Render()
	}
}

func BenchmarkTable_RenderLargeColored(b *testing.B) {
	tw := benchGenerateTable(1000, 10)
	tw.SetStyle(StyleColoredBright)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchResultStr = tw.Render()
	}
}

func BenchmarkTable_RenderMarkdown(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchResultStr = benchGenerateTableSmall().RenderMarkdown()
	}
}

func BenchmarkTable_SortNumeric(b *testing.B) {
	for _, test := range []struct {
		name string
		base int64
	}{
		{"SmallIntegers", 0},
		{"UnixNano", 1700000000000000000},
	} {
		b.Run(test.name, func(b *testing.B) {
			tw := NewWriter()
			// Visit all 1000 consecutive values in the same unsorted order.
			for i := 0; i < 1000; i++ {
				tw.AppendRow(Row{test.base + int64(i*37%1000)})
			}
			tw.SortBy([]SortBy{{Number: 1, Mode: AscNumeric}})

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchResultStr = tw.RenderCSV()
			}
		})
	}
}

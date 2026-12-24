package table

import (
	"testing"
)

func TestTable_Render_Paged_MergedCells(t *testing.T) {
	t.Run("cell with multiple lines at the top of a page", func(t *testing.T) {
		for _, separateRows := range []bool{false, true} {
			tw := NewWriter()
			tw.AppendHeader(Row{"Host", "Disk"})
			tw.AppendRow(Row{"alpha\nbeta", "d0"})
			tw.AppendRow(Row{"alpha\nbeta", "d1"})
			tw.AppendRow(Row{"alpha\nbeta", "d2"})
			tw.SetColumnConfigs([]ColumnConfig{{Number: 1, AutoMerge: true}})
			tw.SetPageSize(2)
			tw.Style().Options.SeparateRows = separateRows

			compareOutput(t, tw.Render(), `
+-------+------+
| HOST  | DISK |
+-------+------+
| alpha | d0   |
| beta  |      |
+-------+------+

+-------+------+
| HOST  | DISK |
+-------+------+
| alpha | d1   |
| beta  |      |
+-------+------+

+-------+------+
| HOST  | DISK |
+-------+------+
| alpha | d2   |
| beta  |      |
+-------+------+`)
		}
	})

	t.Run("page break in the middle of a row at the top of a page", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendHeader(Row{"Host", "Disk"})
		tw.AppendRow(Row{"a host\nname\nthat\nwraps", "d0"})
		tw.AppendRow(Row{"a host\nname\nthat\nwraps", "d1"})
		tw.AppendRow(Row{"b", "d2"})
		tw.SetColumnConfigs([]ColumnConfig{{Number: 1, AutoMerge: true}})
		tw.SetPageSize(2)
		tw.Style().Options.SeparateRows = true

		compareOutput(t, tw.Render(), `
+--------+------+
| HOST   | DISK |
+--------+------+
| a host | d0   |
| name   |      |
+--------+------+

+--------+------+
| HOST   | DISK |
+--------+------+
| that   |      |
| wraps  |      |
+--------+------+

+--------+------+
| HOST   | DISK |
+--------+------+
| a host | d1   |
| name   |      |
+--------+------+

+--------+------+
| HOST   | DISK |
+--------+------+
| that   |      |
| wraps  |      |
+--------+------+

+--------+------+
| HOST   | DISK |
+--------+------+
| b      | d2   |
+--------+------+`)
	})

	t.Run("rows below the top of a page still merge", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendHeader(Row{"Host", "Disk"})
		tw.AppendRow(Row{"alpha\nbeta", "d0"})
		tw.AppendRow(Row{"alpha\nbeta", "d1"})
		tw.AppendRow(Row{"alpha\nbeta", "d2"})
		tw.AppendRow(Row{"alpha\nbeta", "d3"})
		tw.SetColumnConfigs([]ColumnConfig{{Number: 1, AutoMerge: true}})
		tw.SetPageSize(3)
		tw.Style().Options.SeparateRows = true

		compareOutput(t, tw.Render(), `
+-------+------+
| HOST  | DISK |
+-------+------+
| alpha | d0   |
| beta  |      |
|       +------+
|       | d1   |
+-------+------+

+-------+------+
| HOST  | DISK |
+-------+------+
| alpha | d2   |
| beta  |      |
|       +------+
|       | d3   |
+-------+------+`)
	})
}

func TestTable_Render_Paged_Separators(t *testing.T) {
	rows := []Row{
		{"alpha", "disk0\n(ssd)"},
		{"alpha", "disk1"},
		{"alpha", "disk2\n(ssd)"},
		{"alpha", "disk3"},
		{"alpha", "disk4\n(ssd)"},
	}

	t.Run("rows with multiple lines", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendHeader(Row{"Host", "Disk"})
		tw.AppendRows(rows)
		tw.SetPageSize(3)
		tw.Style().Options.SeparateRows = true

		compareOutput(t, tw.Render(), `
+-------+-------+
| HOST  | DISK  |
+-------+-------+
| alpha | disk0 |
|       | (ssd) |
+-------+-------+
| alpha | disk1 |
+-------+-------+

+-------+-------+
| HOST  | DISK  |
+-------+-------+
| alpha | disk2 |
|       | (ssd) |
+-------+-------+
| alpha | disk3 |
+-------+-------+

+-------+-------+
| HOST  | DISK  |
+-------+-------+
| alpha | disk4 |
|       | (ssd) |
+-------+-------+`)
	})

	t.Run("vertically merged cells", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendHeader(Row{"Host", "Disk"})
		for _, row := range rows {
			tw.AppendRow(row)
			tw.AppendSeparator()
		}
		tw.SetColumnConfigs([]ColumnConfig{{Number: 1, AutoMerge: true}})
		tw.SetPageSize(3)

		compareOutput(t, tw.Render(), `
+-------+-------+
| HOST  | DISK  |
+-------+-------+
| alpha | disk0 |
|       | (ssd) |
|       +-------+
|       | disk1 |
+-------+-------+

+-------+-------+
| HOST  | DISK  |
+-------+-------+
| alpha | disk2 |
|       | (ssd) |
|       +-------+
|       | disk3 |
+-------+-------+

+-------+-------+
| HOST  | DISK  |
+-------+-------+
| alpha | disk4 |
|       | (ssd) |
+-------+-------+`)
	})

	t.Run("page break in the middle of a row", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendRow(Row{"a\nb\nc"})
		tw.AppendRow(Row{"d\ne"})
		tw.AppendRow(Row{"f"})
		tw.SetPageSize(2)
		tw.Style().Options.SeparateRows = true

		compareOutput(t, tw.Render(), `
+---+
| a |
| b |
+---+

+---+
| c |
+---+
| d |
+---+

+---+
| e |
+---+
| f |
+---+`)
	})

	t.Run("skipped clipped lines", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendRow(Row{"a\nb", "1\n2\n3"})
		tw.AppendRow(Row{"c", "4"})
		tw.AppendRow(Row{"d", "5"})
		tw.SetPageSize(2)
		tw.Style().Options.SeparateRows = true
		tw.Style().Options.SkipEmptyRowsWhenClipped = true
		tw.Style().Size.WidthMax = 6

		compareOutput(t, tw.Render(), `
+--- ~
| a  ~
| b  ~
+--- ~

+--- ~
| c  ~
+--- ~
| d  ~
+--- ~`)
	})

	t.Run("more header and footer rows than the page size", func(t *testing.T) {
		tw := NewWriter()
		tw.AppendHeader(Row{"h1"})
		tw.AppendHeader(Row{"h2"})
		tw.AppendRow(Row{"a"})
		tw.AppendRow(Row{"b"})
		tw.AppendFooter(Row{"f1"})
		tw.AppendFooter(Row{"f2"})
		tw.SetPageSize(1)
		tw.Style().Options.SeparateRows = true

		compareOutput(t, tw.Render(), `
+----+
| H1 |
+----+
| H2 |
+----+
| a  |
+----+
| F1 |
+----+
| F2 |
+----+

+----+
| H1 |
+----+
| H2 |
+----+
| b  |
+----+
| F1 |
+----+
| F2 |
+----+`)
	})
}

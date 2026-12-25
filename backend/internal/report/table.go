// Package report renders tabular reports as downloadable files.
package report

// Table is a titled list of rows. Cells hold a string or an int.
type Table struct {
	Title   string
	Notes   []string
	Columns []Column
	Rows    [][]any
}

// Column widths are relative; the renderers scale them to the page or sheet.
type Column struct {
	Header  string
	Width   float64
	Numeric bool
}

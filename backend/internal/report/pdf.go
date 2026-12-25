package report

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
)

const (
	pdfFont      = "Helvetica"
	pdfMargin    = 10.0
	pdfRowHeight = 6.5
	pdfCellPad   = 2.0
)

func PDF(table Table) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	// The built-in fonts use code page 1252.
	encode := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(pdfMargin, pdfMargin, pdfMargin)
	pdf.SetAutoPageBreak(false, pdfMargin)
	pdf.SetTitle(table.Title, true)
	pdf.AliasNbPages("")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-pdfMargin)
		pdf.SetFont(pdfFont, "", 8)
		pdf.SetTextColor(110, 110, 110)
		pdf.CellFormat(0, 5, fmt.Sprintf("Halaman %d dari {nb}", pdf.PageNo()), "", 0, "R", false, 0, "")
	})

	pageWidth, pageHeight := pdf.GetPageSize()
	widths := pdfColumnWidths(table.Columns, pageWidth-2*pdfMargin)

	writeHeader := func() {
		pdf.SetFont(pdfFont, "B", 8.5)
		pdf.SetFillColor(30, 58, 95)
		pdf.SetTextColor(255, 255, 255)
		for index, column := range table.Columns {
			pdf.CellFormat(widths[index], pdfRowHeight+0.5, encode(column.Header), "", 0, pdfAlign(column), true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetFont(pdfFont, "", 8.5)
		pdf.SetTextColor(30, 30, 30)
	}

	pdf.AddPage()
	pdf.SetFont(pdfFont, "B", 15)
	pdf.CellFormat(0, 8, encode(table.Title), "", 1, "L", false, 0, "")
	pdf.SetFont(pdfFont, "", 9)
	for _, note := range table.Notes {
		pdf.CellFormat(0, 5, encode(note), "", 1, "L", false, 0, "")
	}
	pdf.Ln(2)
	writeHeader()

	pdf.SetFillColor(243, 246, 250)
	for rowIndex, row := range table.Rows {
		if pdf.GetY()+pdfRowHeight > pageHeight-1.5*pdfMargin {
			pdf.AddPage()
			writeHeader()
			pdf.SetFillColor(243, 246, 250)
		}
		for index, value := range row {
			text := fitText(pdf, encode(pdfText(value)), widths[index]-pdfCellPad)
			pdf.CellFormat(widths[index], pdfRowHeight, text, "", 0, pdfAlign(table.Columns[index]), rowIndex%2 == 1, 0, "")
		}
		pdf.Ln(-1)
	}
	if len(table.Rows) == 0 {
		pdf.CellFormat(0, 10, "Tidak ada data untuk filter ini.", "", 1, "C", false, 0, "")
	}

	var buffer bytes.Buffer
	if err := pdf.Output(&buffer); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func pdfColumnWidths(columns []Column, available float64) []float64 {
	total := 0.0
	for _, column := range columns {
		total += column.Width
	}
	widths := make([]float64, 0, len(columns))
	for _, column := range columns {
		widths = append(widths, column.Width/total*available)
	}
	return widths
}

func pdfAlign(column Column) string {
	if column.Numeric {
		return "R"
	}
	return "L"
}

func pdfText(value any) string {
	if number, ok := value.(int); ok {
		return groupThousands(number)
	}
	return fmt.Sprint(value)
}

// groupThousands formats 1234567 as 1.234.567, the Indonesian convention.
func groupThousands(number int) string {
	digits := strconv.Itoa(number)
	sign := ""
	if number < 0 {
		sign, digits = "-", digits[1:]
	}
	var groups []string
	for len(digits) > 3 {
		groups = append([]string{digits[len(digits)-3:]}, groups...)
		digits = digits[:len(digits)-3]
	}
	return sign + strings.Join(append([]string{digits}, groups...), ".")
}

// fitText shortens text that is wider than its column. The text is already
// encoded with one byte per character.
func fitText(pdf *fpdf.Fpdf, text string, width float64) string {
	if pdf.GetStringWidth(text) <= width {
		return text
	}
	for len(text) > 0 && pdf.GetStringWidth(text+"...") > width {
		text = text[:len(text)-1]
	}
	return text + "..."
}

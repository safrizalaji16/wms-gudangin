package report

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

const excelSheet = "Laporan"

func Excel(table Table) (content []byte, err error) {
	file := excelize.NewFile()
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	if err := file.SetSheetName("Sheet1", excelSheet); err != nil {
		return nil, err
	}

	titleStyle, err := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	if err != nil {
		return nil, err
	}
	headerStyle, err := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1E3A5F"}},
	})
	if err != nil {
		return nil, err
	}
	numberStyle, err := file.NewStyle(&excelize.Style{NumFmt: 3}) // #,##0
	if err != nil {
		return nil, err
	}

	writer, err := file.NewStreamWriter(excelSheet)
	if err != nil {
		return nil, err
	}
	for index, column := range table.Columns {
		if err := writer.SetColWidth(index+1, index+1, column.Width); err != nil {
			return nil, err
		}
	}

	headerRow := len(table.Notes) + 3
	err = writer.SetPanes(&excelize.Panes{
		Freeze:      true,
		YSplit:      headerRow,
		TopLeftCell: fmt.Sprintf("A%d", headerRow+1),
		ActivePane:  "bottomLeft",
	})
	if err != nil {
		return nil, err
	}
	if err := writer.SetRow("A1", []any{excelize.Cell{StyleID: titleStyle, Value: table.Title}}); err != nil {
		return nil, err
	}
	for index, note := range table.Notes {
		if err := writer.SetRow(fmt.Sprintf("A%d", index+2), []any{note}); err != nil {
			return nil, err
		}
	}
	header := make([]any, 0, len(table.Columns))
	for _, column := range table.Columns {
		header = append(header, excelize.Cell{StyleID: headerStyle, Value: column.Header})
	}
	if err := writer.SetRow(fmt.Sprintf("A%d", headerRow), header); err != nil {
		return nil, err
	}
	for index, row := range table.Rows {
		cells := make([]any, 0, len(row))
		for _, value := range row {
			if number, ok := value.(int); ok {
				cells = append(cells, excelize.Cell{StyleID: numberStyle, Value: number})
				continue
			}
			cells = append(cells, value)
		}
		if err := writer.SetRow(fmt.Sprintf("A%d", headerRow+index+1), cells); err != nil {
			return nil, err
		}
	}
	if err := writer.Flush(); err != nil {
		return nil, err
	}

	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

package dto

const (
	ReportFormatExcel = "xlsx"
	ReportFormatPDF   = "pdf"
)

type ReportFile struct {
	Name        string
	ContentType string
	Content     []byte
}

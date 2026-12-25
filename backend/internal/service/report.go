package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/report"
	"backend/internal/util"
	"context"
	"database/sql"
	"time"
)

const (
	maxReportRows    = 10000
	reportDateLayout = "02/01/2006 15:04"
)

var stockStatusLabels = map[string]string{
	domain.StockStatusEmpty: "Habis",
	domain.StockStatusLow:   "Menipis",
	domain.StockStatusSafe:  "Aman",
}

var mutationSourceLabels = map[string]string{
	domain.MutationInbound:         "Barang masuk",
	domain.MutationOutbound:        "Barang keluar",
	domain.MutationInboundCancel:   "Batal barang masuk",
	domain.MutationOutboundCancel:  "Batal barang keluar",
	domain.MutationStockAdjustment: "Penyesuaian stok",
	domain.MutationStockOpname:     "Stok opname",
}

type reportService struct {
	stockRepo     domain.StockRepository
	productRepo   domain.ProductRepository
	warehouseRepo domain.WarehouseRepository
	location      *time.Location
}

func NewReport(stockRepo domain.StockRepository, productRepo domain.ProductRepository, warehouseRepo domain.WarehouseRepository, location *time.Location) domain.ReportService {
	return &reportService{stockRepo: stockRepo, productRepo: productRepo, warehouseRepo: warehouseRepo, location: location}
}

func (s reportService) Stock(ctx context.Context, filter dto.StockFilter, format string) (dto.ReportFile, error) {
	scope, err := s.describeScope(ctx, filter.ProductID, filter.WarehouseID)
	if err != nil {
		return dto.ReportFile{}, err
	}
	filter.Page, filter.Limit = 1, maxReportRows
	items, total, err := s.stockRepo.GetStock(ctx, filter)
	if err != nil {
		return dto.ReportFile{}, err
	}
	if err := checkReportSize(total); err != nil {
		return dto.ReportFile{}, err
	}

	table := report.Table{
		Title: "Laporan Stok",
		Notes: append(scope, s.printedAt()),
		Columns: []report.Column{
			{Header: "SKU", Width: 18},
			{Header: "Produk", Width: 40},
			{Header: "Gudang", Width: 28},
			{Header: "Dus", Width: 11, Numeric: true},
			{Header: "Pcs", Width: 11, Numeric: true},
			{Header: "Total pcs", Width: 14, Numeric: true},
			{Header: "Stok minimum", Width: 16, Numeric: true},
			{Header: "Status", Width: 12},
		},
	}
	if filter.Search != "" {
		table.Notes = append(table.Notes, "Pencarian: "+filter.Search)
	}
	for _, item := range withStockStatus(items) {
		warehouseName := item.WarehouseName
		if warehouseName == "" {
			warehouseName = "Semua gudang"
		}
		table.Rows = append(table.Rows, []any{
			item.ProductSKU, item.ProductName, warehouseName, item.QtyDus, item.QtyPcs, item.TotalPcs, item.MinStockPcs,
			stockStatusLabels[item.StockStatus],
		})
	}
	return s.render(table, "laporan-stok", format)
}

func (s reportService) StockMutations(ctx context.Context, filter dto.StockMutationFilter, format string) (dto.ReportFile, error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.ReportFile{}, err
	}
	scope, err := s.describeScope(ctx, filter.ProductID, filter.WarehouseID)
	if err != nil {
		return dto.ReportFile{}, err
	}
	filter.Page, filter.Limit = 1, maxReportRows
	items, total, err := s.stockRepo.GetMutation(ctx, filter)
	if err != nil {
		return dto.ReportFile{}, err
	}
	if err := checkReportSize(total); err != nil {
		return dto.ReportFile{}, err
	}

	table := report.Table{
		Title: "Laporan Mutasi Stok",
		Notes: append(scope, describePeriod(filter.StartDate, filter.EndDate), s.printedAt()),
		Columns: []report.Column{
			{Header: "Waktu", Width: 18},
			{Header: "No. referensi", Width: 24},
			{Header: "Jenis", Width: 20},
			{Header: "Gudang", Width: 26},
			{Header: "SKU", Width: 16},
			{Header: "Produk", Width: 36},
			{Header: "Masuk", Width: 12, Numeric: true},
			{Header: "Keluar", Width: 12, Numeric: true},
			{Header: "Saldo akhir", Width: 14, Numeric: true},
		},
	}
	if filter.Source != "" {
		table.Notes = append(table.Notes, "Jenis: "+mutationSourceLabel(filter.Source))
	}
	for _, item := range items {
		table.Rows = append(table.Rows, []any{
			s.formatTime(item.CreatedAt), item.TrxNo, mutationSourceLabel(item.TrxType), item.WarehouseName, item.ProductSKU, item.ProductName,
			max(item.TotalPcs, 0), max(-item.TotalPcs, 0), item.BalanceAfterPcs,
		})
	}
	return s.render(table, "laporan-mutasi-stok", format)
}

func (s reportService) describeScope(ctx context.Context, productID string, warehouseID string) ([]string, error) {
	notes := []string{"Gudang: semua gudang"}
	if warehouseID != "" {
		warehouse, err := findWarehouse(ctx, s.warehouseRepo, warehouseID)
		if err != nil {
			return nil, err
		}
		notes[0] = "Gudang: " + warehouse.WarehouseName
	}
	if productID != "" {
		products, err := findProducts(ctx, s.productRepo, []string{productID})
		if err != nil {
			return nil, err
		}
		notes = append(notes, "Produk: "+productLabel(products[productID].SKU, products[productID].ProductName))
	}
	return notes, nil
}

func (s reportService) render(table report.Table, name string, format string) (dto.ReportFile, error) {
	file := dto.ReportFile{Name: name + "-" + time.Now().In(s.location).Format("20060102-1504") + "." + format}
	var err error
	switch format {
	case dto.ReportFormatExcel:
		file.ContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		file.Content, err = report.Excel(table)
	case dto.ReportFormatPDF:
		file.ContentType = "application/pdf"
		file.Content, err = report.PDF(table)
	default:
		err = util.Invalid("Format laporan harus %s atau %s", dto.ReportFormatExcel, dto.ReportFormatPDF)
	}
	if err != nil {
		return dto.ReportFile{}, err
	}
	return file, nil
}

func (s reportService) printedAt() string {
	return "Dicetak: " + time.Now().In(s.location).Format(reportDateLayout)
}

func (s reportService) formatTime(value dto.Timestamp) string {
	if !sql.NullTime(value).Valid {
		return "-"
	}
	return value.Time.In(s.location).Format(reportDateLayout)
}

func checkReportSize(total int) error {
	if total > maxReportRows {
		return util.Invalid("Laporan berisi %d baris, melebihi batas %d. Persempit filternya", total, maxReportRows)
	}
	return nil
}

func describePeriod(startDate string, endDate string) string {
	switch {
	case startDate == "" && endDate == "":
		return "Periode: semua tanggal"
	case startDate == "":
		return "Periode: s.d. " + endDate
	case endDate == "":
		return "Periode: mulai " + startDate
	default:
		return "Periode: " + startDate + " s.d. " + endDate
	}
}

func mutationSourceLabel(source string) string {
	if label, ok := mutationSourceLabels[source]; ok {
		return label
	}
	return source
}

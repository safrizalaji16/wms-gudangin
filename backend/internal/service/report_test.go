package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func newReportTest(repo *fakeStockRepository) domain.ReportService {
	return NewReport(repo, fakeProductRepository{twoProducts}, fakeWarehouseRepository{oneWarehouse}, time.FixedZone("WIB", 7*60*60))
}

func excelRows(t *testing.T, file dto.ReportFile) [][]string {
	t.Helper()
	workbook, err := excelize.OpenReader(bytes.NewReader(file.Content))
	if err != nil {
		t.Fatalf("not a readable workbook: %v", err)
	}
	defer workbook.Close()
	rows, err := workbook.GetRows("Laporan")
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestStockMutationReportExcel(t *testing.T) {
	createdAt := dto.Timestamp(sql.NullTime{Valid: true, Time: time.Date(2026, 6, 22, 20, 30, 0, 0, time.UTC)})
	repo := &fakeStockRepository{mutationTotal: 2, mutationRows: []dto.StockMutationData{
		{TrxType: domain.MutationInbound, TrxNo: "IN-1", ProductSKU: "A-1", ProductName: "=1+1", WarehouseName: "Gudang Utama", TotalPcs: 1500, BalanceAfterPcs: 1500, CreatedAt: createdAt},
		{TrxType: domain.MutationOutbound, TrxNo: "OUT-1", ProductSKU: "A-1", ProductName: "Air", WarehouseName: "Gudang Utama", TotalPcs: -20, BalanceAfterPcs: 1480, CreatedAt: createdAt},
	}}
	file, err := newReportTest(repo).StockMutations(context.Background(), dto.StockMutationFilter{WarehouseID: "warehouse-1", StartDate: "2026-06-01"}, dto.ReportFormatExcel)
	if err != nil {
		t.Fatalf("StockMutations returned error: %v", err)
	}
	if !strings.HasSuffix(file.Name, ".xlsx") {
		t.Fatalf("unexpected file name %q", file.Name)
	}
	rows := excelRows(t, file)
	if rows[0][0] != "Laporan Mutasi Stok" || rows[1][0] != "Gudang: Gudang Utama" || rows[2][0] != "Periode: mulai 2026-06-01" {
		t.Fatalf("unexpected heading: %v", rows[:3])
	}
	// 20:30 UTC is already the next day in Jakarta. Text that looks like a
	// formula must stay text.
	want := [][]string{
		{"23/06/2026 03:30", "IN-1", "Barang masuk", "Gudang Utama", "A-1", "=1+1", "1,500", "0", "1,500"},
		{"23/06/2026 03:30", "OUT-1", "Barang keluar", "Gudang Utama", "A-1", "Air", "0", "20", "1,480"},
	}
	got := rows[len(rows)-2:]
	for index := range want {
		if !slices.Equal(got[index], want[index]) {
			t.Errorf("row %d: got %v, want %v", index, got[index], want[index])
		}
	}
}

func TestStockReportPDFSpansPages(t *testing.T) {
	repo := &fakeStockRepository{}
	for range 120 {
		repo.stockRows = append(repo.stockRows, dto.StockData{ProductSKU: "A-1", ProductName: strings.Repeat("Produk dengan nama panjang ", 5), TotalPcs: 1234567})
	}
	file, err := newReportTest(repo).Stock(context.Background(), dto.StockFilter{}, dto.ReportFormatPDF)
	if err != nil {
		t.Fatalf("Stock returned error: %v", err)
	}
	if !bytes.HasPrefix(file.Content, []byte("%PDF-")) || file.ContentType != "application/pdf" {
		t.Fatal("expected a PDF file")
	}
	if pages := bytes.Count(file.Content, []byte("/Type /Page\n")); pages < 2 {
		t.Fatalf("120 rows must span several pages, got %d", pages)
	}
}

func TestReportRejectsUnknownFormatAndOversizedData(t *testing.T) {
	if _, err := newReportTest(&fakeStockRepository{}).Stock(context.Background(), dto.StockFilter{}, "csv"); !errors.Is(err, util.ErrInvalid) {
		t.Errorf("unknown format: expected invalid, got %v", err)
	}
	tooMany := newReportTest(&fakeStockRepository{mutationTotal: maxReportRows + 1})
	if _, err := tooMany.StockMutations(context.Background(), dto.StockMutationFilter{}, dto.ReportFormatExcel); !errors.Is(err, util.ErrInvalid) {
		t.Errorf("oversized report must be refused, not truncated, got %v", err)
	}
	if _, err := newReportTest(&fakeStockRepository{}).Stock(context.Background(), dto.StockFilter{WarehouseID: "unknown"}, dto.ReportFormatPDF); !errors.Is(err, util.ErrNotFound) {
		t.Errorf("unknown warehouse: expected not found, got %v", err)
	}
}

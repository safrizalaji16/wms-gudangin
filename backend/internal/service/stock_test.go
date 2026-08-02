package service

import (
	"backend/dto"
	"context"
	"testing"
)

func TestStockMutationsPaginated(t *testing.T) {
	repo := &fakeStockRepository{
		mutationRows: []dto.StockMutationData{
			{
				TrxType:       "inbound",
				TrxNo:         "IN-001",
				ReferenceID:   "trx-1",
				ProductID:     "product-1",
				ProductSKU:    "SKU-001",
				ProductName:   "Produk A",
				WarehouseID:   "warehouse-1",
				WarehouseName: "Gudang Utama",
				TotalPcs:      12,
			},
		},
		mutationTotal: 25,
	}
	svc := NewStockService(repo)

	res, err := svc.Mutations(context.Background(), dto.StockMutationFilter{
		ProductID:   "product-1",
		WarehouseID: "warehouse-1",
		StartDate:   "2026-01-01",
		EndDate:     "2026-01-31",
		Page:        2,
		Limit:       10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Total != 25 || res.Page != 2 || res.Limit != 10 || res.TotalPages != 3 {
		t.Fatalf("unexpected pagination response: %+v", res)
	}
	if repo.mutationFilter.ProductID != "product-1" || repo.mutationFilter.WarehouseID != "warehouse-1" {
		t.Fatalf("expected filters passed to repository, got %+v", repo.mutationFilter)
	}
	if repo.mutationFilter.StartDate != "2026-01-01" || repo.mutationFilter.EndDate != "2026-01-31" {
		t.Fatalf("expected date filters passed to repository, got %+v", repo.mutationFilter)
	}
	if repo.mutationFilter.Page != 2 || repo.mutationFilter.Limit != 10 {
		t.Fatalf("expected pagination passed to repository, got %+v", repo.mutationFilter)
	}
	if len(res.Items) != 1 || res.Items[0].ProductSKU != "SKU-001" || res.Items[0].WarehouseName != "Gudang Utama" {
		t.Fatalf("expected display fields preserved, got %+v", res.Items)
	}
}

func TestStockMutationsEmptyPagination(t *testing.T) {
	repo := &fakeStockRepository{}
	svc := NewStockService(repo)

	res, err := svc.Mutations(context.Background(), dto.StockMutationFilter{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Total != 0 || res.TotalPages != 0 || len(res.Items) != 0 {
		t.Fatalf("unexpected empty pagination response: %+v", res)
	}
}

func TestStockMutationsNormalizesInvalidPagination(t *testing.T) {
	repo := &fakeStockRepository{mutationTotal: 250}
	svc := NewStockService(repo)

	res, err := svc.Mutations(context.Background(), dto.StockMutationFilter{Page: -4, Limit: 500})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.mutationFilter.Page != 1 || repo.mutationFilter.Limit != maxStockMutationLimit {
		t.Fatalf("expected invalid pagination normalized, got %+v", repo.mutationFilter)
	}
	if res.Page != 1 || res.Limit != maxStockMutationLimit || res.TotalPages != 3 {
		t.Fatalf("unexpected normalized pagination response: %+v", res)
	}
}

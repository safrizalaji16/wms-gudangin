package service

import (
	"backend/domain"
	"backend/internal/util"
	"context"
	"strings"
	"time"
)

func requireText(value string, label string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", util.Invalid("%s wajib diisi", label)
	}
	return trimmed, nil
}

func validateDateRange(startDate string, endDate string) error {
	for _, value := range []string{startDate, endDate} {
		if value == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			return util.Invalid("Tanggal harus berformat yyyy-mm-dd")
		}
	}
	// ISO dates compare correctly as text.
	if startDate != "" && endDate != "" && startDate > endDate {
		return util.Invalid("Tanggal mulai tidak boleh setelah tanggal akhir")
	}
	return nil
}

func findWarehouse(ctx context.Context, repo domain.WarehouseRepository, id string) (domain.Warehouse, error) {
	warehouse, err := repo.GetByID(ctx, id)
	if err != nil {
		return domain.Warehouse{}, err
	}
	if warehouse.WarehousePK == "" {
		return domain.Warehouse{}, util.NotFound("Gudang tidak ditemukan")
	}
	return warehouse, nil
}

// findProducts loads all products in one query and fails if any is missing.
func findProducts(ctx context.Context, repo domain.ProductRepository, ids []string) (map[string]domain.Product, error) {
	products, err := repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]domain.Product, len(products))
	for _, product := range products {
		byID[product.ProductPK] = product
	}
	for _, id := range ids {
		if _, ok := byID[id]; !ok {
			return nil, util.NotFound("Produk tidak ditemukan")
		}
	}
	return byID, nil
}

func productLabel(sku string, name string) string {
	return strings.TrimSpace(sku + " " + name)
}

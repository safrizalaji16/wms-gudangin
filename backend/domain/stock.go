package domain

import (
	"backend/dto"
	"context"
)

type StockRepository interface {
	GetGlobalStock(ctx context.Context) ([]dto.StockData, error)
	GetStockByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error)
}

type StockService interface {
	Global(ctx context.Context) ([]dto.StockData, error)
	ByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error)
}

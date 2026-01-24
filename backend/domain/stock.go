package domain

import (
	"backend/dto"
	"context"
)

type StockRepository interface {
	GetGlobalStock(ctx context.Context) ([]dto.StockData, error)
	GetStockByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error)
	GetStockByProduct(ctx context.Context, productID string) ([]dto.StockData, error)
	GetMutation(ctx context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, error)
}

type StockService interface {
	Global(ctx context.Context) ([]dto.StockData, error)
	ByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error)
	ByProduct(ctx context.Context, productID string) ([]dto.StockData, error)
	Mutation(ctx context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, error)
}

package service

import (
	"backend/domain"
	"backend/dto"
	"context"
)

type stockService struct {
	repo domain.StockRepository
}

func NewStockService(repo domain.StockRepository) domain.StockService {
	return &stockService{repo: repo}
}

func (s stockService) Global(ctx context.Context) ([]dto.StockData, error) {
	return s.repo.GetGlobalStock(ctx)
}

func (s stockService) ByWarehouse(ctx context.Context, warehouseID string) ([]dto.StockData, error) {
	return s.repo.GetStockByWarehouse(ctx, warehouseID)
}

func (s stockService) ByProduct(ctx context.Context, productID string) ([]dto.StockData, error) {
	return s.repo.GetStockByProduct(ctx, productID)
}

func (s stockService) Mutation(ctx context.Context, f dto.StockMutationFilter) ([]dto.StockMutationData, error) {
	return s.repo.GetMutation(ctx, f)
}

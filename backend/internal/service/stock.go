package service

import (
	"backend/domain"
	"backend/dto"
	"context"
)

const maxStockMutationLimit = 100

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

func (s stockService) Mutations(ctx context.Context, filter dto.StockMutationFilter) (dto.PaginatedResponse[dto.StockMutationData], error) {
	filter = normalizeStockMutationFilter(filter)
	items, total, err := s.repo.GetMutation(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.StockMutationData]{}, err
	}
	return dto.NewPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func normalizeStockMutationFilter(filter dto.StockMutationFilter) dto.StockMutationFilter {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	}
	if filter.Limit > maxStockMutationLimit {
		filter.Limit = maxStockMutationLimit
	}
	return filter
}

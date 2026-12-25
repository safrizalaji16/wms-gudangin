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

func (s stockService) Index(ctx context.Context, filter dto.StockFilter) ([]dto.StockData, dto.PaginationMeta, error) {
	items, total, err := s.repo.GetStock(ctx, filter)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}
	return withStockStatus(items), dto.PaginationMeta{Page: filter.Page, Limit: filter.Limit, Total: total}, nil
}

func withStockStatus(items []dto.StockData) []dto.StockData {
	for index := range items {
		items[index].StockStatus = stockStatus(items[index].TotalPcs, items[index].MinStockPcs)
	}
	return items
}

func (s stockService) Mutations(ctx context.Context, filter dto.StockMutationFilter) (dto.PaginatedResponse[dto.StockMutationData], error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.PaginatedResponse[dto.StockMutationData]{}, err
	}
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

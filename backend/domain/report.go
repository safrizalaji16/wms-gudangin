package domain

import (
	"backend/dto"
	"context"
)

type ReportService interface {
	Stock(ctx context.Context, filter dto.StockFilter, format string) (dto.ReportFile, error)
	StockMutations(ctx context.Context, filter dto.StockMutationFilter, format string) (dto.ReportFile, error)
}

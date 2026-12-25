package domain

import (
	"backend/dto"
	"context"
)

type DashboardRepository interface {
	GetTotals(ctx context.Context) (dto.DashboardTotals, error)
	GetLowStock(ctx context.Context, limit int) ([]dto.LowStockData, error)
	GetDailyMovement(ctx context.Context, days int) ([]dto.StockMovementData, error)
}

type DashboardService interface {
	Summary(ctx context.Context) (dto.DashboardData, error)
}

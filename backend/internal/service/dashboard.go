package service

import (
	"backend/domain"
	"backend/dto"
	"context"
)

const (
	dashboardMovementDays = 14
	dashboardListSize     = 5
)

type dashboardService struct {
	dashboardRepo domain.DashboardRepository
	inboundRepo   domain.InboundRepository
	outboundRepo  domain.OutboundRepository
}

func NewDashboard(dashboardRepo domain.DashboardRepository, inboundRepo domain.InboundRepository, outboundRepo domain.OutboundRepository) domain.DashboardService {
	return &dashboardService{dashboardRepo: dashboardRepo, inboundRepo: inboundRepo, outboundRepo: outboundRepo}
}

func (s dashboardService) Summary(ctx context.Context) (dto.DashboardData, error) {
	totals, err := s.dashboardRepo.GetTotals(ctx)
	if err != nil {
		return dto.DashboardData{}, err
	}
	lowStock, err := s.dashboardRepo.GetLowStock(ctx, dashboardListSize)
	if err != nil {
		return dto.DashboardData{}, err
	}
	movement, err := s.dashboardRepo.GetDailyMovement(ctx, dashboardMovementDays)
	if err != nil {
		return dto.DashboardData{}, err
	}
	latest := dto.TransactionFilter{ListRequest: dto.ListRequest{
		Page: 1, Limit: dashboardListSize, SortBy: "createdAt", SortDir: dto.SortDescending,
	}}
	inbound, _, err := s.inboundRepo.GetPaginatedHeader(ctx, latest)
	if err != nil {
		return dto.DashboardData{}, err
	}
	outbound, _, err := s.outboundRepo.GetPaginatedHeader(ctx, latest)
	if err != nil {
		return dto.DashboardData{}, err
	}

	result := dto.DashboardData{
		Totals:         totals,
		LowStock:       append([]dto.LowStockData{}, lowStock...),
		Movement:       append([]dto.StockMovementData{}, movement...),
		MovementDays:   dashboardMovementDays,
		RecentInbound:  make([]dto.InboundHeaderData, 0, len(inbound)),
		RecentOutbound: make([]dto.OutboundHeaderData, 0, len(outbound)),
	}
	for _, header := range inbound {
		result.RecentInbound = append(result.RecentInbound, mapInboundHeader(header, nil))
	}
	for _, header := range outbound {
		result.RecentOutbound = append(result.RecentOutbound, mapOutboundHeader(header, nil))
	}
	return result, nil
}

package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type outboundService struct {
	outboundRepo  domain.OutboundRepository
	stockRepo     domain.StockRepository
	productRepo   domain.ProductRepository
	warehouseRepo domain.WarehouseRepository
	customerRepo  domain.CustomerRepository
	auditService  domain.AuditService
}

func NewOutboundService(
	outboundRepo domain.OutboundRepository,
	stockRepo domain.StockRepository,
	productRepo domain.ProductRepository,
	warehouseRepo domain.WarehouseRepository,
	customerRepo domain.CustomerRepository,
	auditService domain.AuditService,
) domain.OutboundService {
	return &outboundService{
		outboundRepo:  outboundRepo,
		stockRepo:     stockRepo,
		productRepo:   productRepo,
		warehouseRepo: warehouseRepo,
		customerRepo:  customerRepo,
		auditService:  auditService,
	}
}

func (s outboundService) Index(ctx context.Context, filter dto.TransactionFilter) (dto.PaginatedResponse[dto.OutboundHeaderData], error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.PaginatedResponse[dto.OutboundHeaderData]{}, err
	}
	headers, total, err := s.outboundRepo.GetPaginatedHeader(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.OutboundHeaderData]{}, err
	}
	headerIDs := make([]string, 0, len(headers))
	for _, header := range headers {
		headerIDs = append(headerIDs, header.TrxOutPK)
	}
	details, err := s.outboundRepo.GetDetailsByHeaderIDs(ctx, headerIDs)
	if err != nil {
		return dto.PaginatedResponse[dto.OutboundHeaderData]{}, err
	}
	detailsByHeader := make(map[string][]domain.OutboundDetail, len(headers))
	for _, detail := range details {
		detailsByHeader[detail.TrxOutIDF] = append(detailsByHeader[detail.TrxOutIDF], detail)
	}

	result := make([]dto.OutboundHeaderData, 0, len(headers))
	for _, header := range headers {
		result = append(result, mapOutboundHeader(header, detailsByHeader[header.TrxOutPK]))
	}
	return dto.NewPaginatedResponse(result, filter.Page, filter.Limit, total), nil
}

func (s outboundService) Show(ctx context.Context, id string) (dto.OutboundHeaderData, error) {
	header, details, err := s.find(ctx, id)
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}
	return mapOutboundHeader(header, details), nil
}

func (s outboundService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateOutboundRequest) (dto.OutboundHeaderData, error) {
	header, err := s.buildHeader(ctx, req)
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}
	details, err := s.buildDetails(ctx, header, req.Details)
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}

	err = inTransaction(ctx, s.stockRepo, func(tx domain.Transaction) error {
		if err := s.outboundRepo.CreateHeader(ctx, tx, &header); err != nil {
			return err
		}
		for index := range details {
			if err := s.outboundRepo.CreateDetail(ctx, tx, &details[index]); err != nil {
				return err
			}
		}
		if _, err := applyStockChanges(ctx, tx, s.stockRepo, stockDocument{
			Source:      domain.MutationOutbound,
			ID:          header.TrxOutPK,
			Number:      header.TrxOutNo,
			WarehouseID: header.WhsID,
			At:          header.CreatedAt.Time,
		}, outboundStockChanges(details, -1)); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "outbound", header.TrxOutPK, "Membuat barang keluar "+header.TrxOutNo)
	})
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}
	return mapOutboundHeader(header, details), nil
}

func (s outboundService) Cancel(ctx context.Context, auth domain.AuthUser, req dto.CancelTransactionRequest) error {
	header, details, err := s.find(ctx, req.ID)
	if err != nil {
		return err
	}
	if header.Status == domain.TrxStatusCancelled {
		return util.Conflict("Transaksi sudah dibatalkan")
	}
	reason, err := requireText(req.Reason, "Alasan pembatalan")
	if err != nil {
		return err
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	header.Status = domain.TrxStatusCancelled
	header.CancelledAt = now
	header.CancelledBy = nullableString(auth.UserID)
	header.CancellationReason = reason
	header.UpdatedAt = now

	return inTransaction(ctx, s.stockRepo, func(tx domain.Transaction) error {
		// The status update comes first: it locks the header, so a concurrent
		// cancellation fails before it touches stock.
		if err := s.outboundRepo.UpdateHeaderStatus(ctx, tx, &header); err != nil {
			return err
		}
		if _, err := applyStockChanges(ctx, tx, s.stockRepo, stockDocument{
			Source:      domain.MutationOutboundCancel,
			ID:          header.TrxOutPK,
			Number:      header.TrxOutNo,
			WarehouseID: header.WhsID,
			At:          now.Time,
		}, outboundStockChanges(details, 1)); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCancel, "outbound", header.TrxOutPK, "Membatalkan barang keluar "+header.TrxOutNo+": "+reason)
	})
}

func (s outboundService) find(ctx context.Context, id string) (domain.OutboundHeader, []domain.OutboundDetail, error) {
	header, err := s.outboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return domain.OutboundHeader{}, nil, err
	}
	if header.TrxOutPK == "" {
		return domain.OutboundHeader{}, nil, util.NotFound("Transaksi barang keluar tidak ditemukan")
	}
	details, err := s.outboundRepo.GetDetailsByHeaderID(ctx, id)
	return header, details, err
}

func (s outboundService) buildHeader(ctx context.Context, req dto.CreateOutboundRequest) (domain.OutboundHeader, error) {
	number, err := requireText(req.TrxOutNo, "Nomor barang keluar")
	if err != nil {
		return domain.OutboundHeader{}, err
	}
	transactionDate, err := parseTransactionDate(req.TrxOutDate)
	if err != nil {
		return domain.OutboundHeader{}, err
	}
	warehouse, err := findWarehouse(ctx, s.warehouseRepo, req.WhsID)
	if err != nil {
		return domain.OutboundHeader{}, err
	}
	customer, err := s.customerRepo.GetByID(ctx, req.TrxOutSupplID)
	if err != nil {
		return domain.OutboundHeader{}, err
	}
	if customer.CustomerPK == "" {
		return domain.OutboundHeader{}, util.NotFound("Pelanggan tidak ditemukan")
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	return domain.OutboundHeader{
		TrxOutPK:      uuid.NewString(),
		TrxOutNo:      number,
		WhsID:         warehouse.WarehousePK,
		WarehouseName: warehouse.WarehouseName,
		TrxOutDate:    sql.NullTime{Valid: true, Time: transactionDate},
		TrxOutSupplID: customer.CustomerPK,
		CustomerName:  customer.CustomerName,
		TrxOutNotes:   req.TrxOutNotes,
		Status:        domain.TrxStatusActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (s outboundService) buildDetails(ctx context.Context, header domain.OutboundHeader, items []dto.CreateOutboundDetailRequest) ([]domain.OutboundDetail, error) {
	if len(items) == 0 {
		return nil, util.Invalid("Transaksi harus memiliki minimal satu item")
	}
	productIDs := make([]string, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.TrxOutDProductID)
	}
	products, err := findProducts(ctx, s.productRepo, productIDs)
	if err != nil {
		return nil, err
	}

	details := make([]domain.OutboundDetail, 0, len(items))
	for _, item := range items {
		product := products[item.TrxOutDProductID]
		totalPCS, err := calculateTotalPCS(item.TrxOutDQtyDus, item.TrxOutDQtyPcs, product.PcsPerDus)
		if err != nil {
			return nil, err
		}
		details = append(details, domain.OutboundDetail{
			TrxOutDPK:        uuid.NewString(),
			TrxOutIDF:        header.TrxOutPK,
			TrxOutDProductID: product.ProductPK,
			ProductSKU:       product.SKU,
			ProductName:      product.ProductName,
			PcsPerDus:        product.PcsPerDus,
			TrxOutDQtyDus:    item.TrxOutDQtyDus,
			TrxOutDQtyPcs:    item.TrxOutDQtyPcs,
			TotalPcs:         totalPCS,
			CreatedAt:        header.CreatedAt,
			UpdatedAt:        header.UpdatedAt,
		})
	}
	return details, nil
}

func outboundStockChanges(details []domain.OutboundDetail, direction int) []stockChange {
	changes := make([]stockChange, 0, len(details))
	for _, detail := range details {
		changes = append(changes, stockChange{
			ProductID:    detail.TrxOutDProductID,
			ProductLabel: productLabel(detail.ProductSKU, detail.ProductName),
			DeltaPcs:     direction * detail.TotalPcs,
		})
	}
	return changes
}

func mapOutboundHeader(header domain.OutboundHeader, details []domain.OutboundDetail) dto.OutboundHeaderData {
	detailData := make([]dto.OutboundDetailData, 0, len(details))
	for _, detail := range details {
		detailData = append(detailData, dto.OutboundDetailData{
			TrxOutDPK:        detail.TrxOutDPK,
			TrxOutIDF:        detail.TrxOutIDF,
			TrxOutDProductID: detail.TrxOutDProductID,
			ProductSKU:       detail.ProductSKU,
			ProductName:      detail.ProductName,
			PcsPerDus:        detail.PcsPerDus,
			TrxOutDQtyDus:    detail.TrxOutDQtyDus,
			TrxOutDQtyPcs:    detail.TrxOutDQtyPcs,
			TotalPcs:         detail.TotalPcs,
			CreatedAt:        dto.Timestamp(detail.CreatedAt),
			UpdatedAt:        dto.Timestamp(detail.UpdatedAt),
		})
	}
	return dto.OutboundHeaderData{
		TrxOutPK:           header.TrxOutPK,
		TrxOutNo:           header.TrxOutNo,
		WhsID:              header.WhsID,
		WarehouseName:      header.WarehouseName,
		TrxOutDate:         dto.Date(header.TrxOutDate),
		TrxOutSupplID:      header.TrxOutSupplID,
		CustomerName:       header.CustomerName,
		TrxOutNotes:        header.TrxOutNotes,
		Status:             header.Status,
		CancellationReason: header.CancellationReason,
		CancelledAt:        dto.Timestamp(header.CancelledAt),
		CreatedAt:          dto.Timestamp(header.CreatedAt),
		UpdatedAt:          dto.Timestamp(header.UpdatedAt),
		Details:            detailData,
	}
}

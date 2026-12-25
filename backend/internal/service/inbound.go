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

type inboundService struct {
	inboundRepo   domain.InboundRepository
	stockRepo     domain.StockRepository
	productRepo   domain.ProductRepository
	warehouseRepo domain.WarehouseRepository
	supplierRepo  domain.SupplierRepository
	auditService  domain.AuditService
}

func NewInboundService(
	inboundRepo domain.InboundRepository,
	stockRepo domain.StockRepository,
	productRepo domain.ProductRepository,
	warehouseRepo domain.WarehouseRepository,
	supplierRepo domain.SupplierRepository,
	auditService domain.AuditService,
) domain.InboundService {
	return &inboundService{
		inboundRepo:   inboundRepo,
		stockRepo:     stockRepo,
		productRepo:   productRepo,
		warehouseRepo: warehouseRepo,
		supplierRepo:  supplierRepo,
		auditService:  auditService,
	}
}

func (s inboundService) Index(ctx context.Context, filter dto.TransactionFilter) (dto.PaginatedResponse[dto.InboundHeaderData], error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.PaginatedResponse[dto.InboundHeaderData]{}, err
	}
	headers, total, err := s.inboundRepo.GetPaginatedHeader(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.InboundHeaderData]{}, err
	}
	headerIDs := make([]string, 0, len(headers))
	for _, header := range headers {
		headerIDs = append(headerIDs, header.TrxInPK)
	}
	details, err := s.inboundRepo.GetDetailsByHeaderIDs(ctx, headerIDs)
	if err != nil {
		return dto.PaginatedResponse[dto.InboundHeaderData]{}, err
	}
	detailsByHeader := make(map[string][]domain.InboundDetail, len(headers))
	for _, detail := range details {
		detailsByHeader[detail.TrxInIDF] = append(detailsByHeader[detail.TrxInIDF], detail)
	}

	result := make([]dto.InboundHeaderData, 0, len(headers))
	for _, header := range headers {
		result = append(result, mapInboundHeader(header, detailsByHeader[header.TrxInPK]))
	}
	return dto.NewPaginatedResponse(result, filter.Page, filter.Limit, total), nil
}

func (s inboundService) Show(ctx context.Context, id string) (dto.InboundHeaderData, error) {
	header, details, err := s.find(ctx, id)
	if err != nil {
		return dto.InboundHeaderData{}, err
	}
	return mapInboundHeader(header, details), nil
}

func (s inboundService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateInboundRequest) (dto.InboundHeaderData, error) {
	header, err := s.buildHeader(ctx, req)
	if err != nil {
		return dto.InboundHeaderData{}, err
	}
	details, err := s.buildDetails(ctx, header, req.Details)
	if err != nil {
		return dto.InboundHeaderData{}, err
	}

	err = inTransaction(ctx, s.stockRepo, func(tx domain.Transaction) error {
		if err := s.inboundRepo.CreateHeader(ctx, tx, &header); err != nil {
			return err
		}
		for index := range details {
			if err := s.inboundRepo.CreateDetail(ctx, tx, &details[index]); err != nil {
				return err
			}
		}
		if _, err := applyStockChanges(ctx, tx, s.stockRepo, stockDocument{
			Source:      domain.MutationInbound,
			ID:          header.TrxInPK,
			Number:      header.TrxInNo,
			WarehouseID: header.WhsID,
			At:          header.CreatedAt.Time,
		}, inboundStockChanges(details, 1)); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "inbound", header.TrxInPK, "Membuat barang masuk "+header.TrxInNo)
	})
	if err != nil {
		return dto.InboundHeaderData{}, err
	}
	return mapInboundHeader(header, details), nil
}

func (s inboundService) Cancel(ctx context.Context, auth domain.AuthUser, req dto.CancelTransactionRequest) error {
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
		if err := s.inboundRepo.UpdateHeaderStatus(ctx, tx, &header); err != nil {
			return err
		}
		if _, err := applyStockChanges(ctx, tx, s.stockRepo, stockDocument{
			Source:      domain.MutationInboundCancel,
			ID:          header.TrxInPK,
			Number:      header.TrxInNo,
			WarehouseID: header.WhsID,
			At:          now.Time,
		}, inboundStockChanges(details, -1)); err != nil {
			return err
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditCancel, "inbound", header.TrxInPK, "Membatalkan barang masuk "+header.TrxInNo+": "+reason)
	})
}

func (s inboundService) find(ctx context.Context, id string) (domain.InboundHeader, []domain.InboundDetail, error) {
	header, err := s.inboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return domain.InboundHeader{}, nil, err
	}
	if header.TrxInPK == "" {
		return domain.InboundHeader{}, nil, util.NotFound("Transaksi barang masuk tidak ditemukan")
	}
	details, err := s.inboundRepo.GetDetailsByHeaderID(ctx, id)
	return header, details, err
}

func (s inboundService) buildHeader(ctx context.Context, req dto.CreateInboundRequest) (domain.InboundHeader, error) {
	number, err := requireText(req.TrxInNo, "Nomor barang masuk")
	if err != nil {
		return domain.InboundHeader{}, err
	}
	transactionDate, err := parseTransactionDate(req.TrxInDate)
	if err != nil {
		return domain.InboundHeader{}, err
	}
	warehouse, err := findWarehouse(ctx, s.warehouseRepo, req.WhsID)
	if err != nil {
		return domain.InboundHeader{}, err
	}
	supplier, err := s.supplierRepo.GetByID(ctx, req.TrxInSupplID)
	if err != nil {
		return domain.InboundHeader{}, err
	}
	if supplier.SupplierPK == "" {
		return domain.InboundHeader{}, util.NotFound("Pemasok tidak ditemukan")
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	return domain.InboundHeader{
		TrxInPK:       uuid.NewString(),
		TrxInNo:       number,
		WhsID:         warehouse.WarehousePK,
		WarehouseName: warehouse.WarehouseName,
		TrxInDate:     sql.NullTime{Valid: true, Time: transactionDate},
		TrxInSupplID:  supplier.SupplierPK,
		SupplierName:  supplier.SupplierName,
		TrxInNotes:    req.TrxInNotes,
		Status:        domain.TrxStatusActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (s inboundService) buildDetails(ctx context.Context, header domain.InboundHeader, items []dto.CreateInboundDetailRequest) ([]domain.InboundDetail, error) {
	if len(items) == 0 {
		return nil, util.Invalid("Transaksi harus memiliki minimal satu item")
	}
	productIDs := make([]string, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.TrxInDProductID)
	}
	products, err := findProducts(ctx, s.productRepo, productIDs)
	if err != nil {
		return nil, err
	}

	details := make([]domain.InboundDetail, 0, len(items))
	for _, item := range items {
		product := products[item.TrxInDProductID]
		totalPCS, err := calculateTotalPCS(item.TrxInDQtyDus, item.TrxInDQtyPcs, product.PcsPerDus)
		if err != nil {
			return nil, err
		}
		details = append(details, domain.InboundDetail{
			TrxInDPK:        uuid.NewString(),
			TrxInIDF:        header.TrxInPK,
			TrxInDProductID: product.ProductPK,
			ProductSKU:      product.SKU,
			ProductName:     product.ProductName,
			PcsPerDus:       product.PcsPerDus,
			TrxInDQtyDus:    item.TrxInDQtyDus,
			TrxInDQtyPcs:    item.TrxInDQtyPcs,
			TotalPcs:        totalPCS,
			CreatedAt:       header.CreatedAt,
			UpdatedAt:       header.UpdatedAt,
		})
	}
	return details, nil
}

func inboundStockChanges(details []domain.InboundDetail, direction int) []stockChange {
	changes := make([]stockChange, 0, len(details))
	for _, detail := range details {
		changes = append(changes, stockChange{
			ProductID:    detail.TrxInDProductID,
			ProductLabel: productLabel(detail.ProductSKU, detail.ProductName),
			DeltaPcs:     direction * detail.TotalPcs,
		})
	}
	return changes
}

func mapInboundHeader(header domain.InboundHeader, details []domain.InboundDetail) dto.InboundHeaderData {
	detailData := make([]dto.InboundDetailData, 0, len(details))
	for _, detail := range details {
		detailData = append(detailData, dto.InboundDetailData{
			TrxInDPK:        detail.TrxInDPK,
			TrxInIDF:        detail.TrxInIDF,
			TrxInDProductID: detail.TrxInDProductID,
			ProductSKU:      detail.ProductSKU,
			ProductName:     detail.ProductName,
			PcsPerDus:       detail.PcsPerDus,
			TrxInDQtyDus:    detail.TrxInDQtyDus,
			TrxInDQtyPcs:    detail.TrxInDQtyPcs,
			TotalPcs:        detail.TotalPcs,
			CreatedAt:       dto.Timestamp(detail.CreatedAt),
			UpdatedAt:       dto.Timestamp(detail.UpdatedAt),
		})
	}
	return dto.InboundHeaderData{
		TrxInPK:            header.TrxInPK,
		TrxInNo:            header.TrxInNo,
		WhsID:              header.WhsID,
		WarehouseName:      header.WarehouseName,
		TrxInDate:          dto.Date(header.TrxInDate),
		TrxInSupplID:       header.TrxInSupplID,
		SupplierName:       header.SupplierName,
		TrxInNotes:         header.TrxInNotes,
		Status:             header.Status,
		CancellationReason: header.CancellationReason,
		CancelledAt:        dto.Timestamp(header.CancelledAt),
		CreatedAt:          dto.Timestamp(header.CreatedAt),
		UpdatedAt:          dto.Timestamp(header.UpdatedAt),
		Details:            detailData,
	}
}

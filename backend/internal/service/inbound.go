package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"errors"
	"fmt"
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

func (s inboundService) Index(ctx context.Context) ([]dto.InboundHeaderData, error) {
	headers, err := s.inboundRepo.GetAllHeader(ctx)
	if err != nil {
		return nil, err
	}
	var result []dto.InboundHeaderData
	for _, header := range headers {
		details, err := s.inboundRepo.GetDetailsByHeaderID(ctx, header.TrxInPK)
		if err != nil {
			return nil, err
		}
		result = append(result, mapInboundHeader(header, details))
	}
	return result, nil
}

func (s inboundService) IndexPaginated(ctx context.Context, filter dto.ListRequest) (dto.PaginatedResponse[dto.InboundHeaderData], error) {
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
	if id == "" {
		return dto.InboundHeaderData{}, errors.New("inbound id is required")
	}
	header, err := s.inboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return dto.InboundHeaderData{}, err
	}
	if header.TrxInPK == "" {
		return dto.InboundHeaderData{}, util.ErrNotFound
	}
	details, err := s.inboundRepo.GetDetailsByHeaderID(ctx, id)
	if err != nil {
		return dto.InboundHeaderData{}, err
	}
	return mapInboundHeader(header, details), nil
}

func (s inboundService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateInboundRequest) error {
	if len(req.Details) == 0 {
		return errors.New("inbound details is required")
	}
	transactionDate, err := parseTransactionDate(req.TrxInDate)
	if err != nil {
		return err
	}
	if err := s.validateInboundMasterData(ctx, req); err != nil {
		return err
	}

	now := time.Now()
	headerID := uuid.NewString()
	header := domain.InboundHeader{
		TrxInPK:      headerID,
		TrxInNo:      req.TrxInNo,
		WhsID:        req.WhsID,
		TrxInDate:    sql.NullTime{Valid: true, Time: transactionDate},
		TrxInSupplID: req.TrxInSupplID,
		TrxInNotes:   req.TrxInNotes,
		Status:       domain.TrxStatusActive,
		CreatedAt:    sql.NullTime{Valid: true, Time: now},
		UpdatedAt:    sql.NullTime{Valid: true, Time: now},
	}

	tx, err := s.stockRepo.BeginTx(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if err := s.inboundRepo.CreateHeader(ctx, tx, &header); err != nil {
		return err
	}

	for _, item := range req.Details {
		product, err := s.productRepo.GetByID(ctx, item.TrxInDProductID)
		if err != nil {
			return err
		}
		totalPCS, err := calculateTotalPCS(item.TrxInDQtyDus, item.TrxInDQtyPcs, product.PcsPerDus)
		if err != nil {
			return err
		}
		detail := domain.InboundDetail{
			TrxInDPK:        uuid.NewString(),
			TrxInIDF:        headerID,
			TrxInDProductID: item.TrxInDProductID,
			TrxInDQtyDus:    item.TrxInDQtyDus,
			TrxInDQtyPcs:    item.TrxInDQtyPcs,
			TotalPcs:        totalPCS,
			CreatedAt:       sql.NullTime{Valid: true, Time: now},
			UpdatedAt:       sql.NullTime{Valid: true, Time: now},
		}
		if err := s.inboundRepo.CreateDetail(ctx, tx, &detail); err != nil {
			return err
		}
		currentBalance, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, item.TrxInDProductID, req.WhsID)
		if err != nil {
			return err
		}
		newBalance := currentBalance + totalPCS
		if err := s.stockRepo.UpsertBalance(ctx, tx, domain.Stock{
			ProductID:   item.TrxInDProductID,
			WarehouseID: req.WhsID,
			TotalPcs:    newBalance,
		}); err != nil {
			return err
		}
		if err := s.stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
			MutationPK:      uuid.NewString(),
			MutationSource:  domain.MutationInbound,
			ReferenceID:     headerID,
			ReferenceNo:     req.TrxInNo,
			WarehouseID:     req.WhsID,
			ProductID:       item.TrxInDProductID,
			QtyPcs:          totalPCS,
			BalanceAfterPcs: newBalance,
			CreatedAt:       sql.NullTime{Valid: true, Time: now},
		}); err != nil {
			return err
		}
	}

	if err := s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "inbound", headerID, "created inbound "+req.TrxInNo); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

func (s inboundService) Cancel(ctx context.Context, auth domain.AuthUser, req dto.CancelTransactionRequest) error {
	if req.ID == "" {
		return errors.New("inbound id is required")
	}
	header, err := s.inboundRepo.GetHeaderByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if header.TrxInPK == "" {
		return util.ErrNotFound
	}
	if header.Status == domain.TrxStatusCancelled {
		return fmt.Errorf("%w: inbound already cancelled", util.ErrConflict)
	}

	details, err := s.inboundRepo.GetDetailsByHeaderID(ctx, req.ID)
	if err != nil {
		return err
	}

	tx, err := s.stockRepo.BeginTx(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	now := time.Now()
	cancelNo := header.TrxInNo + "-CANCEL"

	for _, detail := range details {
		currentBalance, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, detail.TrxInDProductID, header.WhsID)
		if err != nil {
			return err
		}
		newBalance := currentBalance - detail.TotalPcs
		if newBalance < 0 {
			return fmt.Errorf("%w: cancelling inbound would make stock negative for product %s", util.ErrConflict, detail.TrxInDProductID)
		}
		if err := s.stockRepo.UpsertBalance(ctx, tx, domain.Stock{
			ProductID:   detail.TrxInDProductID,
			WarehouseID: header.WhsID,
			TotalPcs:    newBalance,
		}); err != nil {
			return err
		}
		if err := s.stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
			MutationPK:      uuid.NewString(),
			MutationSource:  domain.MutationInboundCancel,
			ReferenceID:     header.TrxInPK,
			ReferenceNo:     cancelNo,
			WarehouseID:     header.WhsID,
			ProductID:       detail.TrxInDProductID,
			QtyPcs:          -detail.TotalPcs,
			BalanceAfterPcs: newBalance,
			CreatedAt:       sql.NullTime{Valid: true, Time: now},
		}); err != nil {
			return err
		}
	}

	header.Status = domain.TrxStatusCancelled
	header.CancelledAt = sql.NullTime{Valid: true, Time: now}
	header.CancelledBy = nullableString(auth.UserID)
	header.CancellationReason = req.Reason
	header.UpdatedAt = sql.NullTime{Valid: true, Time: now}

	if err := s.inboundRepo.UpdateHeaderStatus(ctx, tx, &header); err != nil {
		return err
	}
	if err := s.auditService.Log(ctx, tx, auth, domain.AuditCancel, "inbound", header.TrxInPK, "cancelled inbound "+header.TrxInNo); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

func (s inboundService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("inbound id is required")
	}
	exist, err := s.inboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return err
	}
	if exist.TrxInPK == "" {
		return util.ErrNotFound
	}
	return s.inboundRepo.DeleteHeader(ctx, id)
}

func (s inboundService) validateInboundMasterData(ctx context.Context, req dto.CreateInboundRequest) error {
	warehouse, err := s.warehouseRepo.GetByID(ctx, req.WhsID)
	if err != nil {
		return err
	}
	if warehouse.WarehousePK == "" {
		return fmt.Errorf("%w: warehouse not found", util.ErrNotFound)
	}
	supplier, err := s.supplierRepo.GetByID(ctx, req.TrxInSupplID)
	if err != nil {
		return err
	}
	if supplier.SupplierPK == "" {
		return fmt.Errorf("%w: supplier not found", util.ErrNotFound)
	}
	for _, item := range req.Details {
		product, err := s.productRepo.GetByID(ctx, item.TrxInDProductID)
		if err != nil {
			return err
		}
		if product.ProductPK == "" {
			return fmt.Errorf("%w: product not found", util.ErrNotFound)
		}
		if _, err := calculateTotalPCS(item.TrxInDQtyDus, item.TrxInDQtyPcs, product.PcsPerDus); err != nil {
			return err
		}
	}
	return nil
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
			CreatedAt:       detail.CreatedAt,
			UpdatedAt:       detail.UpdatedAt,
		})
	}
	return dto.InboundHeaderData{
		TrxInPK:            header.TrxInPK,
		TrxInNo:            header.TrxInNo,
		WhsID:              header.WhsID,
		WarehouseName:      header.WarehouseName,
		TrxInDate:          header.TrxInDate,
		TrxInSupplID:       header.TrxInSupplID,
		SupplierName:       header.SupplierName,
		TrxInNotes:         header.TrxInNotes,
		Status:             header.Status,
		CancellationReason: header.CancellationReason,
		CreatedAt:          header.CreatedAt,
		UpdatedAt:          header.UpdatedAt,
		Details:            detailData,
	}
}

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

func (s outboundService) Index(ctx context.Context) ([]dto.OutboundHeaderData, error) {
	headers, err := s.outboundRepo.GetAllHeader(ctx)
	if err != nil {
		return nil, err
	}

	var result []dto.OutboundHeaderData
	for _, header := range headers {
		details, err := s.outboundRepo.GetDetailsByHeaderID(ctx, header.TrxOutPK)
		if err != nil {
			return nil, err
		}
		result = append(result, mapOutboundHeader(header, details))
	}
	return result, nil
}

func (s outboundService) IndexPaginated(ctx context.Context, filter dto.ListRequest) (dto.PaginatedResponse[dto.OutboundHeaderData], error) {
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
	if id == "" {
		return dto.OutboundHeaderData{}, errors.New("outbound id is required")
	}

	header, err := s.outboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}
	if header.TrxOutPK == "" {
		return dto.OutboundHeaderData{}, util.ErrNotFound
	}

	details, err := s.outboundRepo.GetDetailsByHeaderID(ctx, id)
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}
	return mapOutboundHeader(header, details), nil
}

func (s outboundService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateOutboundRequest) error {
	if len(req.Details) == 0 {
		return errors.New("outbound details is required")
	}

	transactionDate, err := parseTransactionDate(req.TrxOutDate)
	if err != nil {
		return err
	}

	if err := s.validateOutboundMasterData(ctx, req); err != nil {
		return err
	}

	now := time.Now()
	headerID := uuid.NewString()
	header := domain.OutboundHeader{
		TrxOutPK:      headerID,
		TrxOutNo:      req.TrxOutNo,
		WhsID:         req.WhsID,
		TrxOutDate:    sql.NullTime{Valid: true, Time: transactionDate},
		TrxOutSupplID: req.TrxOutSupplID,
		TrxOutNotes:   req.TrxOutNotes,
		Status:        domain.TrxStatusActive,
		CreatedAt:     sql.NullTime{Valid: true, Time: now},
		UpdatedAt:     sql.NullTime{Valid: true, Time: now},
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

	if err := s.outboundRepo.CreateHeader(ctx, tx, &header); err != nil {
		return err
	}

	for _, item := range req.Details {
		product, err := s.productRepo.GetByID(ctx, item.TrxOutDProductID)
		if err != nil {
			return err
		}

		totalPCS, err := calculateTotalPCS(item.TrxOutDQtyDus, item.TrxOutDQtyPcs, product.PcsPerDus)
		if err != nil {
			return err
		}

		currentBalance, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, item.TrxOutDProductID, req.WhsID)
		if err != nil {
			return err
		}
		if currentBalance < totalPCS {
			return fmt.Errorf("%w: insufficient stock for product %s", util.ErrConflict, item.TrxOutDProductID)
		}
		newBalance := currentBalance - totalPCS

		detail := domain.OutboundDetail{
			TrxOutDPK:        uuid.NewString(),
			TrxOutIDF:        headerID,
			TrxOutDProductID: item.TrxOutDProductID,
			TrxOutDQtyDus:    item.TrxOutDQtyDus,
			TrxOutDQtyPcs:    item.TrxOutDQtyPcs,
			TotalPcs:         totalPCS,
			CreatedAt:        sql.NullTime{Valid: true, Time: now},
			UpdatedAt:        sql.NullTime{Valid: true, Time: now},
		}
		if err := s.outboundRepo.CreateDetail(ctx, tx, &detail); err != nil {
			return err
		}

		if err := s.stockRepo.UpsertBalance(ctx, tx, domain.Stock{
			ProductID:   item.TrxOutDProductID,
			WarehouseID: req.WhsID,
			TotalPcs:    newBalance,
		}); err != nil {
			return err
		}

		if err := s.stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
			MutationPK:      uuid.NewString(),
			MutationSource:  domain.MutationOutbound,
			ReferenceID:     headerID,
			ReferenceNo:     req.TrxOutNo,
			WarehouseID:     req.WhsID,
			ProductID:       item.TrxOutDProductID,
			QtyPcs:          -totalPCS,
			BalanceAfterPcs: newBalance,
			CreatedAt:       sql.NullTime{Valid: true, Time: now},
		}); err != nil {
			return err
		}
	}

	if err := s.auditService.Log(ctx, tx, auth, domain.AuditCreate, "outbound", headerID, "created outbound "+req.TrxOutNo); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

func (s outboundService) Cancel(ctx context.Context, auth domain.AuthUser, req dto.CancelTransactionRequest) error {
	if req.ID == "" {
		return errors.New("outbound id is required")
	}

	header, err := s.outboundRepo.GetHeaderByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if header.TrxOutPK == "" {
		return util.ErrNotFound
	}
	if header.Status == domain.TrxStatusCancelled {
		return fmt.Errorf("%w: outbound already cancelled", util.ErrConflict)
	}

	details, err := s.outboundRepo.GetDetailsByHeaderID(ctx, req.ID)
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
	cancelNo := header.TrxOutNo + "-CANCEL"

	for _, detail := range details {
		currentBalance, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, detail.TrxOutDProductID, header.WhsID)
		if err != nil {
			return err
		}
		newBalance := currentBalance + detail.TotalPcs

		if err := s.stockRepo.UpsertBalance(ctx, tx, domain.Stock{
			ProductID:   detail.TrxOutDProductID,
			WarehouseID: header.WhsID,
			TotalPcs:    newBalance,
		}); err != nil {
			return err
		}

		if err := s.stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
			MutationPK:      uuid.NewString(),
			MutationSource:  domain.MutationOutboundCancel,
			ReferenceID:     header.TrxOutPK,
			ReferenceNo:     cancelNo,
			WarehouseID:     header.WhsID,
			ProductID:       detail.TrxOutDProductID,
			QtyPcs:          detail.TotalPcs,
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

	if err := s.outboundRepo.UpdateHeaderStatus(ctx, tx, &header); err != nil {
		return err
	}

	if err := s.auditService.Log(ctx, tx, auth, domain.AuditCancel, "outbound", header.TrxOutPK, "cancelled outbound "+header.TrxOutNo); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

func (s outboundService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("outbound id is required")
	}

	exist, err := s.outboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return err
	}
	if exist.TrxOutPK == "" {
		return util.ErrNotFound
	}

	return s.outboundRepo.DeleteHeader(ctx, id)
}

func (s outboundService) validateOutboundMasterData(ctx context.Context, req dto.CreateOutboundRequest) error {
	warehouse, err := s.warehouseRepo.GetByID(ctx, req.WhsID)
	if err != nil {
		return err
	}
	if warehouse.WarehousePK == "" {
		return fmt.Errorf("%w: warehouse not found", util.ErrNotFound)
	}

	customer, err := s.customerRepo.GetByID(ctx, req.TrxOutSupplID)
	if err != nil {
		return err
	}
	if customer.CustomerPK == "" {
		return fmt.Errorf("%w: customer not found", util.ErrNotFound)
	}

	for _, item := range req.Details {
		product, err := s.productRepo.GetByID(ctx, item.TrxOutDProductID)
		if err != nil {
			return err
		}
		if product.ProductPK == "" {
			return fmt.Errorf("%w: product not found", util.ErrNotFound)
		}
		if _, err := calculateTotalPCS(item.TrxOutDQtyDus, item.TrxOutDQtyPcs, product.PcsPerDus); err != nil {
			return err
		}
	}
	return nil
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
			CreatedAt:        detail.CreatedAt,
			UpdatedAt:        detail.UpdatedAt,
		})
	}

	return dto.OutboundHeaderData{
		TrxOutPK:           header.TrxOutPK,
		TrxOutNo:           header.TrxOutNo,
		WhsID:              header.WhsID,
		WarehouseName:      header.WarehouseName,
		TrxOutDate:         header.TrxOutDate,
		TrxOutSupplID:      header.TrxOutSupplID,
		CustomerName:       header.CustomerName,
		TrxOutNotes:        header.TrxOutNotes,
		Status:             header.Status,
		CancellationReason: header.CancellationReason,
		CreatedAt:          header.CreatedAt,
		UpdatedAt:          header.UpdatedAt,
		Details:            detailData,
	}
}

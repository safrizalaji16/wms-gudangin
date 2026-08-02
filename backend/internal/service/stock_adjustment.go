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

type stockAdjustmentService struct {
	adjustmentRepo domain.StockAdjustmentRepository
	auditService   domain.AuditService
	stockRepo      domain.StockRepository
	productRepo    domain.ProductRepository
	warehouseRepo  domain.WarehouseRepository
}

func NewStockAdjustment(
	adjustmentRepo domain.StockAdjustmentRepository,
	auditService domain.AuditService,
	stockRepo domain.StockRepository,
	productRepo domain.ProductRepository,
	warehouseRepo domain.WarehouseRepository,
) domain.StockAdjustmentService {
	return &stockAdjustmentService{
		adjustmentRepo: adjustmentRepo,
		auditService:   auditService,
		stockRepo:      stockRepo,
		productRepo:    productRepo,
		warehouseRepo:  warehouseRepo,
	}
}

func (s stockAdjustmentService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateStockAdjustmentRequest) (dto.StockAdjustmentData, error) {
	if len(req.Items) == 0 {
		return dto.StockAdjustmentData{}, errors.New("adjustment items is required")
	}
	if _, err := s.validateWarehouse(ctx, req.WarehouseID); err != nil {
		return dto.StockAdjustmentData{}, err
	}

	tx, err := s.stockRepo.BeginTx(ctx)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	now := time.Now()
	adjustmentID := uuid.NewString()
	adjustment := domain.StockAdjustment{
		AdjustmentPK: adjustmentID,
		AdjustmentNo: req.AdjustmentNo,
		WarehouseID:  req.WarehouseID,
		Note:         req.Note,
		CreatedBy:    nullableString(auth.UserID),
		CreatedAt:    sql.NullTime{Valid: true, Time: now},
		UpdatedAt:    sql.NullTime{Valid: true, Time: now},
	}
	if err := s.adjustmentRepo.CreateHeader(ctx, tx, adjustment); err != nil {
		return dto.StockAdjustmentData{}, err
	}

	items := make([]dto.StockAdjustmentItemData, 0, len(req.Items))
	for _, reqItem := range req.Items {
		if reqItem.QtyPcs == 0 {
			return dto.StockAdjustmentData{}, errors.New("adjustment quantity cannot be zero")
		}
		product, err := s.productRepo.GetByID(ctx, reqItem.ProductID)
		if err != nil {
			return dto.StockAdjustmentData{}, err
		}
		if product.ProductPK == "" {
			return dto.StockAdjustmentData{}, fmt.Errorf("%w: product not found", util.ErrNotFound)
		}

		currentBalance, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, reqItem.ProductID, req.WarehouseID)
		if err != nil {
			return dto.StockAdjustmentData{}, err
		}
		newBalance := currentBalance + reqItem.QtyPcs
		if newBalance < 0 {
			return dto.StockAdjustmentData{}, fmt.Errorf("%w: insufficient stock for product %s", util.ErrConflict, reqItem.ProductID)
		}

		item := domain.StockAdjustmentItem{
			AdjustmentItemPK: uuid.NewString(),
			AdjustmentID:     adjustmentID,
			ProductID:        reqItem.ProductID,
			QtyPcs:           reqItem.QtyPcs,
			BalanceAfterPcs:  newBalance,
			CreatedAt:        sql.NullTime{Valid: true, Time: now},
		}
		if err := s.adjustmentRepo.CreateItem(ctx, tx, item); err != nil {
			return dto.StockAdjustmentData{}, err
		}
		if err := s.stockRepo.UpsertBalance(ctx, tx, domain.Stock{
			ProductID:   reqItem.ProductID,
			WarehouseID: req.WarehouseID,
			TotalPcs:    newBalance,
		}); err != nil {
			return dto.StockAdjustmentData{}, err
		}
		if err := s.stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
			MutationPK:      uuid.NewString(),
			MutationSource:  domain.MutationStockAdjustment,
			ReferenceID:     adjustmentID,
			ReferenceNo:     req.AdjustmentNo,
			WarehouseID:     req.WarehouseID,
			ProductID:       reqItem.ProductID,
			QtyPcs:          reqItem.QtyPcs,
			BalanceAfterPcs: newBalance,
			CreatedAt:       sql.NullTime{Valid: true, Time: now},
		}); err != nil {
			return dto.StockAdjustmentData{}, err
		}

		items = append(items, dto.StockAdjustmentItemData{
			ProductID:       reqItem.ProductID,
			QtyPcs:          reqItem.QtyPcs,
			BalanceAfterPcs: newBalance,
		})
	}

	if err := s.auditService.Log(ctx, tx, auth, domain.AuditStock, "stock_adjustment", adjustmentID, "created stock adjustment"); err != nil {
		return dto.StockAdjustmentData{}, err
	}
	if err := tx.Commit(); err != nil {
		return dto.StockAdjustmentData{}, err
	}
	committed = true

	return dto.StockAdjustmentData{
		AdjustmentID: adjustmentID,
		AdjustmentNo: req.AdjustmentNo,
		WarehouseID:  req.WarehouseID,
		Note:         req.Note,
		CreatedBy:    auth.UserID,
		CreatedAt:    adjustment.CreatedAt,
		Items:        items,
	}, nil
}

func (s stockAdjustmentService) Index(ctx context.Context, filter dto.HistoryFilter) (dto.PaginatedResponse[dto.StockAdjustmentData], error) {
	adjustments, total, err := s.adjustmentRepo.GetAll(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.StockAdjustmentData]{}, err
	}

	items := make([]dto.StockAdjustmentData, 0, len(adjustments))
	for _, adjustment := range adjustments {
		items = append(items, mapStockAdjustment(adjustment, nil))
	}
	return dto.NewPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func (s stockAdjustmentService) Show(ctx context.Context, id string) (dto.StockAdjustmentData, error) {
	if id == "" {
		return dto.StockAdjustmentData{}, errors.New("adjustment id is required")
	}
	adjustment, err := s.adjustmentRepo.GetByID(ctx, id)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	if adjustment.AdjustmentPK == "" {
		return dto.StockAdjustmentData{}, util.ErrNotFound
	}
	items, err := s.adjustmentRepo.GetItemsByAdjustmentID(ctx, id)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	return mapStockAdjustment(adjustment, items), nil
}

func (s stockAdjustmentService) validateWarehouse(ctx context.Context, warehouseID string) (domain.Warehouse, error) {
	warehouse, err := s.warehouseRepo.GetByID(ctx, warehouseID)
	if err != nil {
		return domain.Warehouse{}, err
	}
	if warehouse.WarehousePK == "" {
		return domain.Warehouse{}, fmt.Errorf("%w: warehouse not found", util.ErrNotFound)
	}
	return warehouse, nil
}

func mapStockAdjustment(adjustment domain.StockAdjustment, items []domain.StockAdjustmentItem) dto.StockAdjustmentData {
	itemData := make([]dto.StockAdjustmentItemData, 0, len(items))
	for _, item := range items {
		itemData = append(itemData, dto.StockAdjustmentItemData{
			AdjustmentItemID: item.AdjustmentItemPK,
			ProductID:        item.ProductID,
			ProductSKU:       item.ProductSKU,
			ProductName:      item.ProductName,
			QtyPcs:           item.QtyPcs,
			BalanceAfterPcs:  item.BalanceAfterPcs,
		})
	}
	return dto.StockAdjustmentData{
		AdjustmentID:   adjustment.AdjustmentPK,
		AdjustmentNo:   adjustment.AdjustmentNo,
		WarehouseID:    adjustment.WarehouseID,
		WarehouseName:  adjustment.WarehouseName,
		Note:           adjustment.Note,
		CreatedBy:      adjustment.CreatedBy.String,
		CreatedByName:  adjustment.CreatedByName.String,
		CreatedByEmail: adjustment.CreatedByEmail.String,
		CreatedAt:      adjustment.CreatedAt,
		Items:          itemData,
	}
}

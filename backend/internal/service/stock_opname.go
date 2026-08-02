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

type stockOpnameService struct {
	opnameRepo     domain.StockOpnameRepository
	adjustmentRepo domain.StockAdjustmentRepository
	auditService   domain.AuditService
	stockRepo      domain.StockRepository
	productRepo    domain.ProductRepository
	warehouseRepo  domain.WarehouseRepository
}

func NewStockOpname(
	opnameRepo domain.StockOpnameRepository,
	adjustmentRepo domain.StockAdjustmentRepository,
	auditService domain.AuditService,
	stockRepo domain.StockRepository,
	productRepo domain.ProductRepository,
	warehouseRepo domain.WarehouseRepository,
) domain.StockOpnameService {
	return &stockOpnameService{
		opnameRepo:     opnameRepo,
		adjustmentRepo: adjustmentRepo,
		auditService:   auditService,
		stockRepo:      stockRepo,
		productRepo:    productRepo,
		warehouseRepo:  warehouseRepo,
	}
}

func (s stockOpnameService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateStockOpnameRequest) (dto.StockOpnameData, error) {
	if len(req.Items) == 0 {
		return dto.StockOpnameData{}, errors.New("opname items is required")
	}
	if _, err := s.validateWarehouse(ctx, req.WarehouseID); err != nil {
		return dto.StockOpnameData{}, err
	}

	tx, err := s.stockRepo.BeginTx(ctx)
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	now := time.Now()
	opnameID := uuid.NewString()
	opname := domain.StockOpname{
		OpnamePK:    opnameID,
		OpnameNo:    req.OpnameNo,
		WarehouseID: req.WarehouseID,
		Status:      "RECONCILED",
		Note:        req.Note,
		CreatedBy:   nullableString(auth.UserID),
		CreatedAt:   sql.NullTime{Valid: true, Time: now},
		UpdatedAt:   sql.NullTime{Valid: true, Time: now},
	}
	if err := s.opnameRepo.CreateHeader(ctx, tx, opname); err != nil {
		return dto.StockOpnameData{}, err
	}

	adjustmentID := uuid.NewString()
	adjustmentCreated := false
	items := make([]dto.StockOpnameItemData, 0, len(req.Items))

	for _, reqItem := range req.Items {
		if reqItem.CountedPcs < 0 {
			return dto.StockOpnameData{}, errors.New("counted pcs cannot be negative")
		}
		product, err := s.productRepo.GetByID(ctx, reqItem.ProductID)
		if err != nil {
			return dto.StockOpnameData{}, err
		}
		if product.ProductPK == "" {
			return dto.StockOpnameData{}, fmt.Errorf("%w: product not found", util.ErrNotFound)
		}

		systemPCS, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, reqItem.ProductID, req.WarehouseID)
		if err != nil {
			return dto.StockOpnameData{}, err
		}
		differencePCS := reqItem.CountedPcs - systemPCS

		if differencePCS != 0 && !adjustmentCreated {
			if err := s.adjustmentRepo.CreateHeader(ctx, tx, domain.StockAdjustment{
				AdjustmentPK: adjustmentID,
				AdjustmentNo: req.OpnameNo + "-ADJ",
				WarehouseID:  req.WarehouseID,
				Note:         "Generated from stock opname " + req.OpnameNo,
				CreatedBy:    nullableString(auth.UserID),
				CreatedAt:    sql.NullTime{Valid: true, Time: now},
				UpdatedAt:    sql.NullTime{Valid: true, Time: now},
			}); err != nil {
				return dto.StockOpnameData{}, err
			}
			adjustmentCreated = true
		}

		adjustmentRef := sql.NullString{}
		if differencePCS != 0 {
			newBalance := reqItem.CountedPcs
			adjustmentRef = nullableString(adjustmentID)
			if err := s.adjustmentRepo.CreateItem(ctx, tx, domain.StockAdjustmentItem{
				AdjustmentItemPK: uuid.NewString(),
				AdjustmentID:     adjustmentID,
				ProductID:        reqItem.ProductID,
				QtyPcs:           differencePCS,
				BalanceAfterPcs:  newBalance,
				CreatedAt:        sql.NullTime{Valid: true, Time: now},
			}); err != nil {
				return dto.StockOpnameData{}, err
			}
			if err := s.stockRepo.UpsertBalance(ctx, tx, domain.Stock{
				ProductID:   reqItem.ProductID,
				WarehouseID: req.WarehouseID,
				TotalPcs:    newBalance,
			}); err != nil {
				return dto.StockOpnameData{}, err
			}
			if err := s.stockRepo.CreateMutation(ctx, tx, domain.StockMutation{
				MutationPK:      uuid.NewString(),
				MutationSource:  domain.MutationStockAdjustment,
				ReferenceID:     adjustmentID,
				ReferenceNo:     req.OpnameNo + "-ADJ",
				WarehouseID:     req.WarehouseID,
				ProductID:       reqItem.ProductID,
				QtyPcs:          differencePCS,
				BalanceAfterPcs: newBalance,
				CreatedAt:       sql.NullTime{Valid: true, Time: now},
			}); err != nil {
				return dto.StockOpnameData{}, err
			}
		}

		if err := s.opnameRepo.CreateItem(ctx, tx, domain.StockOpnameItem{
			OpnameItemPK:  uuid.NewString(),
			OpnameID:      opnameID,
			ProductID:     reqItem.ProductID,
			SystemPcs:     systemPCS,
			CountedPcs:    reqItem.CountedPcs,
			DifferencePcs: differencePCS,
			AdjustmentID:  adjustmentRef,
			CreatedAt:     sql.NullTime{Valid: true, Time: now},
		}); err != nil {
			return dto.StockOpnameData{}, err
		}

		items = append(items, dto.StockOpnameItemData{
			ProductID:     reqItem.ProductID,
			SystemPcs:     systemPCS,
			CountedPcs:    reqItem.CountedPcs,
			DifferencePcs: differencePCS,
		})
	}

	if err := s.auditService.Log(ctx, tx, auth, domain.AuditStock, "stock_opname", opnameID, "created stock opname reconciliation"); err != nil {
		return dto.StockOpnameData{}, err
	}
	if adjustmentCreated {
		if err := s.auditService.Log(ctx, tx, auth, domain.AuditStock, "stock_adjustment", adjustmentID, "generated adjustment from stock opname"); err != nil {
			return dto.StockOpnameData{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return dto.StockOpnameData{}, err
	}
	committed = true

	return dto.StockOpnameData{
		OpnameID:    opnameID,
		OpnameNo:    req.OpnameNo,
		WarehouseID: req.WarehouseID,
		Status:      opname.Status,
		Note:        req.Note,
		CreatedBy:   auth.UserID,
		CreatedAt:   opname.CreatedAt,
		Items:       items,
	}, nil
}

func (s stockOpnameService) Index(ctx context.Context, filter dto.HistoryFilter) (dto.PaginatedResponse[dto.StockOpnameData], error) {
	opnames, total, err := s.opnameRepo.GetAll(ctx, filter)
	if err != nil {
		return dto.PaginatedResponse[dto.StockOpnameData]{}, err
	}

	items := make([]dto.StockOpnameData, 0, len(opnames))
	for _, opname := range opnames {
		items = append(items, mapStockOpname(opname, nil))
	}
	return dto.NewPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func (s stockOpnameService) Show(ctx context.Context, id string) (dto.StockOpnameData, error) {
	if id == "" {
		return dto.StockOpnameData{}, errors.New("opname id is required")
	}
	opname, err := s.opnameRepo.GetByID(ctx, id)
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	if opname.OpnamePK == "" {
		return dto.StockOpnameData{}, util.ErrNotFound
	}
	items, err := s.opnameRepo.GetItemsByOpnameID(ctx, id)
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	return mapStockOpname(opname, items), nil
}

func (s stockOpnameService) validateWarehouse(ctx context.Context, warehouseID string) (domain.Warehouse, error) {
	warehouse, err := s.warehouseRepo.GetByID(ctx, warehouseID)
	if err != nil {
		return domain.Warehouse{}, err
	}
	if warehouse.WarehousePK == "" {
		return domain.Warehouse{}, fmt.Errorf("%w: warehouse not found", util.ErrNotFound)
	}
	return warehouse, nil
}

func mapStockOpname(opname domain.StockOpname, items []domain.StockOpnameItem) dto.StockOpnameData {
	itemData := make([]dto.StockOpnameItemData, 0, len(items))
	for _, item := range items {
		itemData = append(itemData, dto.StockOpnameItemData{
			OpnameItemID:  item.OpnameItemPK,
			ProductID:     item.ProductID,
			ProductSKU:    item.ProductSKU,
			ProductName:   item.ProductName,
			SystemPcs:     item.SystemPcs,
			CountedPcs:    item.CountedPcs,
			DifferencePcs: item.DifferencePcs,
			AdjustmentID:  item.AdjustmentID.String,
		})
	}
	return dto.StockOpnameData{
		OpnameID:       opname.OpnamePK,
		OpnameNo:       opname.OpnameNo,
		WarehouseID:    opname.WarehouseID,
		WarehouseName:  opname.WarehouseName,
		Status:         opname.Status,
		Note:           opname.Note,
		CreatedBy:      opname.CreatedBy.String,
		CreatedByName:  opname.CreatedByName.String,
		CreatedByEmail: opname.CreatedByEmail.String,
		CreatedAt:      opname.CreatedAt,
		Items:          itemData,
	}
}

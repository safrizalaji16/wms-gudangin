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
	number, err := requireText(req.AdjustmentNo, "Nomor penyesuaian")
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	warehouse, err := findWarehouse(ctx, s.warehouseRepo, req.WarehouseID)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	products, changes, err := s.buildChanges(ctx, req.Items)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	adjustment := domain.StockAdjustment{
		AdjustmentPK:   uuid.NewString(),
		AdjustmentNo:   number,
		WarehouseID:    warehouse.WarehousePK,
		WarehouseName:  warehouse.WarehouseName,
		Note:           req.Note,
		CreatedBy:      nullableString(auth.UserID),
		CreatedByName:  nullableString(auth.Name),
		CreatedByEmail: nullableString(auth.Email),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	items := make([]domain.StockAdjustmentItem, 0, len(changes))
	err = inTransaction(ctx, s.stockRepo, func(tx domain.Transaction) error {
		if err := s.adjustmentRepo.CreateHeader(ctx, tx, adjustment); err != nil {
			return err
		}
		balances, err := applyStockChanges(ctx, tx, s.stockRepo, stockDocument{
			Source:      domain.MutationStockAdjustment,
			ID:          adjustment.AdjustmentPK,
			Number:      adjustment.AdjustmentNo,
			WarehouseID: adjustment.WarehouseID,
			At:          now.Time,
		}, changes)
		if err != nil {
			return err
		}
		for index, change := range changes {
			item := newAdjustmentItem(adjustment, products[change.ProductID], change.DeltaPcs, balances[index])
			if err := s.adjustmentRepo.CreateItem(ctx, tx, item); err != nil {
				return err
			}
			items = append(items, item)
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditStock, "stock_adjustment", adjustment.AdjustmentPK, "Membuat penyesuaian stok "+adjustment.AdjustmentNo)
	})
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	return mapStockAdjustment(adjustment, items), nil
}

func (s stockAdjustmentService) buildChanges(ctx context.Context, items []dto.CreateStockAdjustmentItemRequest) (map[string]domain.Product, []stockChange, error) {
	if len(items) == 0 {
		return nil, nil, util.Invalid("Penyesuaian harus memiliki minimal satu item")
	}
	productIDs := make([]string, 0, len(items))
	for _, item := range items {
		if item.QtyPcs == 0 {
			return nil, nil, util.Invalid("Jumlah penyesuaian tidak boleh nol")
		}
		productIDs = append(productIDs, item.ProductID)
	}
	products, err := findProducts(ctx, s.productRepo, productIDs)
	if err != nil {
		return nil, nil, err
	}
	changes := make([]stockChange, 0, len(items))
	for _, item := range items {
		product := products[item.ProductID]
		changes = append(changes, stockChange{
			ProductID:    product.ProductPK,
			ProductLabel: productLabel(product.SKU, product.ProductName),
			DeltaPcs:     item.QtyPcs,
		})
	}
	return products, changes, nil
}

func (s stockAdjustmentService) Index(ctx context.Context, filter dto.HistoryFilter) (dto.PaginatedResponse[dto.StockAdjustmentData], error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.PaginatedResponse[dto.StockAdjustmentData]{}, err
	}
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
	adjustment, err := s.adjustmentRepo.GetByID(ctx, id)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	if adjustment.AdjustmentPK == "" {
		return dto.StockAdjustmentData{}, util.NotFound("Penyesuaian stok tidak ditemukan")
	}
	items, err := s.adjustmentRepo.GetItemsByAdjustmentID(ctx, id)
	if err != nil {
		return dto.StockAdjustmentData{}, err
	}
	return mapStockAdjustment(adjustment, items), nil
}

func newAdjustmentItem(adjustment domain.StockAdjustment, product domain.Product, deltaPcs int, balanceAfterPcs int) domain.StockAdjustmentItem {
	return domain.StockAdjustmentItem{
		AdjustmentItemPK: uuid.NewString(),
		AdjustmentID:     adjustment.AdjustmentPK,
		ProductID:        product.ProductPK,
		ProductSKU:       product.SKU,
		ProductName:      product.ProductName,
		QtyPcs:           deltaPcs,
		BalanceAfterPcs:  balanceAfterPcs,
		CreatedAt:        adjustment.CreatedAt,
	}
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
		CreatedAt:      dto.Timestamp(adjustment.CreatedAt),
		Items:          itemData,
	}
}

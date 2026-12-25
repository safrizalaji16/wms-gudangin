package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"database/sql"
	"slices"
	"strings"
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

// Create records a physical count and corrects every balance that differs from
// it. The corrections are saved as a stock adjustment linked to the opname.
func (s stockOpnameService) Create(ctx context.Context, auth domain.AuthUser, req dto.CreateStockOpnameRequest) (dto.StockOpnameData, error) {
	number, err := requireText(req.OpnameNo, "Nomor opname")
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	warehouse, err := findWarehouse(ctx, s.warehouseRepo, req.WarehouseID)
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	products, err := s.findCountedProducts(ctx, req.Items)
	if err != nil {
		return dto.StockOpnameData{}, err
	}

	now := sql.NullTime{Valid: true, Time: time.Now()}
	opname := domain.StockOpname{
		OpnamePK:       uuid.NewString(),
		OpnameNo:       number,
		WarehouseID:    warehouse.WarehousePK,
		WarehouseName:  warehouse.WarehouseName,
		Status:         domain.OpnameStatusReconciled,
		Note:           req.Note,
		CreatedBy:      nullableString(auth.UserID),
		CreatedByName:  nullableString(auth.Name),
		CreatedByEmail: nullableString(auth.Email),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	var items []domain.StockOpnameItem
	err = inTransaction(ctx, s.stockRepo, func(tx domain.Transaction) error {
		if err := s.opnameRepo.CreateHeader(ctx, tx, opname); err != nil {
			return err
		}
		var err error
		items, err = s.compareWithSystem(ctx, tx, opname, products, req.Items)
		if err != nil {
			return err
		}
		if err := s.correctDifferences(ctx, tx, auth, opname, products, items); err != nil {
			return err
		}
		for _, item := range items {
			if err := s.opnameRepo.CreateItem(ctx, tx, item); err != nil {
				return err
			}
		}
		return s.auditService.Log(ctx, tx, auth, domain.AuditStock, "stock_opname", opname.OpnamePK, "Membuat stok opname "+opname.OpnameNo)
	})
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	return mapStockOpname(opname, items), nil
}

func (s stockOpnameService) findCountedProducts(ctx context.Context, items []dto.CreateStockOpnameItemRequest) (map[string]domain.Product, error) {
	if len(items) == 0 {
		return nil, util.Invalid("Stok opname harus memiliki minimal satu item")
	}
	productIDs := make([]string, 0, len(items))
	for _, item := range items {
		if item.CountedPcs < 0 {
			return nil, util.Invalid("Hasil hitung tidak boleh negatif")
		}
		if slices.Contains(productIDs, item.ProductID) {
			return nil, util.Invalid("Setiap produk hanya boleh dihitung satu kali dalam satu opname")
		}
		productIDs = append(productIDs, item.ProductID)
	}
	return findProducts(ctx, s.productRepo, productIDs)
}

// compareWithSystem locks the balance of every counted product and records how
// far the count is from it. The result is sorted by product, the same lock
// order applyStockChanges uses.
func (s stockOpnameService) compareWithSystem(ctx context.Context, tx domain.Transaction, opname domain.StockOpname, products map[string]domain.Product, counts []dto.CreateStockOpnameItemRequest) ([]domain.StockOpnameItem, error) {
	sorted := slices.SortedFunc(slices.Values(counts), func(a, b dto.CreateStockOpnameItemRequest) int {
		return strings.Compare(a.ProductID, b.ProductID)
	})
	items := make([]domain.StockOpnameItem, 0, len(sorted))
	for _, count := range sorted {
		systemPcs, err := s.stockRepo.GetBalanceForUpdate(ctx, tx, count.ProductID, opname.WarehouseID)
		if err != nil {
			return nil, err
		}
		product := products[count.ProductID]
		items = append(items, domain.StockOpnameItem{
			OpnameItemPK:  uuid.NewString(),
			OpnameID:      opname.OpnamePK,
			ProductID:     product.ProductPK,
			ProductSKU:    product.SKU,
			ProductName:   product.ProductName,
			SystemPcs:     systemPcs,
			CountedPcs:    count.CountedPcs,
			DifferencePcs: count.CountedPcs - systemPcs,
			CreatedAt:     opname.CreatedAt,
		})
	}
	return items, nil
}

// correctDifferences sets the balance of every differing item to its count and
// links the item to the generated adjustment. It does nothing if all match.
func (s stockOpnameService) correctDifferences(ctx context.Context, tx domain.Transaction, auth domain.AuthUser, opname domain.StockOpname, products map[string]domain.Product, items []domain.StockOpnameItem) error {
	var changes []stockChange
	for _, item := range items {
		if item.DifferencePcs == 0 {
			continue
		}
		changes = append(changes, stockChange{
			ProductID:    item.ProductID,
			ProductLabel: productLabel(item.ProductSKU, item.ProductName),
			DeltaPcs:     item.DifferencePcs,
		})
	}
	if len(changes) == 0 {
		return nil
	}

	adjustment := domain.StockAdjustment{
		AdjustmentPK: uuid.NewString(),
		AdjustmentNo: opname.OpnameNo + "-ADJ",
		WarehouseID:  opname.WarehouseID,
		Note:         "Dibuat otomatis dari stok opname " + opname.OpnameNo,
		CreatedBy:    opname.CreatedBy,
		CreatedAt:    opname.CreatedAt,
		UpdatedAt:    opname.UpdatedAt,
	}
	if err := s.adjustmentRepo.CreateHeader(ctx, tx, adjustment); err != nil {
		return err
	}
	balances, err := applyStockChanges(ctx, tx, s.stockRepo, stockDocument{
		Source:      domain.MutationStockOpname,
		ID:          opname.OpnamePK,
		Number:      opname.OpnameNo,
		WarehouseID: opname.WarehouseID,
		At:          opname.CreatedAt.Time,
	}, changes)
	if err != nil {
		return err
	}
	for index, change := range changes {
		item := newAdjustmentItem(adjustment, products[change.ProductID], change.DeltaPcs, balances[index])
		if err := s.adjustmentRepo.CreateItem(ctx, tx, item); err != nil {
			return err
		}
	}
	for index := range items {
		if items[index].DifferencePcs != 0 {
			items[index].AdjustmentID = nullableString(adjustment.AdjustmentPK)
		}
	}
	return s.auditService.Log(ctx, tx, auth, domain.AuditStock, "stock_adjustment", adjustment.AdjustmentPK, "Membuat penyesuaian "+adjustment.AdjustmentNo+" dari stok opname")
}

func (s stockOpnameService) Index(ctx context.Context, filter dto.HistoryFilter) (dto.PaginatedResponse[dto.StockOpnameData], error) {
	if err := validateDateRange(filter.StartDate, filter.EndDate); err != nil {
		return dto.PaginatedResponse[dto.StockOpnameData]{}, err
	}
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
	opname, err := s.opnameRepo.GetByID(ctx, id)
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	if opname.OpnamePK == "" {
		return dto.StockOpnameData{}, util.NotFound("Stok opname tidak ditemukan")
	}
	items, err := s.opnameRepo.GetItemsByOpnameID(ctx, id)
	if err != nil {
		return dto.StockOpnameData{}, err
	}
	return mapStockOpname(opname, items), nil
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
		CreatedAt:      dto.Timestamp(opname.CreatedAt),
		Items:          itemData,
	}
}

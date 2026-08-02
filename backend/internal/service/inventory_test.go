package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"testing"
)

// ─── fakes ───────────────────────────────────────────────────────────────────

type fakeTx struct {
	committed  bool
	rolledBack bool
}

func (tx *fakeTx) Commit() error   { tx.committed = true; return nil }
func (tx *fakeTx) Rollback() error { tx.rolledBack = true; return nil }

type fakeStockRepository struct {
	tx             *fakeTx
	balances       map[string]int
	mutations      []domain.StockMutation
	failMutation   bool
	beginTxCalled  bool
	upsertedStocks []domain.Stock
	mutationRows   []dto.StockMutationData
	mutationTotal  int
	mutationFilter dto.StockMutationFilter
}

func (r *fakeStockRepository) BeginTx(ctx context.Context) (domain.Transaction, error) {
	r.beginTxCalled = true
	if r.tx == nil {
		r.tx = &fakeTx{}
	}
	if r.balances == nil {
		r.balances = map[string]int{}
	}
	return r.tx, nil
}

func (r *fakeStockRepository) GetBalanceForUpdate(_ context.Context, _ domain.Transaction, productID, warehouseID string) (int, error) {
	return r.balances[productID+"|"+warehouseID], nil
}

func (r *fakeStockRepository) GetBalance(_ context.Context, productID, warehouseID string) (int, error) {
	return r.balances[productID+"|"+warehouseID], nil
}

func (r *fakeStockRepository) UpsertBalance(_ context.Context, _ domain.Transaction, stock domain.Stock) error {
	r.balances[stock.ProductID+"|"+stock.WarehouseID] = stock.TotalPcs
	r.upsertedStocks = append(r.upsertedStocks, stock)
	return nil
}

func (r *fakeStockRepository) CreateMutation(_ context.Context, _ domain.Transaction, mutation domain.StockMutation) error {
	if r.failMutation {
		return errors.New("mutation insert failed")
	}
	r.mutations = append(r.mutations, mutation)
	return nil
}

func (r *fakeStockRepository) GetGlobalStock(_ context.Context) ([]dto.StockData, error) {
	return nil, nil
}

func (r *fakeStockRepository) GetStockByWarehouse(_ context.Context, _ string) ([]dto.StockData, error) {
	return nil, nil
}

func (r *fakeStockRepository) GetStockByProduct(_ context.Context, _ string) ([]dto.StockData, error) {
	return nil, nil
}

func (r *fakeStockRepository) GetMutation(_ context.Context, filter dto.StockMutationFilter) ([]dto.StockMutationData, int, error) {
	r.mutationFilter = filter
	return r.mutationRows, r.mutationTotal, nil
}

type fakeProductRepository struct{ products map[string]domain.Product }

func (r fakeProductRepository) GetAll(_ context.Context, _ dto.ListRequest) ([]domain.Product, int, error) {
	return nil, 0, nil
}
func (r fakeProductRepository) GetByID(_ context.Context, id string) (domain.Product, error) {
	return r.products[id], nil
}
func (r fakeProductRepository) GetBySKU(_ context.Context, sku string) (domain.Product, error) {
	for _, product := range r.products {
		if product.SKU == sku {
			return product, nil
		}
	}
	return domain.Product{}, nil
}
func (r fakeProductRepository) Create(_ context.Context, p *domain.Product) (domain.Product, error) {
	return *p, nil
}
func (r fakeProductRepository) Update(_ context.Context, _ *domain.Product) error { return nil }
func (r fakeProductRepository) Delete(_ context.Context, _ string) error          { return nil }

type fakeWarehouseRepository struct{ warehouses map[string]domain.Warehouse }

func (r fakeWarehouseRepository) GetAll(_ context.Context, _ dto.ListRequest) ([]domain.Warehouse, int, error) {
	return nil, 0, nil
}
func (r fakeWarehouseRepository) GetByID(_ context.Context, id string) (domain.Warehouse, error) {
	return r.warehouses[id], nil
}
func (r fakeWarehouseRepository) Create(_ context.Context, w *domain.Warehouse) (domain.Warehouse, error) {
	return *w, nil
}
func (r fakeWarehouseRepository) Update(_ context.Context, _ *domain.Warehouse) error { return nil }
func (r fakeWarehouseRepository) Delete(_ context.Context, _ string) error            { return nil }

type fakeSupplierRepository struct{ suppliers map[string]domain.Supplier }

func (r fakeSupplierRepository) GetAll(_ context.Context, _ dto.ListRequest) ([]domain.Supplier, int, error) {
	return nil, 0, nil
}
func (r fakeSupplierRepository) GetByID(_ context.Context, id string) (domain.Supplier, error) {
	return r.suppliers[id], nil
}
func (r fakeSupplierRepository) Create(_ context.Context, s *domain.Supplier) (domain.Supplier, error) {
	return *s, nil
}
func (r fakeSupplierRepository) Update(_ context.Context, _ *domain.Supplier) error { return nil }
func (r fakeSupplierRepository) Delete(_ context.Context, _ string) error           { return nil }

type fakeCustomerRepository struct{ customers map[string]domain.Customer }

func (r fakeCustomerRepository) GetAll(_ context.Context, _ dto.ListRequest) ([]domain.Customer, int, error) {
	return nil, 0, nil
}
func (r fakeCustomerRepository) GetByID(_ context.Context, id string) (domain.Customer, error) {
	return r.customers[id], nil
}
func (r fakeCustomerRepository) Create(_ context.Context, c *domain.Customer) (domain.Customer, error) {
	return *c, nil
}
func (r fakeCustomerRepository) Update(_ context.Context, _ *domain.Customer) error { return nil }
func (r fakeCustomerRepository) Delete(_ context.Context, _ string) error           { return nil }

// fakeInboundRepository -------------------------------------------------------

type fakeInboundRepository struct {
	headers        []domain.InboundHeader
	details        []domain.InboundDetail
	headersByID    map[string]domain.InboundHeader
	detailsByRefID map[string][]domain.InboundDetail
	updatedHeaders []domain.InboundHeader
}

func (r *fakeInboundRepository) GetAllHeader(_ context.Context) ([]domain.InboundHeader, error) {
	return nil, nil
}
func (r *fakeInboundRepository) GetPaginatedHeader(_ context.Context, filter dto.ListRequest) ([]domain.InboundHeader, int, error) {
	return r.headers, len(r.headers), nil
}
func (r *fakeInboundRepository) GetHeaderByID(_ context.Context, id string) (domain.InboundHeader, error) {
	if r.headersByID != nil {
		return r.headersByID[id], nil
	}
	return domain.InboundHeader{}, nil
}
func (r *fakeInboundRepository) CreateHeader(_ context.Context, _ domain.Transaction, header *domain.InboundHeader) error {
	r.headers = append(r.headers, *header)
	return nil
}
func (r *fakeInboundRepository) UpdateHeaderStatus(_ context.Context, _ domain.Transaction, header *domain.InboundHeader) error {
	r.updatedHeaders = append(r.updatedHeaders, *header)
	return nil
}
func (r *fakeInboundRepository) DeleteHeader(_ context.Context, _ string) error { return nil }
func (r *fakeInboundRepository) GetDetailsByHeaderID(_ context.Context, headerID string) ([]domain.InboundDetail, error) {
	if r.detailsByRefID != nil {
		return r.detailsByRefID[headerID], nil
	}
	return nil, nil
}
func (r *fakeInboundRepository) GetDetailsByHeaderIDs(_ context.Context, headerIDs []string) ([]domain.InboundDetail, error) {
	if r.detailsByRefID == nil {
		return nil, nil
	}
	var result []domain.InboundDetail
	for _, id := range headerIDs {
		result = append(result, r.detailsByRefID[id]...)
	}
	return result, nil
}
func (r *fakeInboundRepository) CreateDetail(_ context.Context, _ domain.Transaction, detail *domain.InboundDetail) error {
	r.details = append(r.details, *detail)
	return nil
}
func (r *fakeInboundRepository) DeleteDetail(_ context.Context, _ string) error { return nil }

// fakeOutboundRepository ------------------------------------------------------

type fakeOutboundRepository struct {
	headers        []domain.OutboundHeader
	details        []domain.OutboundDetail
	headersByID    map[string]domain.OutboundHeader
	detailsByRefID map[string][]domain.OutboundDetail
	updatedHeaders []domain.OutboundHeader
}

func (r *fakeOutboundRepository) GetAllHeader(_ context.Context) ([]domain.OutboundHeader, error) {
	return nil, nil
}
func (r *fakeOutboundRepository) GetPaginatedHeader(_ context.Context, filter dto.ListRequest) ([]domain.OutboundHeader, int, error) {
	return r.headers, len(r.headers), nil
}
func (r *fakeOutboundRepository) GetHeaderByID(_ context.Context, id string) (domain.OutboundHeader, error) {
	if r.headersByID != nil {
		return r.headersByID[id], nil
	}
	return domain.OutboundHeader{}, nil
}
func (r *fakeOutboundRepository) CreateHeader(_ context.Context, _ domain.Transaction, header *domain.OutboundHeader) error {
	r.headers = append(r.headers, *header)
	return nil
}
func (r *fakeOutboundRepository) UpdateHeaderStatus(_ context.Context, _ domain.Transaction, header *domain.OutboundHeader) error {
	r.updatedHeaders = append(r.updatedHeaders, *header)
	return nil
}
func (r *fakeOutboundRepository) DeleteHeader(_ context.Context, _ string) error { return nil }
func (r *fakeOutboundRepository) GetDetailsByHeaderID(_ context.Context, headerID string) ([]domain.OutboundDetail, error) {
	if r.detailsByRefID != nil {
		return r.detailsByRefID[headerID], nil
	}
	return nil, nil
}
func (r *fakeOutboundRepository) GetDetailsByHeaderIDs(_ context.Context, headerIDs []string) ([]domain.OutboundDetail, error) {
	if r.detailsByRefID == nil {
		return nil, nil
	}
	var result []domain.OutboundDetail
	for _, id := range headerIDs {
		result = append(result, r.detailsByRefID[id]...)
	}
	return result, nil
}
func (r *fakeOutboundRepository) CreateDetail(_ context.Context, _ domain.Transaction, detail *domain.OutboundDetail) error {
	r.details = append(r.details, *detail)
	return nil
}
func (r *fakeOutboundRepository) DeleteDetail(_ context.Context, _ string) error { return nil }

// noopAuditService ------------------------------------------------------------

type noopAuditService struct{}

func (s *noopAuditService) Log(_ context.Context, _ domain.Transaction, _ domain.AuthUser, _, _, _, _ string) error {
	return nil
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func newInboundSvc(inboundRepo domain.InboundRepository, stockRepo domain.StockRepository,
	products map[string]domain.Product, warehouses map[string]domain.Warehouse,
	suppliers map[string]domain.Supplier, auditSvc domain.AuditService) domain.InboundService {
	if auditSvc == nil {
		auditSvc = &noopAuditService{}
	}
	return NewInboundService(inboundRepo, stockRepo,
		fakeProductRepository{products},
		fakeWarehouseRepository{warehouses},
		fakeSupplierRepository{suppliers},
		auditSvc)
}

func newOutboundSvc(outboundRepo domain.OutboundRepository, stockRepo domain.StockRepository,
	products map[string]domain.Product, warehouses map[string]domain.Warehouse,
	customers map[string]domain.Customer, auditSvc domain.AuditService) domain.OutboundService {
	if auditSvc == nil {
		auditSvc = &noopAuditService{}
	}
	return NewOutboundService(outboundRepo, stockRepo,
		fakeProductRepository{products},
		fakeWarehouseRepository{warehouses},
		fakeCustomerRepository{customers},
		auditSvc)
}

var (
	testProduct   = domain.Product{ProductPK: "product-1", PcsPerDus: 12}
	testWarehouse = domain.Warehouse{WarehousePK: "warehouse-1"}
	testSupplier  = domain.Supplier{SupplierPK: "supplier-1"}
	testCustomer  = domain.Customer{CustomerPK: "customer-1"}
)

// ─── stock calculation ───────────────────────────────────────────────────────

func TestCalculateTotalPCS(t *testing.T) {
	got, err := calculateTotalPCS(2, 5, 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 29 {
		t.Fatalf("expected 29, got %d", got)
	}
	if _, err := calculateTotalPCS(0, 0, 12); err == nil {
		t.Fatal("expected error for zero quantity")
	}
	if _, err := calculateTotalPCS(-1, 0, 12); err == nil {
		t.Fatal("expected error for negative qty")
	}
}

func TestInboundIndexPaginatedBatchesDetails(t *testing.T) {
	inboundRepo := &fakeInboundRepository{
		headers: []domain.InboundHeader{
			{TrxInPK: "in-1", TrxInNo: "IN-001"},
			{TrxInPK: "in-2", TrxInNo: "IN-002"},
		},
		detailsByRefID: map[string][]domain.InboundDetail{
			"in-1": {{TrxInIDF: "in-1", TrxInDProductID: "product-1", TotalPcs: 12}},
			"in-2": {{TrxInIDF: "in-2", TrxInDProductID: "product-1", TotalPcs: 5}},
		},
	}
	svc := newInboundSvc(inboundRepo, &fakeStockRepository{},
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Supplier{"supplier-1": testSupplier}, nil)

	res, err := svc.IndexPaginated(context.Background(), dto.ListRequest{Page: 1, Limit: 2})
	if err != nil {
		t.Fatalf("IndexPaginated returned error: %v", err)
	}
	if res.Total != 2 || res.Page != 1 || res.Limit != 2 || res.TotalPages != 1 {
		t.Fatalf("unexpected pagination payload: %+v", res)
	}
	if len(res.Items) != 2 || len(res.Items[0].Details) != 1 || len(res.Items[1].Details) != 1 {
		t.Fatalf("expected batched details on both rows, got %+v", res.Items)
	}
}

func TestOutboundIndexPaginatedBatchesDetails(t *testing.T) {
	outboundRepo := &fakeOutboundRepository{
		headers: []domain.OutboundHeader{
			{TrxOutPK: "out-1", TrxOutNo: "OUT-001"},
			{TrxOutPK: "out-2", TrxOutNo: "OUT-002"},
		},
		detailsByRefID: map[string][]domain.OutboundDetail{
			"out-1": {{TrxOutIDF: "out-1", TrxOutDProductID: "product-1", TotalPcs: 12}},
			"out-2": {{TrxOutIDF: "out-2", TrxOutDProductID: "product-1", TotalPcs: 5}},
		},
	}
	svc := newOutboundSvc(outboundRepo, &fakeStockRepository{},
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Customer{"customer-1": testCustomer}, nil)

	res, err := svc.IndexPaginated(context.Background(), dto.ListRequest{Page: 1, Limit: 2})
	if err != nil {
		t.Fatalf("IndexPaginated returned error: %v", err)
	}
	if res.Total != 2 || res.Page != 1 || res.Limit != 2 || res.TotalPages != 1 {
		t.Fatalf("unexpected pagination payload: %+v", res)
	}
	if len(res.Items) != 2 || len(res.Items[0].Details) != 1 || len(res.Items[1].Details) != 1 {
		t.Fatalf("expected batched details on both rows, got %+v", res.Items)
	}
}

// ─── inbound create ──────────────────────────────────────────────────────────

func TestInboundCreateSuccessCreatesStockAndMutation(t *testing.T) {
	inboundRepo := &fakeInboundRepository{}
	stockRepo := &fakeStockRepository{balances: map[string]int{}}
	svc := newInboundSvc(inboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Supplier{"supplier-1": testSupplier}, nil)

	err := svc.Create(context.Background(), domain.AuthUser{}, dto.CreateInboundRequest{
		TrxInNo: "IN-001", WhsID: "warehouse-1", TrxInDate: "2026-06-22",
		TrxInSupplID: "supplier-1",
		Details:      []dto.CreateInboundDetailRequest{{TrxInDProductID: "product-1", TrxInDQtyDus: 2, TrxInDQtyPcs: 5}},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if !stockRepo.tx.committed || stockRepo.tx.rolledBack {
		t.Fatalf("expected commit, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
	if inboundRepo.details[0].TotalPcs != 29 {
		t.Fatalf("expected total_pcs 29, got %d", inboundRepo.details[0].TotalPcs)
	}
	if stockRepo.balances["product-1|warehouse-1"] != 29 {
		t.Fatalf("expected balance 29, got %d", stockRepo.balances["product-1|warehouse-1"])
	}
	if len(stockRepo.mutations) != 1 || stockRepo.mutations[0].QtyPcs != 29 {
		t.Fatalf("expected mutation qty 29, got %+v", stockRepo.mutations)
	}
}

func TestInboundCreateRollsBackWhenMutationFails(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{}, failMutation: true}
	svc := newInboundSvc(&fakeInboundRepository{}, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Supplier{"supplier-1": testSupplier}, nil)

	err := svc.Create(context.Background(), domain.AuthUser{}, dto.CreateInboundRequest{
		TrxInNo: "IN-001", WhsID: "warehouse-1", TrxInDate: "2026-06-22",
		TrxInSupplID: "supplier-1",
		Details:      []dto.CreateInboundDetailRequest{{TrxInDProductID: "product-1", TrxInDQtyDus: 1}},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !stockRepo.tx.rolledBack || stockRepo.tx.committed {
		t.Fatalf("expected rollback, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

// ─── outbound create ─────────────────────────────────────────────────────────

func TestOutboundCreateSuccessDecreasesStockAndCreatesMutation(t *testing.T) {
	outboundRepo := &fakeOutboundRepository{}
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 50}}
	svc := newOutboundSvc(outboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Customer{"customer-1": testCustomer}, nil)

	err := svc.Create(context.Background(), domain.AuthUser{}, dto.CreateOutboundRequest{
		TrxOutNo: "OUT-001", WhsID: "warehouse-1", TrxOutDate: "2026-06-22",
		TrxOutSupplID: "customer-1",
		Details:       []dto.CreateOutboundDetailRequest{{TrxOutDProductID: "product-1", TrxOutDQtyDus: 2, TrxOutDQtyPcs: 5}},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if stockRepo.balances["product-1|warehouse-1"] != 21 {
		t.Fatalf("expected balance 21, got %d", stockRepo.balances["product-1|warehouse-1"])
	}
	if len(stockRepo.mutations) != 1 || stockRepo.mutations[0].QtyPcs != -29 {
		t.Fatalf("expected mutation -29, got %+v", stockRepo.mutations)
	}
	if !stockRepo.tx.committed || stockRepo.tx.rolledBack {
		t.Fatalf("expected commit, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

func TestOutboundCreateRejectsInsufficientStockAndRollsBack(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 10}}
	svc := newOutboundSvc(&fakeOutboundRepository{}, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Customer{"customer-1": testCustomer}, nil)

	err := svc.Create(context.Background(), domain.AuthUser{}, dto.CreateOutboundRequest{
		TrxOutNo: "OUT-001", WhsID: "warehouse-1", TrxOutDate: "2026-06-22",
		TrxOutSupplID: "customer-1",
		Details:       []dto.CreateOutboundDetailRequest{{TrxOutDProductID: "product-1", TrxOutDQtyDus: 2, TrxOutDQtyPcs: 5}},
	})
	if !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict error, got %v", err)
	}
	if !stockRepo.tx.rolledBack || stockRepo.tx.committed {
		t.Fatalf("expected rollback, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
	if len(stockRepo.mutations) != 0 {
		t.Fatalf("expected no mutations, got %+v", stockRepo.mutations)
	}
}

// ─── inbound cancel ──────────────────────────────────────────────────────────

func TestInboundCancelReversesStockAndCreatesMutationAndAudit(t *testing.T) {
	auditRepo := &fakeAuditRepository{}
	auditSvc := &fakeAuditService{repo: auditRepo}
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 29}}
	inboundRepo := &fakeInboundRepository{
		headersByID: map[string]domain.InboundHeader{
			"trx-1": {TrxInPK: "trx-1", TrxInNo: "IN-001", WhsID: "warehouse-1", Status: domain.TrxStatusActive},
		},
		detailsByRefID: map[string][]domain.InboundDetail{
			"trx-1": {{TrxInDPK: "d-1", TrxInDProductID: "product-1", TotalPcs: 29}},
		},
	}
	svc := newInboundSvc(inboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Supplier{"supplier-1": testSupplier}, auditSvc)

	err := svc.Cancel(context.Background(),
		domain.AuthUser{UserID: "user-1", Role: domain.RoleAdmin},
		dto.CancelTransactionRequest{ID: "trx-1", Reason: "wrong shipment"})
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if stockRepo.balances["product-1|warehouse-1"] != 0 {
		t.Fatalf("expected balance 0 after cancel, got %d", stockRepo.balances["product-1|warehouse-1"])
	}
	if len(stockRepo.mutations) != 1 {
		t.Fatalf("expected 1 cancel mutation, got %d", len(stockRepo.mutations))
	}
	m := stockRepo.mutations[0]
	if m.QtyPcs != -29 || m.MutationSource != domain.MutationInboundCancel {
		t.Fatalf("unexpected mutation: %+v", m)
	}
	if len(inboundRepo.updatedHeaders) != 1 || inboundRepo.updatedHeaders[0].Status != domain.TrxStatusCancelled {
		t.Fatalf("expected header status CANCELLED, got %+v", inboundRepo.updatedHeaders)
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].Action != domain.AuditCancel {
		t.Fatalf("expected one CANCEL audit log, got %+v", auditRepo.logs)
	}
	if !stockRepo.tx.committed || stockRepo.tx.rolledBack {
		t.Fatalf("expected commit, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

func TestInboundCancelDoubleCancellation(t *testing.T) {
	inboundRepo := &fakeInboundRepository{
		headersByID: map[string]domain.InboundHeader{
			"trx-1": {TrxInPK: "trx-1", TrxInNo: "IN-001", WhsID: "warehouse-1", Status: domain.TrxStatusCancelled},
		},
	}
	stockRepo := &fakeStockRepository{balances: map[string]int{}}
	svc := newInboundSvc(inboundRepo, stockRepo,
		map[string]domain.Product{}, map[string]domain.Warehouse{},
		map[string]domain.Supplier{}, nil)

	err := svc.Cancel(context.Background(), domain.AuthUser{},
		dto.CancelTransactionRequest{ID: "trx-1"})
	if !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict on double cancel, got %v", err)
	}
}

func TestInboundCancelPreventsNegativeStock(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 10}}
	inboundRepo := &fakeInboundRepository{
		headersByID: map[string]domain.InboundHeader{
			"trx-1": {TrxInPK: "trx-1", TrxInNo: "IN-001", WhsID: "warehouse-1", Status: domain.TrxStatusActive},
		},
		detailsByRefID: map[string][]domain.InboundDetail{
			"trx-1": {{TrxInDProductID: "product-1", TotalPcs: 29}},
		},
	}
	svc := newInboundSvc(inboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Supplier{}, nil)

	err := svc.Cancel(context.Background(), domain.AuthUser{},
		dto.CancelTransactionRequest{ID: "trx-1"})
	if !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict on negative stock, got %v", err)
	}
	if !stockRepo.tx.rolledBack || stockRepo.tx.committed {
		t.Fatalf("expected rollback, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

func TestInboundCancelRollsBackWhenAuditFails(t *testing.T) {
	auditSvc := &fakeAuditService{repo: &fakeAuditRepository{fail: true}}
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 29}}
	inboundRepo := &fakeInboundRepository{
		headersByID: map[string]domain.InboundHeader{
			"trx-1": {TrxInPK: "trx-1", TrxInNo: "IN-001", WhsID: "warehouse-1", Status: domain.TrxStatusActive},
		},
		detailsByRefID: map[string][]domain.InboundDetail{
			"trx-1": {{TrxInDProductID: "product-1", TotalPcs: 29}},
		},
	}
	svc := newInboundSvc(inboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Supplier{}, auditSvc)

	err := svc.Cancel(context.Background(), domain.AuthUser{UserID: "u1"},
		dto.CancelTransactionRequest{ID: "trx-1"})
	if err == nil {
		t.Fatal("expected audit failure")
	}
	if !stockRepo.tx.rolledBack || stockRepo.tx.committed {
		t.Fatalf("expected rollback, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

// ─── outbound cancel ─────────────────────────────────────────────────────────

func TestOutboundCancelRestoresStockAndCreatesMutationAndAudit(t *testing.T) {
	auditRepo := &fakeAuditRepository{}
	auditSvc := &fakeAuditService{repo: auditRepo}
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 21}}
	outboundRepo := &fakeOutboundRepository{
		headersByID: map[string]domain.OutboundHeader{
			"trx-2": {TrxOutPK: "trx-2", TrxOutNo: "OUT-001", WhsID: "warehouse-1", Status: domain.TrxStatusActive},
		},
		detailsByRefID: map[string][]domain.OutboundDetail{
			"trx-2": {{TrxOutDPK: "d-1", TrxOutDProductID: "product-1", TotalPcs: 29}},
		},
	}
	svc := newOutboundSvc(outboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Customer{"customer-1": testCustomer}, auditSvc)

	err := svc.Cancel(context.Background(),
		domain.AuthUser{UserID: "user-1", Role: domain.RoleAdmin},
		dto.CancelTransactionRequest{ID: "trx-2", Reason: "customer cancelled"})
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if stockRepo.balances["product-1|warehouse-1"] != 50 {
		t.Fatalf("expected balance restored to 50, got %d", stockRepo.balances["product-1|warehouse-1"])
	}
	if len(stockRepo.mutations) != 1 {
		t.Fatalf("expected 1 cancel mutation, got %d", len(stockRepo.mutations))
	}
	m := stockRepo.mutations[0]
	if m.QtyPcs != 29 || m.MutationSource != domain.MutationOutboundCancel {
		t.Fatalf("unexpected mutation: %+v", m)
	}
	if len(outboundRepo.updatedHeaders) != 1 || outboundRepo.updatedHeaders[0].Status != domain.TrxStatusCancelled {
		t.Fatalf("expected header status CANCELLED, got %+v", outboundRepo.updatedHeaders)
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].Action != domain.AuditCancel {
		t.Fatalf("expected one CANCEL audit log, got %+v", auditRepo.logs)
	}
	if !stockRepo.tx.committed || stockRepo.tx.rolledBack {
		t.Fatalf("expected commit, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

func TestOutboundCancelDoubleCancellation(t *testing.T) {
	outboundRepo := &fakeOutboundRepository{
		headersByID: map[string]domain.OutboundHeader{
			"trx-2": {TrxOutPK: "trx-2", TrxOutNo: "OUT-001", WhsID: "warehouse-1", Status: domain.TrxStatusCancelled},
		},
	}
	stockRepo := &fakeStockRepository{balances: map[string]int{}}
	svc := newOutboundSvc(outboundRepo, stockRepo,
		map[string]domain.Product{}, map[string]domain.Warehouse{},
		map[string]domain.Customer{}, nil)

	err := svc.Cancel(context.Background(), domain.AuthUser{},
		dto.CancelTransactionRequest{ID: "trx-2"})
	if !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict on double cancel, got %v", err)
	}
}

func TestOutboundCancelRollsBackWhenAuditFails(t *testing.T) {
	auditSvc := &fakeAuditService{repo: &fakeAuditRepository{fail: true}}
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 0}}
	outboundRepo := &fakeOutboundRepository{
		headersByID: map[string]domain.OutboundHeader{
			"trx-2": {TrxOutPK: "trx-2", TrxOutNo: "OUT-001", WhsID: "warehouse-1", Status: domain.TrxStatusActive},
		},
		detailsByRefID: map[string][]domain.OutboundDetail{
			"trx-2": {{TrxOutDProductID: "product-1", TotalPcs: 29}},
		},
	}
	svc := newOutboundSvc(outboundRepo, stockRepo,
		map[string]domain.Product{"product-1": testProduct},
		map[string]domain.Warehouse{"warehouse-1": testWarehouse},
		map[string]domain.Customer{}, auditSvc)

	err := svc.Cancel(context.Background(), domain.AuthUser{UserID: "u1"},
		dto.CancelTransactionRequest{ID: "trx-2"})
	if err == nil {
		t.Fatal("expected audit failure")
	}
	if !stockRepo.tx.rolledBack || stockRepo.tx.committed {
		t.Fatalf("expected rollback, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

var (
	twoProducts = map[string]domain.Product{
		"product-a": {ProductPK: "product-a", SKU: "A-1", ProductName: "Air", PcsPerDus: 12},
		"product-b": {ProductPK: "product-b", SKU: "B-1", ProductName: "Beras", PcsPerDus: 10},
	}
	oneWarehouse = map[string]domain.Warehouse{"warehouse-1": {WarehousePK: "warehouse-1", WarehouseName: "Gudang Utama"}}
)

func TestApplyStockChangesLocksInProductOrder(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-a|warehouse-1": 5, "product-b|warehouse-1": 7}}
	balances, err := applyStockChanges(context.Background(), &fakeTx{}, stockRepo, stockDocument{WarehouseID: "warehouse-1"}, []stockChange{
		{ProductID: "product-b", DeltaPcs: -2},
		{ProductID: "product-a", DeltaPcs: 4},
		{ProductID: "product-b", DeltaPcs: 1},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.IsSorted(stockRepo.lockedKeys) {
		t.Fatalf("locks must follow product order to avoid deadlocks, got %v", stockRepo.lockedKeys)
	}
	if !slices.Equal(balances, []int{5, 9, 6}) {
		t.Fatalf("balances must match the order of the changes, got %v", balances)
	}
}

func TestInsufficientStockMessageNamesProductAndQuantities(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-a|warehouse-1": 5}}
	service := NewStockAdjustment(&fakeStockAdjustmentRepository{}, &noopAuditService{}, stockRepo,
		fakeProductRepository{twoProducts}, fakeWarehouseRepository{oneWarehouse})

	_, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateStockAdjustmentRequest{
		AdjustmentNo: "ADJ-1", WarehouseID: "warehouse-1",
		Items: []dto.CreateStockAdjustmentItemRequest{{ProductID: "product-a", QtyPcs: -8}},
	})
	if !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	for _, part := range []string{"A-1 Air", "tersedia 5 pcs", "dibutuhkan 8 pcs"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("message %q does not mention %q", err.Error(), part)
		}
	}
	if stockRepo.tx.committed || !stockRepo.tx.rolledBack || len(stockRepo.mutations) != 0 {
		t.Fatalf("rejected adjustment must leave nothing behind: %+v", stockRepo)
	}
}

func TestCalculateTotalPCSRejectsOverflowAndBadConversion(t *testing.T) {
	for name, input := range map[string][3]int{
		"overflow":              {2_000_000_000, 0, 12},
		"pcs overflow":          {0, 3_000_000_000, 12},
		"conversion of zero":    {1, 0, 0},
		"negative pcs quantity": {1, -1, 12},
	} {
		if got, err := calculateTotalPCS(input[0], input[1], input[2]); !errors.Is(err, util.ErrInvalid) {
			t.Errorf("%s: expected invalid, got %d, %v", name, got, err)
		}
	}
}

func TestInboundCreateValidation(t *testing.T) {
	valid := dto.CreateInboundRequest{
		TrxInNo: "IN-1", WhsID: "warehouse-1", TrxInDate: "2026-06-22", TrxInSupplID: "supplier-1",
		Details: []dto.CreateInboundDetailRequest{{TrxInDProductID: "product-1", TrxInDQtyDus: 1}},
	}
	for name, test := range map[string]struct {
		change func(*dto.CreateInboundRequest)
		want   error
	}{
		"blank number":      {func(r *dto.CreateInboundRequest) { r.TrxInNo = "  " }, util.ErrInvalid},
		"bad date":          {func(r *dto.CreateInboundRequest) { r.TrxInDate = "22-06-2026" }, util.ErrInvalid},
		"no items":          {func(r *dto.CreateInboundRequest) { r.Details = nil }, util.ErrInvalid},
		"zero quantity":     {func(r *dto.CreateInboundRequest) { r.Details[0].TrxInDQtyDus = 0 }, util.ErrInvalid},
		"unknown product":   {func(r *dto.CreateInboundRequest) { r.Details[0].TrxInDProductID = "x" }, util.ErrNotFound},
		"unknown warehouse": {func(r *dto.CreateInboundRequest) { r.WhsID = "x" }, util.ErrNotFound},
		"unknown supplier":  {func(r *dto.CreateInboundRequest) { r.TrxInSupplID = "x" }, util.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			req := valid
			req.Details = slices.Clone(valid.Details)
			test.change(&req)
			stockRepo := &fakeStockRepository{}
			service := newInboundSvc(&fakeInboundRepository{}, stockRepo,
				map[string]domain.Product{"product-1": testProduct}, map[string]domain.Warehouse{"warehouse-1": testWarehouse},
				map[string]domain.Supplier{"supplier-1": testSupplier}, nil)
			if _, err := service.Create(context.Background(), domain.AuthUser{}, req); !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
			if stockRepo.beginTxCalled {
				t.Fatal("invalid input must be rejected before a transaction starts")
			}
		})
	}
}

func TestCancelRequiresReason(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{}}
	inbound := newInboundSvc(&fakeInboundRepository{headersByID: map[string]domain.InboundHeader{"trx-1": {TrxInPK: "trx-1", Status: domain.TrxStatusActive}}},
		stockRepo, nil, nil, nil, nil)
	outbound := newOutboundSvc(&fakeOutboundRepository{headersByID: map[string]domain.OutboundHeader{"trx-1": {TrxOutPK: "trx-1", Status: domain.TrxStatusActive}}},
		stockRepo, nil, nil, nil, nil)
	req := dto.CancelTransactionRequest{ID: "trx-1", Reason: "   "}
	for name, err := range map[string]error{
		"inbound":  inbound.Cancel(context.Background(), domain.AuthUser{}, req),
		"outbound": outbound.Cancel(context.Background(), domain.AuthUser{}, req),
	} {
		if !errors.Is(err, util.ErrInvalid) {
			t.Errorf("%s: expected invalid, got %v", name, err)
		}
	}
}

func newOpnameTest(balances map[string]int) (domain.StockOpnameService, *fakeStockRepository, *fakeStockOpnameRepository, *fakeStockAdjustmentRepository, *fakeAuditRepository) {
	stockRepo := &fakeStockRepository{balances: balances}
	opnameRepo := &fakeStockOpnameRepository{}
	adjustmentRepo := &fakeStockAdjustmentRepository{}
	auditRepo := &fakeAuditRepository{}
	service := NewStockOpname(opnameRepo, adjustmentRepo, &fakeAuditService{repo: auditRepo}, stockRepo,
		fakeProductRepository{twoProducts}, fakeWarehouseRepository{oneWarehouse})
	return service, stockRepo, opnameRepo, adjustmentRepo, auditRepo
}

func TestStockOpnameCorrectsOnlyDifferences(t *testing.T) {
	service, stockRepo, opnameRepo, adjustmentRepo, auditRepo := newOpnameTest(map[string]int{"product-a|warehouse-1": 10, "product-b|warehouse-1": 7})

	res, err := service.Create(context.Background(), domain.AuthUser{UserID: "user-1"}, dto.CreateStockOpnameRequest{
		OpnameNo: "OPN-1", WarehouseID: "warehouse-1",
		Items: []dto.CreateStockOpnameItemRequest{{ProductID: "product-b", CountedPcs: 7}, {ProductID: "product-a", CountedPcs: 4}},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if stockRepo.balances["product-a|warehouse-1"] != 4 || stockRepo.balances["product-b|warehouse-1"] != 7 {
		t.Fatalf("balances must equal the count, got %+v", stockRepo.balances)
	}
	if len(stockRepo.mutations) != 1 {
		t.Fatalf("expected one mutation for the only difference, got %+v", stockRepo.mutations)
	}
	mutation := stockRepo.mutations[0]
	if mutation.MutationSource != domain.MutationStockOpname || mutation.ReferenceID != res.OpnameID || mutation.QtyPcs != -6 || mutation.BalanceAfterPcs != 4 {
		t.Fatalf("mutation must point to the opname, got %+v", mutation)
	}
	if len(adjustmentRepo.headers) != 1 || adjustmentRepo.headers[0].AdjustmentNo != "OPN-1-ADJ" || len(adjustmentRepo.items) != 1 {
		t.Fatalf("expected one generated adjustment, got %+v", adjustmentRepo)
	}
	for _, item := range opnameRepo.items {
		if (item.DifferencePcs != 0) != item.AdjustmentID.Valid {
			t.Fatalf("only differing items link to the adjustment, got %+v", item)
		}
	}
	if len(auditRepo.logs) != 2 || !stockRepo.tx.committed {
		t.Fatalf("expected two audit logs in a committed transaction, got %+v", auditRepo.logs)
	}
}

func TestStockOpnameWithoutDifferencesCreatesNoAdjustment(t *testing.T) {
	service, stockRepo, opnameRepo, adjustmentRepo, _ := newOpnameTest(map[string]int{"product-a|warehouse-1": 10})
	_, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateStockOpnameRequest{
		OpnameNo: "OPN-1", WarehouseID: "warehouse-1", Items: []dto.CreateStockOpnameItemRequest{{ProductID: "product-a", CountedPcs: 10}},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if len(opnameRepo.items) != 1 || len(adjustmentRepo.headers) != 0 || len(stockRepo.mutations) != 0 {
		t.Fatalf("a matching count must only be recorded, got %+v %+v", adjustmentRepo, stockRepo.mutations)
	}
}

func TestStockOpnameRejectsInvalidCounts(t *testing.T) {
	for name, items := range map[string][]dto.CreateStockOpnameItemRequest{
		"no items":          nil,
		"negative count":    {{ProductID: "product-a", CountedPcs: -1}},
		"duplicate product": {{ProductID: "product-a", CountedPcs: 1}, {ProductID: "product-a", CountedPcs: 2}},
	} {
		service, stockRepo, _, _, _ := newOpnameTest(nil)
		_, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateStockOpnameRequest{OpnameNo: "OPN-1", WarehouseID: "warehouse-1", Items: items})
		if !errors.Is(err, util.ErrInvalid) || stockRepo.beginTxCalled {
			t.Errorf("%s: expected invalid before any transaction, got %v", name, err)
		}
	}
}

func TestStockIndexReportsStatus(t *testing.T) {
	repo := &fakeStockRepository{stockRows: []dto.StockData{
		{ProductID: "empty", TotalPcs: 0}, {ProductID: "low", TotalPcs: 5, MinStockPcs: 5}, {ProductID: "safe", TotalPcs: 6, MinStockPcs: 5},
	}}
	rows, _, err := NewStockService(repo).Index(context.Background(), dto.StockFilter{WarehouseID: "warehouse-1"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.stockFilter.WarehouseID != "warehouse-1" {
		t.Fatalf("filter was not passed on: %+v", repo.stockFilter)
	}
	want := []string{domain.StockStatusEmpty, domain.StockStatusLow, domain.StockStatusSafe}
	for index, status := range want {
		if rows[index].StockStatus != status {
			t.Errorf("%s: got status %s, want %s", rows[index].ProductID, rows[index].StockStatus, status)
		}
	}
}

func TestDateRangeValidation(t *testing.T) {
	service := NewStockService(&fakeStockRepository{})
	for name, filter := range map[string]dto.StockMutationFilter{
		"reversed":  {StartDate: "2026-02-01", EndDate: "2026-01-01"},
		"malformed": {StartDate: "01/02/2026"},
	} {
		if _, err := service.Mutations(context.Background(), filter); !errors.Is(err, util.ErrInvalid) {
			t.Errorf("%s: expected invalid, got %v", name, err)
		}
	}
}

func TestMasterDataNamesAreTrimmedAndRequired(t *testing.T) {
	repo := &supplierServiceTestRepository{}
	transactions := &fakeTransactionManager{}
	service := NewSupplier(repo, transactions, &noopAuditService{})
	if _, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateSupplierRequest{SupplierName: "   "}); !errors.Is(err, util.ErrInvalid) {
		t.Fatalf("expected invalid for a blank name, got %v", err)
	}
	created, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateSupplierRequest{SupplierName: "  PT Maju  "})
	if err != nil || created.SupplierName != "PT Maju" {
		t.Fatalf("expected a trimmed name, got %+v, %v", created, err)
	}
}

func TestMasterDataChangeRollsBackWhenAuditFails(t *testing.T) {
	transactions := &fakeTransactionManager{}
	service := NewWarehouse(&warehouseServiceTestRepository{}, transactions, &fakeAuditService{repo: &fakeAuditRepository{fail: true}})
	_, err := service.Create(context.Background(), domain.AuthUser{}, dto.CreateWarehouseRequest{WarehouseName: "Gudang"})
	if err == nil || transactions.tx.committed || !transactions.tx.rolledBack {
		t.Fatalf("expected rollback, got err=%v tx=%+v", err, transactions.tx)
	}
}

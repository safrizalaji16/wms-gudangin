package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"testing"
)

type supplierServiceTestRepository struct {
	suppliers    map[string]domain.Supplier
	searchFilter dto.ListRequest
}

func (r *supplierServiceTestRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Supplier, int, error) {
	r.searchFilter = filter
	result := make([]domain.Supplier, 0, len(r.suppliers))
	for _, supplier := range r.suppliers {
		result = append(result, supplier)
	}
	return result, len(result), nil
}

func (r *supplierServiceTestRepository) GetByID(ctx context.Context, id string) (domain.Supplier, error) {
	return r.suppliers[id], nil
}

func (r *supplierServiceTestRepository) Create(ctx context.Context, _ domain.Transaction, supplier *domain.Supplier) error {
	if r.suppliers == nil {
		r.suppliers = map[string]domain.Supplier{}
	}
	r.suppliers[supplier.SupplierPK] = *supplier
	return nil
}

func (r *supplierServiceTestRepository) Update(ctx context.Context, _ domain.Transaction, supplier *domain.Supplier) error {
	r.suppliers[supplier.SupplierPK] = *supplier
	return nil
}

func (r *supplierServiceTestRepository) Delete(ctx context.Context, _ domain.Transaction, id string) error {
	delete(r.suppliers, id)
	return nil
}

type customerServiceTestRepository struct {
	customers    map[string]domain.Customer
	searchFilter dto.ListRequest
}

func (r *customerServiceTestRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Customer, int, error) {
	r.searchFilter = filter
	result := make([]domain.Customer, 0, len(r.customers))
	for _, customer := range r.customers {
		result = append(result, customer)
	}
	return result, len(result), nil
}

func (r *customerServiceTestRepository) GetByID(ctx context.Context, id string) (domain.Customer, error) {
	return r.customers[id], nil
}

func (r *customerServiceTestRepository) Create(ctx context.Context, _ domain.Transaction, customer *domain.Customer) error {
	if r.customers == nil {
		r.customers = map[string]domain.Customer{}
	}
	r.customers[customer.CustomerPK] = *customer
	return nil
}

func (r *customerServiceTestRepository) Update(ctx context.Context, _ domain.Transaction, customer *domain.Customer) error {
	r.customers[customer.CustomerPK] = *customer
	return nil
}

func (r *customerServiceTestRepository) Delete(ctx context.Context, _ domain.Transaction, id string) error {
	delete(r.customers, id)
	return nil
}

type warehouseServiceTestRepository struct {
	warehouses   map[string]domain.Warehouse
	searchFilter dto.ListRequest
}

func (r *warehouseServiceTestRepository) GetAll(ctx context.Context, filter dto.ListRequest) ([]domain.Warehouse, int, error) {
	r.searchFilter = filter
	result := make([]domain.Warehouse, 0, len(r.warehouses))
	for _, warehouse := range r.warehouses {
		result = append(result, warehouse)
	}
	return result, len(result), nil
}

func (r *warehouseServiceTestRepository) GetByID(ctx context.Context, id string) (domain.Warehouse, error) {
	return r.warehouses[id], nil
}

func (r *warehouseServiceTestRepository) Create(ctx context.Context, _ domain.Transaction, warehouse *domain.Warehouse) error {
	if r.warehouses == nil {
		r.warehouses = map[string]domain.Warehouse{}
	}
	r.warehouses[warehouse.WarehousePK] = *warehouse
	return nil
}

func (r *warehouseServiceTestRepository) Update(ctx context.Context, _ domain.Transaction, warehouse *domain.Warehouse) error {
	r.warehouses[warehouse.WarehousePK] = *warehouse
	return nil
}

func (r *warehouseServiceTestRepository) Delete(ctx context.Context, _ domain.Transaction, id string) error {
	delete(r.warehouses, id)
	return nil
}

type recordingAuditService struct {
	logs []string
	err  error
}

func (s *recordingAuditService) Log(_ context.Context, _ domain.Transaction, _ domain.AuthUser, action, entity, entityID, description string) error {
	if s.err != nil {
		return s.err
	}
	s.logs = append(s.logs, action+":"+entity+":"+entityID+":"+description)
	return nil
}

func TestSupplierServiceIndexPassesSearchAndPaginationToRepository(t *testing.T) {
	repo := &supplierServiceTestRepository{suppliers: map[string]domain.Supplier{
		"supplier-1": {SupplierPK: "supplier-1", SupplierName: "Supplier One"},
	}}
	service := NewSupplier(repo, &fakeTransactionManager{}, &noopAuditService{})

	rows, meta, err := service.Index(context.Background(), dto.ListRequest{Search: "supplier", Page: 2, Limit: 25})
	if err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if len(rows) != 1 || rows[0].SupplierPK != "supplier-1" {
		t.Fatalf("unexpected supplier rows: %+v", rows)
	}
	if meta.Page != 2 || meta.Limit != 25 || meta.Total != 1 {
		t.Fatalf("unexpected pagination meta: %+v", meta)
	}
	if repo.searchFilter.Search != "supplier" || repo.searchFilter.Page != 2 || repo.searchFilter.Limit != 25 {
		t.Fatalf("expected list filter to be passed to repository, got %+v", repo.searchFilter)
	}
}

func TestSupplierServiceCreatePersistsAndAuditsSupplier(t *testing.T) {
	repo := &supplierServiceTestRepository{}
	audit := &recordingAuditService{}
	service := NewSupplier(repo, &fakeTransactionManager{}, audit)

	created, err := service.Create(context.Background(), domain.AuthUser{UserID: "admin"}, dto.CreateSupplierRequest{SupplierName: "Supplier One"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.SupplierPK == "" || created.SupplierName != "Supplier One" {
		t.Fatalf("unexpected created supplier: %+v", created)
	}
	if _, ok := repo.suppliers[created.SupplierPK]; !ok {
		t.Fatalf("expected supplier to be persisted, repo=%+v", repo.suppliers)
	}
	if len(audit.logs) != 1 {
		t.Fatalf("expected one audit log, got %+v", audit.logs)
	}
}

func TestSupplierServiceUpdateAndDeleteRejectMissingSupplier(t *testing.T) {
	service := NewSupplier(&supplierServiceTestRepository{suppliers: map[string]domain.Supplier{}}, &fakeTransactionManager{}, &noopAuditService{})

	if err := service.Update(context.Background(), domain.AuthUser{}, dto.UpdateSupplierRequest{SupplierPK: "missing", SupplierName: "Updated"}); !errors.Is(err, util.ErrNotFound) {
		t.Fatalf("expected update not found, got %v", err)
	}
	if err := service.Delete(context.Background(), domain.AuthUser{}, "missing"); !errors.Is(err, util.ErrNotFound) {
		t.Fatalf("expected delete not found, got %v", err)
	}
}

func TestCustomerServiceIndexPassesSearchAndPaginationToRepository(t *testing.T) {
	repo := &customerServiceTestRepository{customers: map[string]domain.Customer{
		"customer-1": {CustomerPK: "customer-1", CustomerName: "Customer One"},
	}}
	service := NewCustomer(repo, &fakeTransactionManager{}, &noopAuditService{})

	rows, meta, err := service.Index(context.Background(), dto.ListRequest{Search: "customer", Page: 3, Limit: 15})
	if err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if len(rows) != 1 || rows[0].CustomerPK != "customer-1" {
		t.Fatalf("unexpected customer rows: %+v", rows)
	}
	if meta.Page != 3 || meta.Limit != 15 || meta.Total != 1 {
		t.Fatalf("unexpected pagination meta: %+v", meta)
	}
	if repo.searchFilter.Search != "customer" || repo.searchFilter.Page != 3 || repo.searchFilter.Limit != 15 {
		t.Fatalf("expected list filter to be passed to repository, got %+v", repo.searchFilter)
	}
}

func TestCustomerServiceCreatePersistsAndAuditsCustomer(t *testing.T) {
	repo := &customerServiceTestRepository{}
	audit := &recordingAuditService{}
	service := NewCustomer(repo, &fakeTransactionManager{}, audit)

	created, err := service.Create(context.Background(), domain.AuthUser{UserID: "admin"}, dto.CreateCustomerRequest{CustomerName: "Customer One"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.CustomerPK == "" || created.CustomerName != "Customer One" {
		t.Fatalf("unexpected created customer: %+v", created)
	}
	if _, ok := repo.customers[created.CustomerPK]; !ok {
		t.Fatalf("expected customer to be persisted, repo=%+v", repo.customers)
	}
	if len(audit.logs) != 1 {
		t.Fatalf("expected one audit log, got %+v", audit.logs)
	}
}

func TestCustomerServiceUpdateAndDeleteRejectMissingCustomer(t *testing.T) {
	service := NewCustomer(&customerServiceTestRepository{customers: map[string]domain.Customer{}}, &fakeTransactionManager{}, &noopAuditService{})

	if err := service.Update(context.Background(), domain.AuthUser{}, dto.UpdateCustomerRequest{CustomerPK: "missing", CustomerName: "Updated"}); !errors.Is(err, util.ErrNotFound) {
		t.Fatalf("expected update not found, got %v", err)
	}
	if err := service.Delete(context.Background(), domain.AuthUser{}, "missing"); !errors.Is(err, util.ErrNotFound) {
		t.Fatalf("expected delete not found, got %v", err)
	}
}

func TestWarehouseServiceIndexPassesSearchAndPaginationToRepository(t *testing.T) {
	repo := &warehouseServiceTestRepository{warehouses: map[string]domain.Warehouse{
		"warehouse-1": {WarehousePK: "warehouse-1", WarehouseName: "Warehouse One"},
	}}
	service := NewWarehouse(repo, &fakeTransactionManager{}, &noopAuditService{})

	rows, meta, err := service.Index(context.Background(), dto.ListRequest{Search: "warehouse", Page: 4, Limit: 30})
	if err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if len(rows) != 1 || rows[0].WarehousePK != "warehouse-1" {
		t.Fatalf("unexpected warehouse rows: %+v", rows)
	}
	if meta.Page != 4 || meta.Limit != 30 || meta.Total != 1 {
		t.Fatalf("unexpected pagination meta: %+v", meta)
	}
	if repo.searchFilter.Search != "warehouse" || repo.searchFilter.Page != 4 || repo.searchFilter.Limit != 30 {
		t.Fatalf("expected list filter to be passed to repository, got %+v", repo.searchFilter)
	}
}

func TestWarehouseServiceCreatePersistsAndAuditsWarehouse(t *testing.T) {
	repo := &warehouseServiceTestRepository{}
	audit := &recordingAuditService{}
	service := NewWarehouse(repo, &fakeTransactionManager{}, audit)

	created, err := service.Create(context.Background(), domain.AuthUser{UserID: "admin"}, dto.CreateWarehouseRequest{WarehouseName: "Warehouse One"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.WarehousePK == "" || created.WarehouseName != "Warehouse One" {
		t.Fatalf("unexpected created warehouse: %+v", created)
	}
	if _, ok := repo.warehouses[created.WarehousePK]; !ok {
		t.Fatalf("expected warehouse to be persisted, repo=%+v", repo.warehouses)
	}
	if len(audit.logs) != 1 {
		t.Fatalf("expected one audit log, got %+v", audit.logs)
	}
}

func TestWarehouseServiceUpdateAndDeleteRejectMissingWarehouse(t *testing.T) {
	service := NewWarehouse(&warehouseServiceTestRepository{warehouses: map[string]domain.Warehouse{}}, &fakeTransactionManager{}, &noopAuditService{})

	if err := service.Update(context.Background(), domain.AuthUser{}, dto.UpdateWarehouseRequest{WarehousePK: "missing", WarehouseName: "Updated"}); !errors.Is(err, util.ErrNotFound) {
		t.Fatalf("expected update not found, got %v", err)
	}
	if err := service.Delete(context.Background(), domain.AuthUser{}, "missing"); !errors.Is(err, util.ErrNotFound) {
		t.Fatalf("expected delete not found, got %v", err)
	}
}

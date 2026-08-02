package service

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type fakeAuthRepository struct {
	user        domain.User
	role        domain.Role
	createdUser domain.User
}

func (r fakeAuthRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	if r.user.Email != email {
		return domain.User{}, nil
	}
	return r.user, nil
}

func (r fakeAuthRepository) GetRoleByCode(ctx context.Context, roleCode string) (domain.Role, error) {
	if r.role.RoleCode != roleCode {
		return domain.Role{}, nil
	}
	return r.role, nil
}

func (r fakeAuthRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	r.createdUser = user
	return user, nil
}

type fakeAuditRepository struct {
	logs []domain.AuditLog
	fail bool
}

func (r *fakeAuditRepository) Create(ctx context.Context, tx domain.Transaction, log domain.AuditLog) error {
	if r.fail {
		return errors.New("audit insert failed")
	}
	r.logs = append(r.logs, log)
	return nil
}

// fakeAuditService wraps fakeAuditRepository to satisfy domain.AuditService.
type fakeAuditService struct {
	repo *fakeAuditRepository
}

func (s *fakeAuditService) Log(ctx context.Context, tx domain.Transaction, user domain.AuthUser, action string, entityType string, entityID string, description string) error {
	return s.repo.Create(ctx, tx, domain.AuditLog{
		Action:      action,
		EntityType:  entityType,
		EntityID:    nullableString(entityID),
		UserID:      nullableString(user.UserID),
		Description: description,
	})
}

type fakeStockAdjustmentRepository struct {
	headers []domain.StockAdjustment
	items   []domain.StockAdjustmentItem
}

func (r *fakeStockAdjustmentRepository) CreateHeader(ctx context.Context, tx domain.Transaction, adjustment domain.StockAdjustment) error {
	r.headers = append(r.headers, adjustment)
	return nil
}

func (r *fakeStockAdjustmentRepository) CreateItem(ctx context.Context, tx domain.Transaction, item domain.StockAdjustmentItem) error {
	r.items = append(r.items, item)
	return nil
}

func (r *fakeStockAdjustmentRepository) GetAll(ctx context.Context, filter dto.HistoryFilter) ([]domain.StockAdjustment, int, error) {
	return r.headers, len(r.headers), nil
}

func (r *fakeStockAdjustmentRepository) GetByID(ctx context.Context, id string) (domain.StockAdjustment, error) {
	for _, header := range r.headers {
		if header.AdjustmentPK == id {
			return header, nil
		}
	}
	return domain.StockAdjustment{}, nil
}

func (r *fakeStockAdjustmentRepository) GetItemsByAdjustmentID(ctx context.Context, adjustmentID string) ([]domain.StockAdjustmentItem, error) {
	var result []domain.StockAdjustmentItem
	for _, item := range r.items {
		if item.AdjustmentID == adjustmentID {
			result = append(result, item)
		}
	}
	return result, nil
}

type fakeStockOpnameRepository struct {
	headers []domain.StockOpname
	items   []domain.StockOpnameItem
}

func (r *fakeStockOpnameRepository) CreateHeader(ctx context.Context, tx domain.Transaction, opname domain.StockOpname) error {
	r.headers = append(r.headers, opname)
	return nil
}

func (r *fakeStockOpnameRepository) CreateItem(ctx context.Context, tx domain.Transaction, item domain.StockOpnameItem) error {
	r.items = append(r.items, item)
	return nil
}

func (r *fakeStockOpnameRepository) GetAll(ctx context.Context, filter dto.HistoryFilter) ([]domain.StockOpname, int, error) {
	return r.headers, len(r.headers), nil
}

func (r *fakeStockOpnameRepository) GetByID(ctx context.Context, id string) (domain.StockOpname, error) {
	for _, header := range r.headers {
		if header.OpnamePK == id {
			return header, nil
		}
	}
	return domain.StockOpname{}, nil
}

func (r *fakeStockOpnameRepository) GetItemsByOpnameID(ctx context.Context, opnameID string) ([]domain.StockOpnameItem, error) {
	var result []domain.StockOpnameItem
	for _, item := range r.items {
		if item.OpnameID == opnameID {
			result = append(result, item)
		}
	}
	return result, nil
}

func TestLoginSuccessAndJWTValidation(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("bcrypt failed: %v", err)
	}

	authService := NewAuth(fakeAuthRepository{user: domain.User{
		UserPK:       "user-1",
		Name:         "Owner",
		Email:        "owner@example.com",
		PasswordHash: string(passwordHash),
		RoleCode:     domain.RoleOwner,
		IsActive:     true,
	}}, &noopAuditService{}, "test-secret", 24*time.Hour)

	res, err := authService.Login(context.Background(), dto.LoginRequest{Email: "owner@example.com", Password: "secret"})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if res.Token == "" {
		t.Fatal("expected token")
	}

	authUser, err := ValidateToken("test-secret", res.Token)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}
	if authUser.UserID != "user-1" || authUser.Role != domain.RoleOwner {
		t.Fatalf("unexpected auth user: %+v", authUser)
	}
}

func TestLoginFailure(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("bcrypt failed: %v", err)
	}

	authService := NewAuth(fakeAuthRepository{user: domain.User{
		UserPK:       "user-1",
		Email:        "owner@example.com",
		PasswordHash: string(passwordHash),
		RoleCode:     domain.RoleOwner,
		IsActive:     true,
	}}, &noopAuditService{}, "test-secret", 24*time.Hour)

	_, err = authService.Login(context.Background(), dto.LoginRequest{Email: "owner@example.com", Password: "wrong"})
	if !errors.Is(err, util.ErrUnauthorized) {
		t.Fatalf("expected unauthorized error, got %v", err)
	}
}

func TestPermissionChecks(t *testing.T) {
	if !CanAccess(domain.RoleOwner, domain.RoleWarehouseStaff) {
		t.Fatal("owner should access every protected role")
	}
	if !CanAccess(domain.RoleWarehouseStaff, domain.RoleWarehouseStaff) {
		t.Fatal("warehouse staff should access warehouse staff route")
	}
	if CanAccess(domain.RoleWarehouseStaff, domain.RoleAdmin) {
		t.Fatal("warehouse staff should not access admin route")
	}
}

func TestStockAdjustmentCreatesMutationAndAudit(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 10}}
	adjustmentRepo := &fakeStockAdjustmentRepository{}
	auditRepo := &fakeAuditRepository{}
	auditSvc := &fakeAuditService{repo: auditRepo}
	service := NewStockAdjustment(
		adjustmentRepo,
		auditSvc,
		stockRepo,
		fakeProductRepository{products: map[string]domain.Product{"product-1": {ProductPK: "product-1"}}},
		fakeWarehouseRepository{warehouses: map[string]domain.Warehouse{"warehouse-1": {WarehousePK: "warehouse-1"}}},
	)

	res, err := service.Create(context.Background(), domain.AuthUser{UserID: "user-1", Role: domain.RoleWarehouseStaff}, dto.CreateStockAdjustmentRequest{
		AdjustmentNo: "ADJ-001",
		WarehouseID:  "warehouse-1",
		Items: []dto.CreateStockAdjustmentItemRequest{
			{ProductID: "product-1", QtyPcs: 5},
		},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if res.AdjustmentID == "" {
		t.Fatal("expected adjustment id")
	}
	if got := stockRepo.balances["product-1|warehouse-1"]; got != 15 {
		t.Fatalf("expected balance 15, got %d", got)
	}
	if len(stockRepo.mutations) != 1 || stockRepo.mutations[0].QtyPcs != 5 {
		t.Fatalf("expected one adjustment mutation qty 5, got %+v", stockRepo.mutations)
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].Action != domain.AuditStock {
		t.Fatalf("expected one stock audit log, got %+v", auditRepo.logs)
	}
	if !stockRepo.tx.committed || stockRepo.tx.rolledBack {
		t.Fatalf("expected commit without rollback, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

func TestStockAdjustmentRollsBackWhenAuditFails(t *testing.T) {
	stockRepo := &fakeStockRepository{balances: map[string]int{"product-1|warehouse-1": 10}}
	service := NewStockAdjustment(
		&fakeStockAdjustmentRepository{},
		&fakeAuditService{repo: &fakeAuditRepository{fail: true}},
		stockRepo,
		fakeProductRepository{products: map[string]domain.Product{"product-1": {ProductPK: "product-1"}}},
		fakeWarehouseRepository{warehouses: map[string]domain.Warehouse{"warehouse-1": {WarehousePK: "warehouse-1"}}},
	)

	_, err := service.Create(context.Background(), domain.AuthUser{UserID: "user-1", Role: domain.RoleWarehouseStaff}, dto.CreateStockAdjustmentRequest{
		AdjustmentNo: "ADJ-001",
		WarehouseID:  "warehouse-1",
		Items: []dto.CreateStockAdjustmentItemRequest{
			{ProductID: "product-1", QtyPcs: 5},
		},
	})
	if err == nil {
		t.Fatal("expected audit failure")
	}
	if !stockRepo.tx.rolledBack || stockRepo.tx.committed {
		t.Fatalf("expected rollback without commit, got commit=%v rollback=%v", stockRepo.tx.committed, stockRepo.tx.rolledBack)
	}
}

func TestStockAdjustmentHistoryListAndShow(t *testing.T) {
	adjustmentRepo := &fakeStockAdjustmentRepository{
		headers: []domain.StockAdjustment{
			{AdjustmentPK: "adj-1", AdjustmentNo: "ADJ-001", WarehouseID: "warehouse-1", Note: "cycle count"},
		},
		items: []domain.StockAdjustmentItem{
			{AdjustmentItemPK: "adj-item-1", AdjustmentID: "adj-1", ProductID: "product-1", QtyPcs: 3, BalanceAfterPcs: 13},
		},
	}
	service := NewStockAdjustment(
		adjustmentRepo,
		&noopAuditService{},
		&fakeStockRepository{},
		fakeProductRepository{},
		fakeWarehouseRepository{},
	)

	list, err := service.Index(context.Background(), dto.HistoryFilter{Page: 1, Limit: 10, WarehouseID: "warehouse-1"})
	if err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if list.Total != 1 || list.TotalPages != 1 || len(list.Items) != 1 {
		t.Fatalf("unexpected adjustment history payload: %+v", list)
	}

	detail, err := service.Show(context.Background(), "adj-1")
	if err != nil {
		t.Fatalf("Show returned error: %v", err)
	}
	if detail.AdjustmentID != "adj-1" || len(detail.Items) != 1 || detail.Items[0].QtyPcs != 3 {
		t.Fatalf("unexpected adjustment detail: %+v", detail)
	}
}

func TestStockOpnameHistoryListAndShow(t *testing.T) {
	opnameRepo := &fakeStockOpnameRepository{
		headers: []domain.StockOpname{
			{OpnamePK: "opname-1", OpnameNo: "OPN-001", WarehouseID: "warehouse-1", Status: "RECONCILED"},
		},
		items: []domain.StockOpnameItem{
			{OpnameItemPK: "opname-item-1", OpnameID: "opname-1", ProductID: "product-1", SystemPcs: 10, CountedPcs: 12, DifferencePcs: 2},
		},
	}
	service := NewStockOpname(
		opnameRepo,
		&fakeStockAdjustmentRepository{},
		&noopAuditService{},
		&fakeStockRepository{},
		fakeProductRepository{},
		fakeWarehouseRepository{},
	)

	list, err := service.Index(context.Background(), dto.HistoryFilter{Page: 1, Limit: 10, WarehouseID: "warehouse-1"})
	if err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if list.Total != 1 || list.TotalPages != 1 || len(list.Items) != 1 {
		t.Fatalf("unexpected opname history payload: %+v", list)
	}

	detail, err := service.Show(context.Background(), "opname-1")
	if err != nil {
		t.Fatalf("Show returned error: %v", err)
	}
	if detail.OpnameID != "opname-1" || len(detail.Items) != 1 || detail.Items[0].DifferencePcs != 2 {
		t.Fatalf("unexpected opname detail: %+v", detail)
	}
}

func TestMasterDataAuditLogging(t *testing.T) {
	auditRepo := &fakeAuditRepository{}
	auditSvc := &fakeAuditService{repo: auditRepo}
	auth := domain.AuthUser{UserID: "admin-1", Role: domain.RoleAdmin}
	supplierRepo := fakeSupplierRepository{suppliers: map[string]domain.Supplier{"supplier-1": {SupplierPK: "supplier-1", SupplierName: "Supplier"}}}
	service := NewSupplier(supplierRepo, auditSvc)

	if _, err := service.Create(context.Background(), auth, dto.CreateSupplierRequest{SupplierName: "Supplier"}); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if err := service.Update(context.Background(), auth, dto.UpdateSupplierRequest{SupplierPK: "supplier-1", SupplierName: "Supplier Updated"}); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if err := service.Delete(context.Background(), auth, "supplier-1"); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	if len(auditRepo.logs) != 3 {
		t.Fatalf("expected three audit logs, got %+v", auditRepo.logs)
	}
	if auditRepo.logs[0].Action != domain.AuditCreate || auditRepo.logs[1].Action != domain.AuditUpdate || auditRepo.logs[2].Action != domain.AuditDelete {
		t.Fatalf("unexpected audit actions: %+v", auditRepo.logs)
	}
	if auditRepo.logs[0].EntityType != "supplier" || auditRepo.logs[0].UserID.String != "admin-1" {
		t.Fatalf("unexpected audit metadata: %+v", auditRepo.logs[0])
	}
}

func TestUserCreationAuditLogging(t *testing.T) {
	auditRepo := &fakeAuditRepository{}
	service := NewAuth(fakeAuthRepository{role: domain.Role{RolePK: "role-1", RoleCode: domain.RoleAdmin}}, &fakeAuditService{repo: auditRepo}, "test-secret", 24*time.Hour)

	user, err := service.CreateUser(context.Background(), domain.AuthUser{UserID: "owner-1", Role: domain.RoleOwner}, dto.CreateUserRequest{
		Name:     "Admin",
		Email:    "admin@example.com",
		Password: "secret",
		RoleCode: domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("CreateUser returned error: %v", err)
	}
	if user.UserID == "" {
		t.Fatal("expected created user id")
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].Action != domain.AuditCreate || auditRepo.logs[0].EntityType != "user" {
		t.Fatalf("unexpected user audit logs: %+v", auditRepo.logs)
	}
	if auditRepo.logs[0].UserID.String != "owner-1" {
		t.Fatalf("expected acting user in audit log, got %+v", auditRepo.logs[0])
	}
}

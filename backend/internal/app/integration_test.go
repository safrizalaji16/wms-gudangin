package app

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/repository"
	"backend/internal/service"
	"backend/internal/testdb"
	"backend/internal/util"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const password = "rahasia-123"

var timestampFields = regexp.MustCompile(`"((?:\w+At)|(?:trx(?:In|Out)Date))":"[^"]*"`)

// testServer drives the real application over HTTP on a real database.
type testServer struct {
	t      *testing.T
	app    *fiber.App
	db     *sql.DB
	tokens map[string]string
}

type reply struct {
	status  int
	message string
	data    json.RawMessage
	body    []byte
	header  func(string) string
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	db := testdb.New(t)
	app, err := New(testConfig(), db)
	if err != nil {
		t.Fatal(err)
	}
	server := &testServer{t: t, app: app, db: db, tokens: map[string]string{}}
	// A cheap hash keeps the setup fast. TestAccountLifecycle creates its users
	// through the application, with the real cost.
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for role, email := range map[string]string{domain.RoleOwner: "owner@example.com", domain.RoleAdmin: "admin@example.com", domain.RoleWarehouseStaff: "staff@example.com"} {
		_, err := db.Exec(`INSERT INTO users (user_pk, role_id, name, email, password_hash, is_active)
			SELECT $1::uuid, role_pk, $2::text, $3, $4, TRUE FROM roles WHERE role_code = $2::text`, uuid.NewString(), role, email, string(hash))
		if err != nil {
			t.Fatal(err)
		}
		server.login(role, email, password)
	}
	return server
}

func (s *testServer) send(role string, method string, path string, body any) reply {
	s.t.Helper()
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			s.t.Error(err)
			return reply{}
		}
		payload = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, payload)
	req.Header.Set("Content-Type", "application/json")
	if role != "" {
		req.Header.Set("Authorization", "Bearer "+s.tokens[role])
	}
	res, err := s.app.Test(req, 20000)
	if err != nil {
		s.t.Errorf("%s %s: %v", method, path, err)
		return reply{}
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		s.t.Error(err)
	}
	var envelope struct {
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(content, &envelope) // Reports are not JSON.
	return reply{status: res.StatusCode, message: envelope.Message, data: envelope.Data, body: content, header: res.Header.Get}
}

func (s *testServer) expect(status int, role string, method string, path string, body any) reply {
	s.t.Helper()
	res := s.send(role, method, path, body)
	if res.status != status {
		s.t.Fatalf("%s %s as %s: status %d, want %d (%s)", method, path, role, res.status, status, res.body)
	}
	return res
}

func (s *testServer) login(role string, email string, secret string) {
	s.t.Helper()
	res := s.expect(200, "", "POST", "/api/auth/login", map[string]any{"email": email, "password": secret})
	s.tokens[role] = decode[dto.LoginResponse](s.t, res).Token
}

func decode[T any](t *testing.T, res reply) T {
	t.Helper()
	var value T
	// Timestamps only need to be written by the server, so read them as null.
	raw := timestampFields.ReplaceAll(res.data, []byte(`"$1":null`))
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode %s: %v", res.data, err)
	}
	return value
}

type masterData struct{ product, otherProduct, warehouse, otherWarehouse, supplier, customer string }

func (s *testServer) createMasterData() masterData {
	s.t.Helper()
	create := func(path string, key string, body map[string]any) string {
		res := s.expect(201, domain.RoleAdmin, "POST", path, body)
		return decode[map[string]any](s.t, res)[key].(string)
	}
	return masterData{
		product:        create("/api/products", "productPK", map[string]any{"sku": "SKU-1", "productName": "Air Mineral", "pcsPerDus": 12, "minStockPcs": 20}),
		otherProduct:   create("/api/products", "productPK", map[string]any{"sku": "SKU-2", "productName": "Beras 5kg", "pcsPerDus": 4}),
		warehouse:      create("/api/warehouses", "warehousePK", map[string]any{"warehouseName": "Gudang Pusat"}),
		otherWarehouse: create("/api/warehouses", "warehousePK", map[string]any{"warehouseName": "Gudang Cabang"}),
		supplier:       create("/api/suppliers", "supplierPK", map[string]any{"supplierName": "PT Maju"}),
		customer:       create("/api/customers", "customerPK", map[string]any{"customerName": "Toko Jaya"}),
	}
}

func inboundBody(m masterData, number string, dus int, pcs int) map[string]any {
	return map[string]any{
		"trxInNo": number, "whsId": m.warehouse, "trxInDate": "2026-06-22", "trxInSupplId": m.supplier,
		"details": []map[string]any{{"trxInDProductId": m.product, "trxInDQtyDus": dus, "trxInDQtyPcs": pcs}},
	}
}

func outboundBody(m masterData, number string, dus int, pcs int) map[string]any {
	return map[string]any{
		"trxOutNo": number, "whsId": m.warehouse, "trxOutDate": "2026-06-22", "trxOutSupplId": m.customer,
		"details": []map[string]any{{"trxOutDProductId": m.product, "trxOutDQtyDus": dus, "trxOutDQtyPcs": pcs}},
	}
}

func (s *testServer) balance(product string, warehouse string) int {
	s.t.Helper()
	var total int
	err := s.db.QueryRow("SELECT COALESCE(SUM(total_pcs), 0) FROM stocks WHERE product_id = $1 AND warehouse_id = $2", product, warehouse).Scan(&total)
	if err != nil {
		s.t.Fatal(err)
	}
	return total
}

// assertLedgerMatchesStock checks the core promise of the system: every balance
// is explained by its mutations.
func (s *testServer) assertLedgerMatchesStock() {
	s.t.Helper()
	var mismatches int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM stocks s
		FULL JOIN (SELECT product_id, warehouse_id, SUM(qty_pcs) AS total FROM stock_mutations GROUP BY 1, 2) m USING (product_id, warehouse_id)
		WHERE COALESCE(s.total_pcs, 0) <> COALESCE(m.total, 0)`).Scan(&mismatches)
	if err != nil {
		s.t.Fatal(err)
	}
	if mismatches != 0 {
		s.t.Fatalf("%d balances differ from the sum of their mutations", mismatches)
	}
}

func TestInventoryLifecycle(t *testing.T) {
	s := newTestServer(t)
	m := s.createMasterData()
	staff, admin := domain.RoleWarehouseStaff, domain.RoleAdmin

	inbound := decode[dto.InboundHeaderData](t, s.expect(201, staff, "POST", "/api/inbound", inboundBody(m, "IN-1", 5, 3)))
	if s.balance(m.product, m.warehouse) != 63 || inbound.WarehouseName != "Gudang Pusat" || inbound.Details[0].TotalPcs != 63 {
		t.Fatalf("unexpected inbound result: %+v", inbound)
	}
	outbound := decode[dto.OutboundHeaderData](t, s.expect(201, staff, "POST", "/api/outbound", outboundBody(m, "OUT-1", 2, 0)))
	if s.balance(m.product, m.warehouse) != 39 {
		t.Fatalf("balance after outbound: %d", s.balance(m.product, m.warehouse))
	}

	oversell := s.expect(409, staff, "POST", "/api/outbound", outboundBody(m, "OUT-2", 10, 0))
	if !strings.Contains(oversell.message, "SKU-1 Air Mineral") || !strings.Contains(oversell.message, "39 pcs") {
		t.Errorf("oversell message does not help the user: %q", oversell.message)
	}
	duplicate := s.expect(409, staff, "POST", "/api/inbound", inboundBody(m, "IN-1", 1, 0))
	if duplicate.message != "Nomor barang masuk sudah dipakai" {
		t.Errorf("unexpected duplicate message: %q", duplicate.message)
	}
	// Goods that already left cannot be un-received.
	s.expect(409, admin, "POST", "/api/inbound/"+inbound.TrxInPK+"/cancel", map[string]any{"reason": "salah input"})
	if s.balance(m.product, m.warehouse) != 39 {
		t.Fatal("rejected operations must not change stock")
	}

	s.expect(400, admin, "POST", "/api/outbound/"+outbound.TrxOutPK+"/cancel", map[string]any{})
	s.expect(200, admin, "POST", "/api/outbound/"+outbound.TrxOutPK+"/cancel", map[string]any{"reason": "pelanggan batal"})
	s.expect(409, admin, "POST", "/api/outbound/"+outbound.TrxOutPK+"/cancel", map[string]any{"reason": "dua kali"})
	cancelled := s.expect(200, staff, "GET", "/api/outbound/"+outbound.TrxOutPK, nil)
	if decode[dto.OutboundHeaderData](t, cancelled).CancellationReason != "pelanggan batal" || strings.Contains(string(cancelled.data), `"cancelledAt":null`) {
		t.Errorf("cancellation details are missing: %s", cancelled.data)
	}
	if s.balance(m.product, m.warehouse) != 63 {
		t.Fatalf("cancellation must restore stock, got %d", s.balance(m.product, m.warehouse))
	}

	s.expect(201, staff, "POST", "/api/stock-adjustments", map[string]any{
		"adjustmentNo": "ADJ-1", "warehouseId": m.warehouse, "note": "rusak", "items": []map[string]any{{"productId": m.product, "qtyPcs": -3}},
	})
	opname := decode[dto.StockOpnameData](t, s.expect(201, staff, "POST", "/api/stock-opnames", map[string]any{
		"opnameNo": "OPN-1", "warehouseId": m.warehouse,
		"items": []map[string]any{{"productId": m.product, "countedPcs": 18}, {"productId": m.otherProduct, "countedPcs": 0}},
	}))
	if s.balance(m.product, m.warehouse) != 18 || len(opname.Items) != 2 {
		t.Fatalf("opname must set the counted balance, got %d", s.balance(m.product, m.warehouse))
	}
	s.assertLedgerMatchesStock()

	mutations := decode[dto.PaginatedResponse[dto.StockMutationData]](t, s.expect(200, staff, "GET", "/api/stock/mutations?productId="+m.product, nil))
	var sources []string
	for _, mutation := range mutations.Items {
		sources = append(sources, mutation.TrxType)
	}
	want := "stock_opname stock_adjustment outbound_cancel outbound inbound"
	if strings.Join(sources, " ") != want || mutations.Items[0].BalanceAfterPcs != 18 {
		t.Errorf("mutation history: got %v, want %s", sources, want)
	}
	bySource := decode[dto.PaginatedResponse[dto.StockMutationData]](t, s.expect(200, staff, "GET", "/api/stock/mutations?source=outbound", nil))
	if bySource.Total != 1 {
		t.Errorf("source filter: got %d rows", bySource.Total)
	}

	summary := decode[dto.DashboardData](t, s.expect(200, staff, "GET", "/api/dashboard", nil))
	if summary.Totals.StockPcs != 18 || summary.Totals.LowStock != 1 || summary.Totals.EmptyStock != 1 || summary.Totals.Products != 2 {
		t.Errorf("unexpected dashboard totals: %+v", summary.Totals)
	}
	today := summary.Movement[len(summary.Movement)-1]
	if len(summary.Movement) != 14 || today.InPcs != 63+24 || today.OutPcs != 24+3+42 {
		t.Errorf("unexpected movement: %d days, today %+v", len(summary.Movement), today)
	}
	if len(summary.RecentInbound) != 1 || len(summary.RecentOutbound) != 1 || len(summary.LowStock) != 2 {
		t.Errorf("unexpected dashboard lists: %+v", summary)
	}

	perProduct := decode[[]dto.StockData](t, s.expect(200, staff, "GET", "/api/stock", nil))
	if len(perProduct) != 2 || perProduct[0].QtyDus != 1 || perProduct[0].QtyPcs != 6 || perProduct[0].StockStatus != domain.StockStatusLow {
		t.Errorf("unexpected stock per product: %+v", perProduct)
	}
	perWarehouse := decode[[]dto.StockData](t, s.expect(200, staff, "GET", "/api/stock?warehouseId="+m.warehouse+"&search=air&page=1&limit=5", nil))
	if len(perWarehouse) != 1 || perWarehouse[0].WarehouseName != "Gudang Pusat" {
		t.Errorf("unexpected stock per warehouse: %+v", perWarehouse)
	}

	inUse := s.expect(409, admin, "DELETE", "/api/products/"+m.product, nil)
	if strings.Contains(inUse.message, "pq:") {
		t.Errorf("database detail leaked: %q", inUse.message)
	}
	s.expect(204, admin, "DELETE", "/api/warehouses/"+m.otherWarehouse, nil)
	s.assertLedgerMatchesStock()
}

func TestListFiltersSortAndIncludeTheEndDay(t *testing.T) {
	s := newTestServer(t)
	m := s.createMasterData()
	for index, date := range []string{"2026-06-20", "2026-06-21", "2026-06-22"} {
		body := inboundBody(m, fmt.Sprintf("IN-%d", index+1), 1, 0)
		body["trxInDate"] = date
		s.expect(201, domain.RoleAdmin, "POST", "/api/inbound", body)
	}
	for query, want := range map[string]string{
		"":                                       "IN-3 IN-2 IN-1",
		"?sortBy=trxInNo&sortDir=asc":            "IN-1 IN-2 IN-3",
		"?sortBy=trxInDate&sortDir=desc&limit=2": "IN-3 IN-2",
		"?sortBy=trxInNo&sortDir=asc&page=2&limit=2": "IN-3",
		"?startDate=2026-06-20&endDate=2026-06-21":   "IN-2 IN-1",
		"?search=in-2": "IN-2",
		"?search=maju&sortBy=trxInNo&sortDir=asc": "IN-1 IN-2 IN-3",
		"?search=%25":                      "",
		"?status=cancelled":                "",
		"?warehouseId=" + m.otherWarehouse: "",
		"?sortBy=password_hash":            "IN-3 IN-2 IN-1",
	} {
		page := decode[dto.PaginatedResponse[dto.InboundHeaderData]](t, s.expect(200, domain.RoleAdmin, "GET", "/api/inbound"+query, nil))
		var numbers []string
		for _, item := range page.Items {
			numbers = append(numbers, item.TrxInNo)
		}
		if got := strings.Join(numbers, " "); got != want {
			t.Errorf("%q: got %q, want %q", query, got, want)
		}
	}

	// Mutations carry an instant, so today must include everything until midnight
	// in the business time zone.
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE stock_mutations SET created_at = $1", time.Date(2026, 6, 22, 23, 59, 30, 0, jakarta)); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"startDate=2026-06-22&endDate=2026-06-22": 3, "endDate=2026-06-21": 0, "startDate=2026-06-23": 0} {
		page := decode[dto.PaginatedResponse[dto.StockMutationData]](t, s.expect(200, domain.RoleAdmin, "GET", "/api/stock/mutations?"+query, nil))
		if page.Total != want {
			t.Errorf("mutations %q: got %d, want %d", query, page.Total, want)
		}
	}
	s.expect(400, domain.RoleAdmin, "GET", "/api/inbound?startDate=2026-06-22&endDate=2026-06-01", nil)
	s.expect(400, domain.RoleAdmin, "GET", "/api/stock/mutations?warehouseId=not-a-uuid", nil)
}

func TestConcurrentOutboundNeverOversells(t *testing.T) {
	s := newTestServer(t)
	m := s.createMasterData()
	s.expect(201, domain.RoleAdmin, "POST", "/api/inbound", inboundBody(m, "IN-1", 0, 10))

	statuses := make(chan int, 25)
	var group sync.WaitGroup
	for index := range cap(statuses) {
		group.Go(func() {
			statuses <- s.send(domain.RoleWarehouseStaff, "POST", "/api/outbound", outboundBody(m, fmt.Sprintf("OUT-%d", index), 0, 1)).status
		})
	}
	group.Wait()
	close(statuses)
	count := map[int]int{}
	for status := range statuses {
		count[status]++
	}
	if count[201] != 10 || count[409] != 15 || s.balance(m.product, m.warehouse) != 0 {
		t.Fatalf("expected 10 accepted and 15 rejected, got %v with balance %d", count, s.balance(m.product, m.warehouse))
	}
	s.assertLedgerMatchesStock()
}

func TestConcurrentCancellationReversesStockOnce(t *testing.T) {
	s := newTestServer(t)
	m := s.createMasterData()
	s.expect(201, domain.RoleAdmin, "POST", "/api/inbound", inboundBody(m, "IN-1", 0, 50))
	outbound := decode[dto.OutboundHeaderData](t, s.expect(201, domain.RoleAdmin, "POST", "/api/outbound", outboundBody(m, "OUT-1", 0, 20)))

	statuses := make(chan int, 10)
	var group sync.WaitGroup
	for range cap(statuses) {
		group.Go(func() {
			statuses <- s.send(domain.RoleAdmin, "POST", "/api/outbound/"+outbound.TrxOutPK+"/cancel", map[string]any{"reason": "batal"}).status
		})
	}
	group.Wait()
	close(statuses)
	accepted := 0
	for status := range statuses {
		if status == 200 {
			accepted++
		} else if status != 409 {
			t.Errorf("unexpected status %d", status)
		}
	}
	if accepted != 1 || s.balance(m.product, m.warehouse) != 50 {
		t.Fatalf("expected one cancellation and 50 pcs, got %d and %d", accepted, s.balance(m.product, m.warehouse))
	}
	s.assertLedgerMatchesStock()
}

func TestOppositeProductOrderDoesNotDeadlock(t *testing.T) {
	s := newTestServer(t)
	m := s.createMasterData()
	receive := func(number string, first string, second string) int {
		body := inboundBody(m, number, 0, 1)
		body["details"] = []map[string]any{
			{"trxInDProductId": first, "trxInDQtyDus": 0, "trxInDQtyPcs": 1},
			{"trxInDProductId": second, "trxInDQtyDus": 0, "trxInDQtyPcs": 1},
		}
		return s.send(domain.RoleAdmin, "POST", "/api/inbound", body).status
	}
	var group sync.WaitGroup
	for index := range 20 {
		group.Go(func() {
			first, second := m.product, m.otherProduct
			if index%2 == 1 {
				first, second = second, first
			}
			if status := receive(fmt.Sprintf("IN-%d", index), first, second); status != 201 {
				t.Errorf("receipt %d: status %d", index, status)
			}
		})
	}
	group.Wait()
	if s.balance(m.product, m.warehouse) != 20 || s.balance(m.otherProduct, m.warehouse) != 20 {
		t.Fatal("receipts were lost")
	}
}

func TestRolePermissions(t *testing.T) {
	s := newTestServer(t)
	m := s.createMasterData()
	inbound := decode[dto.InboundHeaderData](t, s.expect(201, domain.RoleAdmin, "POST", "/api/inbound", inboundBody(m, "IN-1", 1, 0)))
	unknown := uuid.NewString()
	owner, admin, staff := domain.RoleOwner, domain.RoleAdmin, domain.RoleWarehouseStaff
	for _, test := range []struct {
		method, path string
		body         any
		want         map[string]int
	}{
		{"GET", "/api/products", nil, map[string]int{owner: 200, admin: 200, staff: 200}},
		{"PUT", "/api/products/" + unknown, map[string]any{"sku": "X", "productName": "X"}, map[string]int{owner: 404, admin: 404, staff: 403}},
		{"DELETE", "/api/suppliers/" + unknown, nil, map[string]int{owner: 404, admin: 404, staff: 403}},
		{"POST", "/api/inbound/" + inbound.TrxInPK + "/cancel", nil, map[string]int{staff: 403, admin: 400}},
		{"GET", "/api/users", nil, map[string]int{owner: 200, admin: 403, staff: 403}},
		{"PUT", "/api/users/" + unknown + "/password", map[string]any{"password": "password-baru"}, map[string]int{owner: 404, admin: 403, staff: 403}},
		{"GET", "/api/audit-logs", nil, map[string]int{owner: 200, admin: 403, staff: 403}},
		{"GET", "/api/reports/stock?format=pdf", nil, map[string]int{owner: 200, admin: 200, staff: 403}},
		{"GET", "/api/reports/stock-mutations", nil, map[string]int{owner: 200, admin: 200, staff: 403}},
		{"DELETE", "/api/inbound/" + inbound.TrxInPK, nil, map[string]int{owner: 405, admin: 405, staff: 405}},
	} {
		for role, want := range test.want {
			if got := s.send(role, test.method, test.path, test.body); got.status != want {
				t.Errorf("%s %s as %s: status %d, want %d (%s)", test.method, test.path, role, got.status, want, got.message)
			}
		}
	}

	report := s.expect(200, admin, "GET", "/api/reports/stock-mutations?format=xlsx", nil)
	if !bytes.HasPrefix(report.body, []byte("PK")) || !strings.Contains(report.header("Content-Disposition"), "laporan-mutasi-stok-") {
		t.Errorf("unexpected report download: %q", report.header("Content-Disposition"))
	}
	audit := decode[dto.PaginatedResponse[dto.AuditLogData]](t, s.expect(200, owner, "GET", "/api/audit-logs?entityType=inbound", nil))
	if audit.Total != 1 || audit.Items[0].UserEmail != "admin@example.com" {
		t.Errorf("unexpected audit trail: %+v", audit)
	}
}

func TestAccountLifecycle(t *testing.T) {
	s := newTestServer(t)
	owner := domain.RoleOwner
	created := decode[dto.UserData](t, s.expect(201, owner, "POST", "/api/users", map[string]any{
		"name": "Staf Baru", "email": "Baru@Example.com", "password": password, "roleCode": domain.RoleWarehouseStaff,
	}))
	s.login("NEW", "baru@example.com", password)
	if me := decode[dto.UserData](t, s.expect(200, "NEW", "GET", "/api/auth/me", nil)); me.UserID != created.UserID {
		t.Fatalf("unexpected profile: %+v", me)
	}
	s.expect(409, owner, "POST", "/api/users", map[string]any{"name": "Ganda", "email": "BARU@example.com", "password": password, "roleCode": domain.RoleAdmin})

	s.expect(400, "NEW", "PUT", "/api/auth/password", map[string]any{"currentPassword": "salah", "newPassword": "password-baru"})
	s.expect(200, "NEW", "PUT", "/api/auth/password", map[string]any{"currentPassword": password, "newPassword": "password-baru"})
	s.expect(401, "NEW", "GET", "/api/auth/me", nil)
	s.login("NEW", "baru@example.com", "password-baru")

	s.expect(200, owner, "PUT", "/api/users/"+created.UserID, map[string]any{"name": "Staf", "roleCode": domain.RoleWarehouseStaff, "isActive": false})
	s.expect(401, "NEW", "GET", "/api/auth/me", nil)
	s.expect(401, "", "POST", "/api/auth/login", map[string]any{"email": "baru@example.com", "password": "password-baru"})
}

func TestFirstOwnerBootstrap(t *testing.T) {
	db := testdb.New(t)
	users := service.NewUser(repository.NewUser(db), repository.NewTransactionManager(db), service.NewAudit(repository.NewAudit(db)))
	req := dto.CreateUserRequest{Name: "Pemilik", Email: "owner@example.com", Password: password}
	if _, err := users.CreateFirstOwner(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	req.Email = "second@example.com"
	if _, err := users.CreateFirstOwner(context.Background(), req); !errors.Is(err, util.ErrConflict) {
		t.Fatalf("expected conflict for a second bootstrap, got %v", err)
	}
}

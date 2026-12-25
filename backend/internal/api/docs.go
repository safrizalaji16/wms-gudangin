package api

import (
	"backend/dto"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func NewDocs(app *fiber.App) {
	spec := openAPISpec()
	app.Get("/api/docs", func(ctx *fiber.Ctx) error {
		ctx.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return ctx.SendString(swaggerHTML)
	})
	app.Get("/api/docs/openapi.json", func(ctx *fiber.Ctx) error {
		return ctx.JSON(spec)
	})
}

const swaggerHTML = `<!doctype html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <title>Dokumentasi API Gudangin WMS</title>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function() {
      window.ui = SwaggerUIBundle({
        url: "/api/docs/openapi.json",
        dom_id: "#swagger-ui",
        persistAuthorization: true
      });
    };
  </script>
</body>
</html>`

const (
	anyRole      = "Semua role."
	managerRoles = "Role: OWNER, ADMIN."
	ownerRole    = "Role: OWNER."
)

// endpoint documents one route. TestDocsMatchRoutes fails when this list and
// the registered routes differ.
type endpoint struct {
	method  string
	path    string // Fiber syntax, for example /api/products/:id
	summary string
	roles   string // empty for public endpoints
	query   []string
	body    any
	data    any  // response data; nil for an empty string
	meta    bool // master data style: array in data, pagination in meta
	status  int  // defaults to 200
	file    bool
}

var (
	listQuery        = []string{"page", "limit", "search", "sortBy", "sortDir"}
	transactionQuery = append([]string{"warehouseId", "status", "startDate", "endDate"}, listQuery...)
	historyQuery     = []string{"page", "limit", "search", "warehouseId", "startDate", "endDate"}
	stockQuery       = append([]string{"warehouseId", "productId"}, listQuery...)
	mutationQuery    = []string{"page", "limit", "source", "productId", "warehouseId", "startDate", "endDate"}
	auditQuery       = []string{"page", "limit", "search", "action", "entityType", "startDate", "endDate"}
)

func endpoints() []endpoint {
	list := []endpoint{
		{method: "GET", path: "/health", summary: "Proses hidup."},
		{method: "GET", path: "/ready", summary: "Siap melayani: database dapat dihubungi."},

		{method: "POST", path: "/api/auth/login", summary: "Login dan terima token. Dibatasi setelah beberapa kali gagal.", body: dto.LoginRequest{}, data: dto.LoginResponse{}},
		{method: "GET", path: "/api/auth/me", summary: "Profil pengguna yang sedang login.", roles: anyRole, data: dto.UserData{}},
		{method: "PUT", path: "/api/auth/password", summary: "Ganti password sendiri. Semua sesi lama langsung berakhir.", roles: anyRole, body: dto.ChangePasswordRequest{}},

		{method: "GET", path: "/api/users", summary: "Daftar pengguna.", roles: ownerRole, query: listQuery, data: dto.PaginatedResponse[dto.UserData]{}},
		{method: "POST", path: "/api/users", summary: "Buat pengguna.", roles: ownerRole, body: dto.CreateUserRequest{}, data: dto.UserData{}, status: http.StatusCreated},
		{method: "PUT", path: "/api/users/:id", summary: "Ubah nama, role, atau status aktif.", roles: ownerRole, body: dto.UpdateUserRequest{}, data: dto.UserData{}},
		{method: "PUT", path: "/api/users/:id/password", summary: "Reset password pengguna. Semua sesinya langsung berakhir.", roles: ownerRole, body: dto.ResetPasswordRequest{}},
		{method: "GET", path: "/api/audit-logs", summary: "Jejak perubahan, terbaru lebih dulu.", roles: ownerRole, query: auditQuery, data: dto.PaginatedResponse[dto.AuditLogData]{}},

		{method: "GET", path: "/api/dashboard", summary: "Ringkasan stok, pergerakan 14 hari, dan transaksi terbaru.", roles: anyRole, data: dto.DashboardData{}},

		{method: "GET", path: "/api/stock", summary: "Stok saat ini. Tanpa warehouseId dan productId hasilnya satu baris per produk untuk semua gudang.", roles: anyRole, query: stockQuery, data: []dto.StockData{}, meta: true},
		{method: "GET", path: "/api/stock/product/:productId", summary: "Stok satu produk di setiap gudang.", roles: anyRole, query: listQuery, data: []dto.StockData{}, meta: true},
		{method: "GET", path: "/api/stock/mutations", summary: "Mutasi stok, terbaru lebih dulu.", roles: anyRole, query: mutationQuery, data: dto.PaginatedResponse[dto.StockMutationData]{}},

		{method: "GET", path: "/api/stock-adjustments", summary: "Daftar penyesuaian stok.", roles: anyRole, query: historyQuery, data: dto.PaginatedResponse[dto.StockAdjustmentData]{}},
		{method: "GET", path: "/api/stock-adjustments/:id", summary: "Detail penyesuaian stok.", roles: anyRole, data: dto.StockAdjustmentData{}},
		{method: "POST", path: "/api/stock-adjustments", summary: "Buat penyesuaian. qtyPcs positif menambah stok, negatif mengurangi.", roles: anyRole, body: dto.CreateStockAdjustmentRequest{}, data: dto.StockAdjustmentData{}, status: http.StatusCreated},
		{method: "GET", path: "/api/stock-opnames", summary: "Daftar stok opname.", roles: anyRole, query: historyQuery, data: dto.PaginatedResponse[dto.StockOpnameData]{}},
		{method: "GET", path: "/api/stock-opnames/:id", summary: "Detail stok opname.", roles: anyRole, data: dto.StockOpnameData{}},
		{method: "POST", path: "/api/stock-opnames", summary: "Simpan hasil hitung fisik. Saldo yang berbeda langsung disesuaikan.", roles: anyRole, body: dto.CreateStockOpnameRequest{}, data: dto.StockOpnameData{}, status: http.StatusCreated},

		{method: "GET", path: "/api/reports/stock", summary: "Unduh laporan stok.", roles: managerRoles, query: append([]string{"format"}, stockQuery...), file: true},
		{method: "GET", path: "/api/reports/stock-mutations", summary: "Unduh laporan mutasi stok.", roles: managerRoles, query: append([]string{"format"}, mutationQuery...), file: true},
	}
	list = append(list, transactionEndpoints("/api/inbound", "barang masuk", dto.CreateInboundRequest{}, dto.InboundHeaderData{}, dto.PaginatedResponse[dto.InboundHeaderData]{})...)
	list = append(list, transactionEndpoints("/api/outbound", "barang keluar", dto.CreateOutboundRequest{}, dto.OutboundHeaderData{}, dto.PaginatedResponse[dto.OutboundHeaderData]{})...)
	list = append(list, masterEndpoints("/api/products", "produk", dto.CreateProductRequest{}, dto.UpdateProductRequest{}, dto.ProductData{}, []dto.ProductData{})...)
	list = append(list, masterEndpoints("/api/suppliers", "pemasok", dto.CreateSupplierRequest{}, dto.UpdateSupplierRequest{}, dto.SupplierData{}, []dto.SupplierData{})...)
	list = append(list, masterEndpoints("/api/customers", "pelanggan", dto.CreateCustomerRequest{}, dto.UpdateCustomerRequest{}, dto.CustomerData{}, []dto.CustomerData{})...)
	list = append(list, masterEndpoints("/api/warehouses", "gudang", dto.CreateWarehouseRequest{}, dto.UpdateWarehouseRequest{}, dto.WarehouseData{}, []dto.WarehouseData{})...)
	return list
}

func transactionEndpoints(path string, label string, create any, item any, page any) []endpoint {
	return []endpoint{
		{method: "GET", path: path, summary: "Daftar " + label + ".", roles: anyRole, query: transactionQuery, data: page},
		{method: "POST", path: path, summary: "Catat " + label + " dan ubah stok dalam satu transaksi.", roles: anyRole, body: create, data: item, status: http.StatusCreated},
		{method: "GET", path: path + "/:id", summary: "Detail " + label + ".", roles: anyRole, data: item},
		{method: "POST", path: path + "/:id/cancel", summary: "Batalkan " + label + " dan kembalikan stoknya.", roles: managerRoles, body: dto.CancelTransactionRequest{}},
	}
}

func masterEndpoints(path string, label string, create any, update any, item any, items any) []endpoint {
	return []endpoint{
		{method: "GET", path: path, summary: "Daftar " + label + ". Tanpa page dan limit semua baris dikembalikan.", roles: anyRole, query: listQuery, data: items, meta: true},
		{method: "POST", path: path, summary: "Buat " + label + ".", roles: managerRoles, body: create, data: item, status: http.StatusCreated},
		{method: "GET", path: path + "/:id", summary: "Detail " + label + ".", roles: anyRole, data: item},
		{method: "PUT", path: path + "/:id", summary: "Ubah " + label + ".", roles: managerRoles, body: update},
		{method: "DELETE", path: path + "/:id", summary: "Hapus " + label + " yang belum pernah dipakai transaksi.", roles: managerRoles, status: http.StatusNoContent},
	}
}

func openAPISpec() fiber.Map {
	schemas := schemaRegistry{}
	paths := map[string]fiber.Map{}
	for _, item := range endpoints() {
		path := openAPIPath(item.path)
		if paths[path] == nil {
			paths[path] = fiber.Map{}
		}
		paths[path][strings.ToLower(item.method)] = item.operation(schemas)
	}
	schemas["Error"] = fiber.Map{
		"type": "object",
		"properties": fiber.Map{
			"success": fiber.Map{"type": "boolean", "example": false},
			"code":    fiber.Map{"type": "string", "example": "99"},
			"message": fiber.Map{"type": "string"},
			"errors": fiber.Map{
				"description": "Daftar pesan, atau pesan per field untuk kesalahan validasi.",
				"oneOf": []fiber.Map{
					{"type": "array", "items": fiber.Map{"type": "string"}},
					{"type": "object", "additionalProperties": fiber.Map{"type": "string"}},
				},
			},
		},
	}
	return fiber.Map{
		"openapi": "3.0.3",
		"info":    fiber.Map{"title": "Gudangin WMS API", "version": "1.0.0"},
		"components": fiber.Map{
			"securitySchemes": fiber.Map{"bearerAuth": fiber.Map{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"}},
			"schemas":         schemas,
		},
		"paths": paths,
	}
}

var pathParameter = regexp.MustCompile(`:(\w+)`)

func openAPIPath(path string) string {
	return pathParameter.ReplaceAllString(path, "{$1}")
}

func (e endpoint) operation(schemas schemaRegistry) fiber.Map {
	parameters := []fiber.Map{}
	for _, match := range pathParameter.FindAllStringSubmatch(e.path, -1) {
		parameters = append(parameters, fiber.Map{"name": match[1], "in": "path", "required": true, "schema": fiber.Map{"type": "string", "format": "uuid"}})
	}
	for _, name := range e.query {
		parameters = append(parameters, fiber.Map{"name": name, "in": "query", "schema": querySchema(name)})
	}
	operation := fiber.Map{
		"tags":       []string{e.tag()},
		"summary":    strings.TrimSpace(e.summary + " " + e.roles),
		"parameters": parameters,
		"responses":  e.responses(schemas),
		"security":   []fiber.Map{},
	}
	if e.roles != "" {
		operation["security"] = []fiber.Map{{"bearerAuth": []string{}}}
	}
	if e.body != nil {
		operation["requestBody"] = fiber.Map{"required": true, "content": jsonContent(schemas.of(e.body))}
	}
	return operation
}

func (e endpoint) tag() string {
	segments := strings.Split(strings.Trim(e.path, "/"), "/")
	if segments[0] == "api" {
		return segments[1]
	}
	return "system"
}

func (e endpoint) responses(schemas schemaRegistry) fiber.Map {
	status := e.status
	if status == 0 {
		status = http.StatusOK
	}
	success := fiber.Map{"description": http.StatusText(status)}
	switch {
	case e.file:
		binary := fiber.Map{"schema": fiber.Map{"type": "string", "format": "binary"}}
		success["content"] = fiber.Map{
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": binary,
			"application/pdf": binary,
		}
	case status != http.StatusNoContent && e.tag() != "system":
		success["content"] = jsonContent(e.envelope(schemas))
	}

	responses := fiber.Map{strconv.Itoa(status): success}
	if e.tag() == "system" {
		return responses
	}
	errorStatuses := []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError}
	if e.roles == managerRoles || e.roles == ownerRole {
		errorStatuses = append(errorStatuses, http.StatusForbidden)
	}
	if strings.Contains(e.path, ":") {
		errorStatuses = append(errorStatuses, http.StatusNotFound)
	}
	if e.method != http.MethodGet && e.roles != "" {
		errorStatuses = append(errorStatuses, http.StatusConflict)
	}
	if e.roles == "" {
		errorStatuses = append(errorStatuses, http.StatusTooManyRequests)
	}
	for _, code := range errorStatuses {
		responses[strconv.Itoa(code)] = fiber.Map{
			"description": http.StatusText(code),
			"content":     jsonContent(fiber.Map{"$ref": "#/components/schemas/Error"}),
		}
	}
	return responses
}

func (e endpoint) envelope(schemas schemaRegistry) fiber.Map {
	data := fiber.Map{"type": "string", "example": ""}
	if e.data != nil {
		data = schemas.of(e.data)
	}
	properties := fiber.Map{
		"success": fiber.Map{"type": "boolean", "example": true},
		"code":    fiber.Map{"type": "string", "example": "00"},
		"message": fiber.Map{"type": "string", "example": "Success"},
		"data":    data,
	}
	if e.meta {
		properties["meta"] = schemas.of(dto.PaginationMeta{})
	}
	return fiber.Map{"type": "object", "properties": properties}
}

func jsonContent(schema fiber.Map) fiber.Map {
	return fiber.Map{fiber.MIMEApplicationJSON: fiber.Map{"schema": schema}}
}

func querySchema(name string) fiber.Map {
	switch name {
	case "page", "limit":
		return fiber.Map{"type": "integer", "minimum": 1}
	case "startDate", "endDate":
		return fiber.Map{"type": "string", "format": "date"}
	case "warehouseId", "productId":
		return fiber.Map{"type": "string", "format": "uuid"}
	case "sortDir":
		return fiber.Map{"type": "string", "enum": []string{dto.SortAscending, dto.SortDescending}}
	case "format":
		return fiber.Map{"type": "string", "enum": []string{dto.ReportFormatExcel, dto.ReportFormatPDF}}
	default:
		return fiber.Map{"type": "string"}
	}
}

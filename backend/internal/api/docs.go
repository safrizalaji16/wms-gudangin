package api

import "github.com/gofiber/fiber/v2"

func NewDocs(app *fiber.App) {
	app.Get("/api/docs", func(ctx *fiber.Ctx) error {
		ctx.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return ctx.SendString(swaggerHTML)
	})
	app.Get("/api/docs/openapi.json", func(ctx *fiber.Ctx) error {
		return ctx.JSON(openAPISpec())
	})
}

const swaggerHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Gudangin WMS API Docs</title>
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

func openAPISpec() fiber.Map {
	return fiber.Map{
		"openapi": "3.0.3",
		"info": fiber.Map{
			"title":   "Gudangin WMS API",
			"version": "0.1.0",
		},
		"security": []fiber.Map{{"bearerAuth": []string{}}},
		"components": fiber.Map{
			"securitySchemes": fiber.Map{
				"bearerAuth": fiber.Map{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
				},
			},
			"schemas": fiber.Map{
				"ApiResponse": fiber.Map{
					"type":       "object",
					"properties": fiber.Map{"success": fiber.Map{"type": "boolean"}, "message": fiber.Map{"type": "string"}, "data": fiber.Map{"type": "object"}, "errors": fiber.Map{"type": "array", "items": fiber.Map{"type": "string"}}},
				},
				"ErrorResponse": fiber.Map{
					"type":       "object",
					"properties": fiber.Map{"success": fiber.Map{"type": "boolean", "example": false}, "message": fiber.Map{"type": "string"}, "errors": fiber.Map{"type": "array", "items": fiber.Map{"type": "string"}}},
				},
				"PaginatedResponse": fiber.Map{
					"type":       "object",
					"properties": fiber.Map{"total": fiber.Map{"type": "integer"}, "page": fiber.Map{"type": "integer"}, "limit": fiber.Map{"type": "integer"}, "totalPages": fiber.Map{"type": "integer"}, "items": fiber.Map{"type": "array", "items": fiber.Map{"type": "object"}}},
				},
				"LoginRequest": fiber.Map{
					"type":       "object",
					"required":   []string{"email", "password"},
					"properties": fiber.Map{"email": fiber.Map{"type": "string", "format": "email"}, "password": fiber.Map{"type": "string", "format": "password"}},
				},
				"ProductRequest": fiber.Map{
					"type":       "object",
					"required":   []string{"sku", "productName"},
					"properties": fiber.Map{"sku": fiber.Map{"type": "string"}, "productName": fiber.Map{"type": "string"}, "pcsPerDus": fiber.Map{"type": "integer", "minimum": 1}},
				},
			},
		},
		"paths": fiber.Map{
			"/health":         get("Liveness endpoint for load balancers and container healthchecks.", false, nil),
			"/ready":          get("Readiness endpoint. Checks database connectivity.", false, nil),
			"/api/auth/login": post("Login and receive JWT access token.", false),
			"/api/users":      post("Create user. Roles: OWNER, ADMIN.", true),

			"/api/products":        crudCollection("Products. Write roles: OWNER, ADMIN."),
			"/api/products/{id}":   crudResource("Product by ID. Write roles: OWNER, ADMIN."),
			"/api/suppliers":       crudCollection("Suppliers. Write roles: OWNER, ADMIN."),
			"/api/suppliers/{id}":  crudResource("Supplier by ID. Write roles: OWNER, ADMIN."),
			"/api/customers":       crudCollection("Customers. Write roles: OWNER, ADMIN."),
			"/api/customers/{id}":  crudResource("Customer by ID. Write roles: OWNER, ADMIN."),
			"/api/warehouses":      crudCollection("Warehouses. Write roles: OWNER, ADMIN."),
			"/api/warehouses/{id}": crudResource("Warehouse by ID. Write roles: OWNER, ADMIN."),

			"/api/inbound":              inventoryCollection("Inbound transactions. Create roles: OWNER, ADMIN, WAREHOUSE_STAFF."),
			"/api/inbound/{id}":         inventoryResource("Inbound transaction by ID. Delete roles: OWNER, ADMIN.", true),
			"/api/inbound/{id}/cancel":  post("Cancel inbound transaction. Roles: OWNER, ADMIN.", true),
			"/api/outbound":             inventoryCollection("Outbound transactions. Create roles: OWNER, ADMIN, WAREHOUSE_STAFF."),
			"/api/outbound/{id}":        inventoryResource("Outbound transaction by ID. Delete roles: OWNER, ADMIN.", true),
			"/api/outbound/{id}/cancel": post("Cancel outbound transaction. Roles: OWNER, ADMIN.", true),

			"/api/stock":                  get("Current stock. Optional warehouseId query parameter.", true, []string{"warehouseId"}),
			"/api/stock/product/{id}":     get("Stock by product across warehouses.", true, nil),
			"/api/stock/mutations":        get("Paginated stock mutations ordered newest first.", true, []string{"page", "limit", "productId", "warehouseId", "startDate", "endDate"}),
			"/api/stock-adjustments":      inventoryCollection("Stock adjustments. Create roles: ADMIN, WAREHOUSE_STAFF. List supports page, limit, warehouseId, startDate, endDate."),
			"/api/stock-adjustments/{id}": inventoryResource("Stock adjustment detail.", true),
			"/api/stock-opnames":          inventoryCollection("Stock opnames. Create roles: ADMIN, WAREHOUSE_STAFF. List supports page, limit, warehouseId, startDate, endDate."),
			"/api/stock-opnames/{id}":     inventoryResource("Stock opname detail.", true),
		},
	}
}

func crudCollection(summary string) fiber.Map {
	return fiber.Map{
		"get":  operation(summary+" Supports page, limit, and search query parameters.", true, []string{"page", "limit", "search"}),
		"post": operation(summary, true, nil),
	}
}

func crudResource(summary string) fiber.Map {
	return fiber.Map{"get": operation(summary, true, nil), "put": operation(summary, true, nil), "delete": operation(summary, true, nil)}
}

func inventoryCollection(summary string) fiber.Map {
	return fiber.Map{"get": operation(summary, true, []string{"page", "limit"}), "post": operation(summary, true, nil)}
}

func inventoryResource(summary string, secured bool) fiber.Map {
	return fiber.Map{"get": operation(summary, secured, nil), "delete": operation(summary, secured, nil)}
}

func get(summary string, secured bool, queryParams []string) fiber.Map {
	return fiber.Map{"get": operation(summary, secured, queryParams)}
}

func post(summary string, secured bool) fiber.Map {
	return fiber.Map{"post": operation(summary, secured, nil)}
}

func operation(summary string, secured bool, queryParams []string) fiber.Map {
	params := make([]fiber.Map, 0, len(queryParams))
	for _, name := range queryParams {
		params = append(params, fiber.Map{"name": name, "in": "query", "required": false, "schema": fiber.Map{"type": "string"}})
	}
	op := fiber.Map{
		"summary":    summary,
		"parameters": params,
		"responses": fiber.Map{
			"200": fiber.Map{"description": "Success response using the standard API envelope."},
			"400": fiber.Map{"description": "Validation error."},
			"401": fiber.Map{"description": "Missing or invalid bearer token."},
			"403": fiber.Map{"description": "Authenticated user does not have the required role."},
			"404": fiber.Map{"description": "Resource not found."},
			"409": fiber.Map{"description": "Conflict with current inventory or unique data state."},
		},
	}
	if secured {
		op["security"] = []fiber.Map{{"bearerAuth": []string{}}}
	} else {
		op["security"] = []fiber.Map{}
	}
	return op
}

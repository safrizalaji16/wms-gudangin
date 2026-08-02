package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type stockApi struct {
	stockService domain.StockService
}

func NewStock(app *fiber.App, stockService domain.StockService) {
	sa := stockApi{stockService: stockService}

	// GET /api/stock                          → global or by warehouse (warehouseId query param)
	// GET /api/stock/product/:productId       → stock by product
	// GET /api/stock/mutations                → mutation history with optional filters
	app.Get("/api/stock/mutations", sa.Mutations)
	app.Get("/api/stock/product/:productId", sa.ByProduct)
	app.Get("/api/stock", sa.GlobalOrWarehouse)
}

func (sa stockApi) GlobalOrWarehouse(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	warehouseID := strings.TrimSpace(ctx.Query("warehouseId"))
	if warehouseID != "" {
		res, err := sa.stockService.ByWarehouse(c, warehouseID)
		if err != nil {
			return errorResponse(ctx, err)
		}
		return ctx.JSON(dto.CreateResponseSuccess(res))
	}

	res, err := sa.stockService.Global(c)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (sa stockApi) ByProduct(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	productID := ctx.Params("productId")
	if productID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(dto.CreateResponseError("product id is required"))
	}

	res, err := sa.stockService.ByProduct(c, productID)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (sa stockApi) Mutations(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	filter := dto.StockMutationFilter{
		ProductID:   strings.TrimSpace(ctx.Query("productId")),
		WarehouseID: strings.TrimSpace(ctx.Query("warehouseId")),
		StartDate:   strings.TrimSpace(ctx.Query("startDate")),
		EndDate:     strings.TrimSpace(ctx.Query("endDate")),
		Page:        ctx.QueryInt("page", 1),
		Limit:       ctx.QueryInt("limit", 10),
	}

	res, err := sa.stockService.Mutations(c, filter)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

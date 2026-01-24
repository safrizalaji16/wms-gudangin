package api

import (
	"backend/domain"
	"backend/dto"
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

type stockApi struct {
	stockService domain.StockService
}

func NewStock(app *fiber.App, stockService domain.StockService) {
	sa := stockApi{stockService: stockService}

	app.Get("/api/stock", sa.GlobalOrWarehouse)
	app.Get("/api/stock/product/:productId", sa.ByProduct)
	app.Get("/api/stock/mutation", sa.Mutation)
}

func (sa stockApi) GlobalOrWarehouse(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	warehouseID := ctx.Query("warehouseId")

	if warehouseID != "" {
		res, err := sa.stockService.ByWarehouse(c, warehouseID)
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).
				JSON(dto.CreateResponseError(err.Error()))
		}
		return ctx.JSON(dto.CreateResponseSuccess(res))
	}

	res, err := sa.stockService.Global(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.CreateResponseError(err.Error()))
	}

	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (sa stockApi) ByProduct(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	productID := ctx.Params("productId")

	res, err := sa.stockService.ByProduct(c, productID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.CreateResponseError(err.Error()))
	}

	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (sa stockApi) Mutation(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	filter := dto.StockMutationFilter{
		ProductID:   ctx.Query("productId"),
		WarehouseID: ctx.Query("warehouseId"),
		StartDate:   ctx.Query("startDate"),
		EndDate:     ctx.Query("endDate"),
	}

	res, err := sa.stockService.Mutation(c, filter)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).
			JSON(dto.CreateResponseError(err.Error()))
	}

	return ctx.JSON(dto.CreateResponseSuccess(res))
}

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

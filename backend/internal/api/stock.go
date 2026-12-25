package api

import (
	"backend/domain"
	"backend/dto"

	"github.com/gofiber/fiber/v2"
)

type stockApi struct {
	stockService domain.StockService
}

func NewStock(app *fiber.App, stockService domain.StockService) {
	sa := stockApi{stockService: stockService}
	app.Get("/api/stock/mutations", sa.Mutations)
	app.Get("/api/stock/product/:productId", sa.ByProduct)
	app.Get("/api/stock", sa.Index)
}

func (sa stockApi) Index(ctx *fiber.Ctx) error {
	return sa.respond(ctx, stockFilter(ctx))
}

func (sa stockApi) ByProduct(ctx *fiber.Ctx) error {
	filter := stockFilter(ctx)
	filter.ProductID = ctx.Params("productId")
	return sa.respond(ctx, filter)
}

func (sa stockApi) respond(ctx *fiber.Ctx, filter dto.StockFilter) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, meta, err := sa.stockService.Index(c, filter)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return listResponse(ctx, res, meta)
}

func (sa stockApi) Mutations(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := sa.stockService.Mutations(c, stockMutationFilter(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

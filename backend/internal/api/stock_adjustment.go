package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type stockAdjustmentApi struct {
	service domain.StockAdjustmentService
}

func NewStockAdjustment(app *fiber.App, service domain.StockAdjustmentService, jwtSecret string) {
	handler := stockAdjustmentApi{service: service}
	app.Get("/api/stock-adjustments", handler.Index)
	app.Get("/api/stock-adjustments/:id", handler.Show)
	app.Post(
		"/api/stock-adjustments",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleAdmin, domain.RoleWarehouseStaff),
		handler.Create,
	)
}

func (a stockAdjustmentApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateStockAdjustmentRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	res, err := a.service.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(res))
}

func (a stockAdjustmentApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := a.service.Index(c, historyFilter(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (a stockAdjustmentApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := a.service.Show(c, ctx.Params("id"))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

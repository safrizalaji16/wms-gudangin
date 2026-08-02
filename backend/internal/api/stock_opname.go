package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type stockOpnameApi struct {
	service domain.StockOpnameService
}

func NewStockOpname(app *fiber.App, service domain.StockOpnameService, jwtSecret string) {
	handler := stockOpnameApi{service: service}
	app.Get("/api/stock-opnames", handler.Index)
	app.Get("/api/stock-opnames/:id", handler.Show)
	app.Post(
		"/api/stock-opnames",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleAdmin, domain.RoleWarehouseStaff),
		handler.Create,
	)
}

func (a stockOpnameApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateStockOpnameRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	res, err := a.service.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(res))
}

func (a stockOpnameApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := a.service.Index(c, historyFilter(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (a stockOpnameApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := a.service.Show(c, ctx.Params("id"))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

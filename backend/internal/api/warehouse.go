package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type warehouseApi struct {
	warehouseService domain.WarehouseService
}

func NewWarehouse(app *fiber.App, warehouseService domain.WarehouseService, jwtSecret string) {
	w := warehouseApi{warehouseService: warehouseService}

	app.Get("/api/warehouses", w.Index)
	app.Get("/api/warehouses/:id", w.Show)
	app.Post("/api/warehouses",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		w.Create,
	)
	app.Put("/api/warehouses/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		w.Update,
	)
	app.Delete("/api/warehouses/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		w.Delete,
	)
}

func (w warehouseApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, meta, err := w.warehouseService.Index(c, listRequest(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}

	return listResponse(ctx, res, meta)
}

func (w warehouseApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateWarehouseRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	created, err := w.warehouseService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).
		JSON(dto.CreateResponseSuccess(created))
}

func (w warehouseApi) Update(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.UpdateWarehouseRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	req.WarehousePK = ctx.Params("id")
	err := w.warehouseService.Update(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(""))
}

func (w warehouseApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	err := w.warehouseService.Delete(c, currentUser(ctx), id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.SendStatus(http.StatusNoContent)
}

func (w warehouseApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	res, err := w.warehouseService.Show(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(res))
}

package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type supplierApi struct {
	supplierService domain.SupplierService
}

func NewSupplier(app *fiber.App, supplierService domain.SupplierService, jwtSecret string) {
	s := supplierApi{supplierService: supplierService}

	app.Get("/api/suppliers", s.Index)
	app.Get("/api/suppliers/:id", s.Show)
	app.Post("/api/suppliers",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		s.Create,
	)
	app.Put("/api/suppliers/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		s.Update,
	)
	app.Delete("/api/suppliers/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		s.Delete,
	)
}

func (s supplierApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, meta, err := s.supplierService.Index(c, listRequest(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}

	return listResponse(ctx, res, meta)
}

func (s supplierApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateSupplierRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	created, err := s.supplierService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).
		JSON(dto.CreateResponseSuccess(created))
}

func (s supplierApi) Update(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.UpdateSupplierRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	req.SupplierPK = ctx.Params("id")
	err := s.supplierService.Update(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(""))
}

func (s supplierApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	err := s.supplierService.Delete(c, currentUser(ctx), id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.SendStatus(http.StatusNoContent)
}

func (s supplierApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	res, err := s.supplierService.Show(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(res))
}

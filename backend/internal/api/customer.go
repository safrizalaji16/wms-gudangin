package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type customerApi struct {
	customerService domain.CustomerService
}

func NewCustomer(app *fiber.App, customerService domain.CustomerService, jwtSecret string) {
	ca := customerApi{customerService: customerService}

	app.Get("/api/customers", ca.Index)
	app.Get("/api/customers/:id", ca.Show)
	app.Post("/api/customers",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		ca.Create,
	)
	app.Put("/api/customers/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		ca.Update,
	)
	app.Delete("/api/customers/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		ca.Delete,
	)
}

func (ca customerApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, meta, err := ca.customerService.Index(c, listRequest(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}

	return listResponse(ctx, res, meta)
}

func (ca customerApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateCustomerRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	created, err := ca.customerService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).
		JSON(dto.CreateResponseSuccess(created))
}

func (ca customerApi) Update(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.UpdateCustomerRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	req.CustomerPK = ctx.Params("id")
	err := ca.customerService.Update(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(""))
}

func (ca customerApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	err := ca.customerService.Delete(c, currentUser(ctx), id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.SendStatus(http.StatusNoContent)
}

func (ca customerApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	res, err := ca.customerService.Show(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(res))
}

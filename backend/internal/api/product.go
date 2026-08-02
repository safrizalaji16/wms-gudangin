package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type productApi struct {
	productService domain.ProductService
}

func NewProduct(app *fiber.App, productService domain.ProductService, jwtSecret string) {
	p := productApi{productService: productService}

	app.Get("/api/products", p.Index)
	app.Get("/api/products/:id", p.Show)
	app.Post("/api/products",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		p.Create,
	)
	app.Put("/api/products/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		p.Update,
	)
	app.Delete("/api/products/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		p.Delete,
	)
}

func (p productApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, meta, err := p.productService.Index(c, listRequest(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}

	return listResponse(ctx, res, meta)
}

func (p productApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateProductRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	created, err := p.productService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).
		JSON(dto.CreateResponseSuccess(created))
}

func (p productApi) Update(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.UpdateProductRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	req.ProductPK = ctx.Params("id")
	err := p.productService.Update(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(""))
}

func (p productApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	err := p.productService.Delete(c, currentUser(ctx), id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.SendStatus(http.StatusNoContent)
}

func (p productApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	res, err := p.productService.Show(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).
		JSON(dto.CreateResponseSuccess(res))
}

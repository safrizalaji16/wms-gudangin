package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type inboundApi struct {
	inboundService domain.InboundService
}

func NewInbound(app *fiber.App, inboundService domain.InboundService, jwtSecret string) {
	ia := inboundApi{inboundService: inboundService}

	app.Get("/api/inbound", ia.Index)
	app.Get("/api/inbound/:id", ia.Show)
	app.Post("/api/inbound",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin, domain.RoleWarehouseStaff),
		ia.Create,
	)
	app.Delete("/api/inbound/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		ia.Delete,
	)
	app.Post("/api/inbound/:id/cancel",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		ia.Cancel,
	)
}

func (ia inboundApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	filter := listRequest(ctx)
	if filter.HasPagination() {
		res, err := ia.inboundService.IndexPaginated(c, filter)
		if err != nil {
			return errorResponse(ctx, err)
		}
		return ctx.JSON(dto.CreateResponseSuccess(res))
	}

	res, err := ia.inboundService.Index(c)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (ia inboundApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")

	res, err := ia.inboundService.Show(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (ia inboundApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateInboundRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	err := ia.inboundService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(""))
}

func (ia inboundApi) Cancel(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")

	var body struct {
		Reason string `json:"reason"`
	}
	_ = ctx.BodyParser(&body)

	req := dto.CancelTransactionRequest{
		ID:     id,
		Reason: body.Reason,
	}

	err := ia.inboundService.Cancel(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusOK).JSON(dto.CreateResponseSuccess(""))
}

func (ia inboundApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")

	err := ia.inboundService.Delete(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.SendStatus(http.StatusNoContent)
}

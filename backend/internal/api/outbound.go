package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type outboundApi struct {
	outboundService domain.OutboundService
}

func NewOutbound(app *fiber.App, outboundService domain.OutboundService, jwtSecret string) {
	oa := outboundApi{outboundService: outboundService}

	app.Get("/api/outbound", oa.Index)
	app.Get("/api/outbound/:id", oa.Show)
	app.Post("/api/outbound",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin, domain.RoleWarehouseStaff),
		oa.Create,
	)
	app.Delete("/api/outbound/:id",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		oa.Delete,
	)
	app.Post("/api/outbound/:id/cancel",
		AuthMiddleware(jwtSecret),
		RequireRoles(domain.RoleOwner, domain.RoleAdmin),
		oa.Cancel,
	)
}

func (oa outboundApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	filter := listRequest(ctx)
	if filter.HasPagination() {
		res, err := oa.outboundService.IndexPaginated(c, filter)
		if err != nil {
			return errorResponse(ctx, err)
		}
		return ctx.JSON(dto.CreateResponseSuccess(res))
	}

	res, err := oa.outboundService.Index(c)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (oa outboundApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	res, err := oa.outboundService.Show(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (oa outboundApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateOutboundRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}
	err := oa.outboundService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(""))
}

func (oa outboundApi) Cancel(ctx *fiber.Ctx) error {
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
	err := oa.outboundService.Cancel(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusOK).JSON(dto.CreateResponseSuccess(""))
}

func (oa outboundApi) Delete(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	id := ctx.Params("id")
	err := oa.outboundService.Delete(c, id)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.SendStatus(http.StatusNoContent)
}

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

func NewOutbound(app *fiber.App, outboundService domain.OutboundService) {
	oa := outboundApi{outboundService: outboundService}
	app.Get("/api/outbound", oa.Index)
	app.Get("/api/outbound/:id", oa.Show)
	app.Post("/api/outbound", operatorsOnly, oa.Create)
	app.Post("/api/outbound/:id/cancel", managersOnly, oa.Cancel)
}

func (oa outboundApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := oa.outboundService.Index(c, transactionFilter(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (oa outboundApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := oa.outboundService.Show(c, ctx.Params("id"))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (oa outboundApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateOutboundRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	res, err := oa.outboundService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(res))
}

func (oa outboundApi) Cancel(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CancelTransactionRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	req.ID = ctx.Params("id")
	if err := oa.outboundService.Cancel(c, currentUser(ctx), req); err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(""))
}

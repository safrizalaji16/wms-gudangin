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

func NewInbound(app *fiber.App, inboundService domain.InboundService) {
	ia := inboundApi{inboundService: inboundService}
	app.Get("/api/inbound", ia.Index)
	app.Get("/api/inbound/:id", ia.Show)
	app.Post("/api/inbound", operatorsOnly, ia.Create)
	app.Post("/api/inbound/:id/cancel", managersOnly, ia.Cancel)
}

func (ia inboundApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := ia.inboundService.Index(c, transactionFilter(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (ia inboundApi) Show(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := ia.inboundService.Show(c, ctx.Params("id"))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (ia inboundApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateInboundRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	res, err := ia.inboundService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(res))
}

func (ia inboundApi) Cancel(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CancelTransactionRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	req.ID = ctx.Params("id")
	if err := ia.inboundService.Cancel(c, currentUser(ctx), req); err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(""))
}

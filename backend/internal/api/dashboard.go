package api

import (
	"backend/domain"
	"backend/dto"

	"github.com/gofiber/fiber/v2"
)

type dashboardApi struct {
	dashboardService domain.DashboardService
}

func NewDashboard(app *fiber.App, dashboardService domain.DashboardService) {
	handler := dashboardApi{dashboardService: dashboardService}
	app.Get("/api/dashboard", handler.Summary)
}

func (d dashboardApi) Summary(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := d.dashboardService.Summary(c)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

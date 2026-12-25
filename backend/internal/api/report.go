package api

import (
	"backend/domain"
	"backend/dto"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type reportApi struct {
	reportService domain.ReportService
}

func NewReport(app *fiber.App, reportService domain.ReportService) {
	handler := reportApi{reportService: reportService}
	app.Get("/api/reports/stock", managersOnly, handler.Stock)
	app.Get("/api/reports/stock-mutations", managersOnly, handler.StockMutations)
}

func (r reportApi) Stock(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	file, err := r.reportService.Stock(c, stockFilter(ctx), reportFormat(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return sendReport(ctx, file)
}

func (r reportApi) StockMutations(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	file, err := r.reportService.StockMutations(c, stockMutationFilter(ctx), reportFormat(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return sendReport(ctx, file)
}

func reportFormat(ctx *fiber.Ctx) string {
	return strings.ToLower(ctx.Query("format", dto.ReportFormatExcel))
}

func sendReport(ctx *fiber.Ctx, file dto.ReportFile) error {
	ctx.Attachment(file.Name)
	ctx.Set(fiber.HeaderContentType, file.ContentType)
	return ctx.Send(file.Content)
}

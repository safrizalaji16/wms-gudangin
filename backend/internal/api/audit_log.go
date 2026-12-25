package api

import (
	"backend/domain"
	"backend/dto"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type auditLogApi struct {
	auditTrailService domain.AuditTrailService
}

func NewAuditLog(app *fiber.App, auditTrailService domain.AuditTrailService) {
	handler := auditLogApi{auditTrailService: auditTrailService}
	app.Get("/api/audit-logs", ownerOnly, handler.Index)
}

func (a auditLogApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	page, limit := pageAndLimit(ctx)
	res, err := a.auditTrailService.Index(c, dto.AuditLogFilter{
		Page:       page,
		Limit:      limit,
		Search:     queryText(ctx, "search"),
		Action:     strings.ToUpper(queryText(ctx, "action")),
		EntityType: strings.ToLower(queryText(ctx, "entityType")),
		StartDate:  queryText(ctx, "startDate"),
		EndDate:    queryText(ctx, "endDate"),
	})
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

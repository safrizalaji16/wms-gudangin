package api

import (
	"backend/dto"
	"backend/internal/config"
	"backend/internal/util"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

var requestTimeout = 10 * time.Second
var defaultPageLimit = 10
var maxPageLimit = 100

func ConfigureRuntime(conf config.Config) {
	requestTimeout = time.Duration(conf.Server.RequestTimeoutSeconds) * time.Second
	defaultPageLimit = conf.Pagination.DefaultLimit
	maxPageLimit = conf.Pagination.MaxLimit
}

func requestContext(ctx *fiber.Ctx) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx.Context(), requestTimeout)
}

func listRequest(ctx *fiber.Ctx) dto.ListRequest {
	page, _ := strconv.Atoi(ctx.Query("page"))
	limit, _ := strconv.Atoi(ctx.Query("limit"))

	if page < 0 {
		page = 1
	}
	if limit < 0 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	return dto.ListRequest{
		Search: strings.TrimSpace(ctx.Query("search")),
		Page:   page,
		Limit:  limit,
	}
}

func historyFilter(ctx *fiber.Ctx) dto.HistoryFilter {
	page, _ := strconv.Atoi(ctx.Query("page"))
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	if page < 0 {
		page = 1
	}
	if limit < 0 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	return dto.HistoryFilter{
		Page:        page,
		Limit:       limit,
		WarehouseID: strings.TrimSpace(ctx.Query("warehouseId")),
		StartDate:   strings.TrimSpace(ctx.Query("startDate")),
		EndDate:     strings.TrimSpace(ctx.Query("endDate")),
	}
}

func validateRequest[T any](ctx *fiber.Ctx, req *T) error {
	if err := ctx.BodyParser(req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dto.CreateResponseError(err.Error()))
	}

	fails := util.Validate(*req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusBadRequest).
			JSON(dto.CreateResponseErrorData("Validation failed", fails))
	}

	return nil
}

func errorResponse(ctx *fiber.Ctx, err error) error {
	status := http.StatusInternalServerError
	message := err.Error()

	if errors.Is(err, util.ErrNotFound) {
		status = http.StatusNotFound
	} else if errors.Is(err, util.ErrConflict) {
		status = http.StatusConflict
	} else if errors.Is(err, util.ErrUnauthorized) {
		status = http.StatusUnauthorized
	} else if errors.Is(err, util.ErrForbidden) {
		status = http.StatusForbidden
	} else if strings.Contains(strings.ToLower(message), "is required") {
		status = http.StatusBadRequest
	}

	return ctx.Status(status).JSON(dto.CreateResponseError(message))
}

func listResponse[T any](ctx *fiber.Ctx, data []T, meta dto.PaginationMeta) error {
	if meta.Page > 0 && meta.Limit > 0 {
		return ctx.JSON(dto.CreateResponseSuccessWithMeta(data, meta))
	}

	return ctx.JSON(dto.CreateResponseSuccess(data))
}

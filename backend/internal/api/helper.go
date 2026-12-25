package api

import (
	"backend/dto"
	"backend/internal/config"
	"backend/internal/util"
	"context"
	"errors"
	"log"
	"net/http"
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

func queryText(ctx *fiber.Ctx, name string) string {
	return strings.TrimSpace(ctx.Query(name))
}

// listRequest reads the search, sort and page parameters. Pagination is
// optional: without page and limit the caller gets every row.
func listRequest(ctx *fiber.Ctx) dto.ListRequest {
	request := dto.ListRequest{
		Search:  queryText(ctx, "search"),
		SortBy:  queryText(ctx, "sortBy"),
		SortDir: strings.ToLower(queryText(ctx, "sortDir")),
	}
	if ctx.Query("page") != "" || ctx.Query("limit") != "" {
		request.Page, request.Limit = pageAndLimit(ctx)
	}
	return request
}

// pagedListRequest is listRequest for data that grows without bound, so it
// always returns one page.
func pagedListRequest(ctx *fiber.Ctx) dto.ListRequest {
	request := listRequest(ctx)
	request.Page, request.Limit = pageAndLimit(ctx)
	return request
}

func pageAndLimit(ctx *fiber.Ctx) (int, int) {
	page := max(ctx.QueryInt("page", 1), 1)
	limit := ctx.QueryInt("limit", defaultPageLimit)
	if limit < 1 {
		limit = defaultPageLimit
	}
	return page, min(limit, maxPageLimit)
}

func transactionFilter(ctx *fiber.Ctx) dto.TransactionFilter {
	return dto.TransactionFilter{
		ListRequest: pagedListRequest(ctx),
		WarehouseID: queryText(ctx, "warehouseId"),
		Status:      strings.ToUpper(queryText(ctx, "status")),
		StartDate:   queryText(ctx, "startDate"),
		EndDate:     queryText(ctx, "endDate"),
	}
}

func historyFilter(ctx *fiber.Ctx) dto.HistoryFilter {
	page, limit := pageAndLimit(ctx)
	return dto.HistoryFilter{
		Page:        page,
		Limit:       limit,
		Search:      queryText(ctx, "search"),
		WarehouseID: queryText(ctx, "warehouseId"),
		StartDate:   queryText(ctx, "startDate"),
		EndDate:     queryText(ctx, "endDate"),
	}
}

func stockFilter(ctx *fiber.Ctx) dto.StockFilter {
	return dto.StockFilter{
		ListRequest: listRequest(ctx),
		WarehouseID: queryText(ctx, "warehouseId"),
		ProductID:   queryText(ctx, "productId"),
	}
}

func stockMutationFilter(ctx *fiber.Ctx) dto.StockMutationFilter {
	page, limit := pageAndLimit(ctx)
	return dto.StockMutationFilter{
		Source:      queryText(ctx, "source"),
		ProductID:   queryText(ctx, "productId"),
		WarehouseID: queryText(ctx, "warehouseId"),
		StartDate:   queryText(ctx, "startDate"),
		EndDate:     queryText(ctx, "endDate"),
		Page:        page,
		Limit:       limit,
	}
}

// validateRequest parses and validates the body. When it returns false the 400
// response has already been written and the handler must return err.
func validateRequest[T any](ctx *fiber.Ctx, req *T) (bool, error) {
	if err := ctx.BodyParser(req); err != nil {
		return false, ctx.Status(http.StatusBadRequest).JSON(dto.CreateResponseError("Isi permintaan tidak dapat dibaca"))
	}

	fails := util.Validate(*req)
	if len(fails) > 0 {
		return false, ctx.Status(http.StatusBadRequest).
			JSON(dto.CreateResponseErrorData("Data yang dikirim belum valid", fails))
	}

	return true, nil
}

var errorStatuses = []struct {
	kind   error
	status int
}{
	{util.ErrInvalid, http.StatusBadRequest},
	{util.ErrUnauthorized, http.StatusUnauthorized},
	{util.ErrForbidden, http.StatusForbidden},
	{util.ErrNotFound, http.StatusNotFound},
	{util.ErrConflict, http.StatusConflict},
}

// errorResponse maps known error kinds to their status. Everything else is
// logged and answered with a generic message, so internals never leak.
func errorResponse(ctx *fiber.Ctx, err error) error {
	for _, known := range errorStatuses {
		if errors.Is(err, known.kind) {
			return ctx.Status(known.status).JSON(dto.CreateResponseError(err.Error()))
		}
	}

	log.Printf("request failed: requestId=%v method=%s path=%s error=%v", ctx.Locals("requestid"), ctx.Method(), ctx.Path(), err)
	if errors.Is(err, context.DeadlineExceeded) {
		return ctx.Status(http.StatusGatewayTimeout).JSON(dto.CreateResponseError("Permintaan terlalu lama diproses, silakan coba lagi"))
	}
	return ctx.Status(http.StatusInternalServerError).JSON(dto.CreateResponseError("Terjadi kesalahan pada server"))
}

var fiberErrorMessages = map[int]string{
	http.StatusNotFound:              "Endpoint tidak ditemukan",
	http.StatusMethodNotAllowed:      "Metode tidak didukung untuk endpoint ini",
	http.StatusRequestEntityTooLarge: "Ukuran permintaan terlalu besar",
}

// ErrorHandler answers errors raised by Fiber itself, such as unknown routes,
// in the standard error format.
func ErrorHandler(ctx *fiber.Ctx, err error) error {
	var fiberError *fiber.Error
	if !errors.As(err, &fiberError) || fiberError.Code >= http.StatusInternalServerError {
		return errorResponse(ctx, err)
	}
	message, ok := fiberErrorMessages[fiberError.Code]
	if !ok {
		message = http.StatusText(fiberError.Code)
	}
	return ctx.Status(fiberError.Code).JSON(dto.CreateResponseError(message))
}

func listResponse[T any](ctx *fiber.Ctx, data []T, meta dto.PaginationMeta) error {
	if data == nil {
		data = []T{}
	}
	if meta.Page > 0 && meta.Limit > 0 {
		return ctx.JSON(dto.CreateResponseSuccessWithMeta(data, meta))
	}
	return ctx.JSON(dto.CreateResponseSuccess(data))
}

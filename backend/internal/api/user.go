package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type userApi struct {
	userService domain.UserService
}

func NewUser(app *fiber.App, userService domain.UserService) {
	handler := userApi{userService: userService}
	app.Get("/api/users", ownerOnly, handler.Index)
	app.Post("/api/users", ownerOnly, handler.Create)
	app.Put("/api/users/:id", ownerOnly, handler.Update)
	app.Put("/api/users/:id/password", ownerOnly, handler.ResetPassword)
}

func (u userApi) Index(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := u.userService.Index(c, pagedListRequest(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (u userApi) Create(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateUserRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	res, err := u.userService.Create(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(res))
}

func (u userApi) Update(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.UpdateUserRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	req.UserID = ctx.Params("id")
	res, err := u.userService.Update(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (u userApi) ResetPassword(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.ResetPasswordRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	req.UserID = ctx.Params("id")
	if err := u.userService.ResetPassword(c, currentUser(ctx), req); err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(""))
}

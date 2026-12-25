package api

import (
	"backend/domain"
	"backend/dto"

	"github.com/gofiber/fiber/v2"
)

type authApi struct {
	authService domain.AuthService
	userService domain.UserService
}

// NewLogin registers the only business endpoint that needs no token.
func NewLogin(app *fiber.App, authService domain.AuthService) {
	handler := authApi{authService: authService}
	app.Post("/api/auth/login", append(limitFailedLogins(), handler.Login)...)
}

func NewAccount(app *fiber.App, authService domain.AuthService, userService domain.UserService) {
	handler := authApi{authService: authService, userService: userService}
	app.Get("/api/auth/me", handler.Me)
	app.Put("/api/auth/password", handler.ChangePassword)
}

func (a authApi) Login(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.LoginRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	res, err := a.authService.Login(c, req)
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (a authApi) Me(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	res, err := a.authService.Profile(c, currentUser(ctx))
	if err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(res))
}

func (a authApi) ChangePassword(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.ChangePasswordRequest
	if valid, err := validateRequest(ctx, &req); !valid {
		return err
	}

	if err := a.userService.ChangeOwnPassword(c, currentUser(ctx), req); err != nil {
		return errorResponse(ctx, err)
	}
	return ctx.JSON(dto.CreateResponseSuccess(""))
}

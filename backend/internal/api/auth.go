package api

import (
	"backend/domain"
	"backend/dto"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type authApi struct {
	authService domain.AuthService
}

func NewAuth(app *fiber.App, authService domain.AuthService, jwtSecret string) {
	handler := authApi{authService: authService}

	app.Post("/api/auth/login", handler.Login)
	app.Post("/api/users", AuthMiddleware(jwtSecret), RequireRoles(domain.RoleOwner, domain.RoleAdmin), handler.CreateUser)
}

func (a authApi) Login(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.LoginRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	res, err := a.authService.Login(c, req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusOK).JSON(dto.CreateResponseSuccess(res))
}

func (a authApi) CreateUser(ctx *fiber.Ctx) error {
	c, cancel := requestContext(ctx)
	defer cancel()

	var req dto.CreateUserRequest
	if err := validateRequest(ctx, &req); err != nil {
		return err
	}

	res, err := a.authService.CreateUser(c, currentUser(ctx), req)
	if err != nil {
		return errorResponse(ctx, err)
	}

	return ctx.Status(http.StatusCreated).JSON(dto.CreateResponseSuccess(res))
}

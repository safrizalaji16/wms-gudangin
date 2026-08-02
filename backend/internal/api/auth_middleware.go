package api

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/service"
	"backend/internal/util"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		header := ctx.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return ctx.Status(http.StatusUnauthorized).JSON(dto.CreateResponseError(util.ErrUnauthorized.Error()))
		}

		authUser, err := service.ValidateToken(jwtSecret, strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			return ctx.Status(http.StatusUnauthorized).JSON(dto.CreateResponseError(util.ErrUnauthorized.Error()))
		}

		ctx.Locals("authUser", authUser)
		return ctx.Next()
	}
}

func RequireRoles(roles ...string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		authUser, ok := ctx.Locals("authUser").(domain.AuthUser)
		if !ok {
			return ctx.Status(http.StatusUnauthorized).JSON(dto.CreateResponseError(util.ErrUnauthorized.Error()))
		}
		if !service.CanAccess(authUser.Role, roles...) {
			return ctx.Status(http.StatusForbidden).JSON(dto.CreateResponseError(util.ErrForbidden.Error()))
		}
		return ctx.Next()
	}
}

func currentUser(ctx *fiber.Ctx) domain.AuthUser {
	authUser, _ := ctx.Locals("authUser").(domain.AuthUser)
	return authUser
}

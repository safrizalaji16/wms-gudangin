package api

import (
	"backend/domain"
	"backend/internal/service"
	"backend/internal/util"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const authUserKey = "authUser"

var (
	ownerOnly     = RequireRoles(domain.RoleOwner)
	managersOnly  = RequireRoles(domain.RoleOwner, domain.RoleAdmin)
	operatorsOnly = RequireRoles(domain.RoleOwner, domain.RoleAdmin, domain.RoleWarehouseStaff)
)

// Authenticate rejects requests without a valid bearer token. It is mounted on
// the whole /api prefix, so a new route is protected unless it is registered
// before this middleware.
func Authenticate(authService domain.AuthService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		token, ok := strings.CutPrefix(ctx.Get(fiber.HeaderAuthorization), "Bearer ")
		if !ok || token == "" {
			return errorResponse(ctx, util.ErrUnauthorized)
		}

		c, cancel := requestContext(ctx)
		defer cancel()
		authUser, err := authService.Authenticate(c, token)
		if err != nil {
			return errorResponse(ctx, err)
		}

		ctx.Locals(authUserKey, authUser)
		return ctx.Next()
	}
}

// RequireRoles admits the listed roles. OWNER always passes.
func RequireRoles(roles ...string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		authUser, ok := ctx.Locals(authUserKey).(domain.AuthUser)
		if !ok {
			return errorResponse(ctx, util.ErrUnauthorized)
		}
		if !service.CanAccess(authUser.Role, roles...) {
			return errorResponse(ctx, util.ErrForbidden)
		}
		return ctx.Next()
	}
}

func currentUser(ctx *fiber.Ctx) domain.AuthUser {
	authUser, _ := ctx.Locals(authUserKey).(domain.AuthUser)
	return authUser
}

package api

import (
	"backend/dto"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/utils"
)

const (
	loginWindow               = 5 * time.Minute
	maxFailedLoginsPerAccount = 10
	maxFailedLoginsPerAddress = 100
)

// limitFailedLogins slows password guessing. The first limit stops attempts on
// one account from one address, the second stops one address from trying many
// accounts. Successful logins do not count.
func limitFailedLogins() []fiber.Handler {
	perAccount := func(ctx *fiber.Ctx) string {
		var req dto.LoginRequest
		_ = ctx.BodyParser(&req) // An unreadable body is rejected by the handler.
		return ctx.IP() + "|" + strings.ToLower(strings.TrimSpace(req.Email))
	}
	perAddress := func(ctx *fiber.Ctx) string {
		// Fiber reuses the request buffer, so the key must own its memory.
		return utils.CopyString(ctx.IP())
	}
	return []fiber.Handler{
		failedLoginLimiter(maxFailedLoginsPerAddress, perAddress),
		failedLoginLimiter(maxFailedLoginsPerAccount, perAccount),
	}
}

func failedLoginLimiter(maxFailures int, key func(*fiber.Ctx) string) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:                    maxFailures,
		Expiration:             loginWindow,
		KeyGenerator:           key,
		SkipSuccessfulRequests: true,
		LimitReached: func(ctx *fiber.Ctx) error {
			return ctx.Status(http.StatusTooManyRequests).
				JSON(dto.CreateResponseError("Terlalu banyak percobaan login. Coba lagi dalam beberapa menit"))
		},
	})
}

package api

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type stockReadService struct{ domain.StockService }

func (stockReadService) Index(context.Context, dto.StockFilter) ([]dto.StockData, dto.PaginationMeta, error) {
	return []dto.StockData{}, dto.PaginationMeta{}, nil
}

type tokenAuthService struct {
	domain.AuthService
	users map[string]domain.AuthUser
}

func (s tokenAuthService) Authenticate(_ context.Context, token string) (domain.AuthUser, error) {
	user, ok := s.users[token]
	if !ok {
		return domain.AuthUser{}, util.ErrUnauthorized
	}
	return user, nil
}

func TestStockRequiresAuthentication(t *testing.T) {
	app := fiber.New()
	app.Use("/api", Authenticate(tokenAuthService{users: map[string]domain.AuthUser{"valid": {UserID: "staff", Role: domain.RoleWarehouseStaff}}}))
	NewStock(app, stockReadService{})

	for header, want := range map[string]int{"": 401, "valid": 401, "Bearer ": 401, "Bearer wrong": 401, "Bearer valid": 200} {
		req := httptest.NewRequest("GET", "/api/stock", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("Authorization %q: status %d, want %d", header, res.StatusCode, want)
		}
	}
}

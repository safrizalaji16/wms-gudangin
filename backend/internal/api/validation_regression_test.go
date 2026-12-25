package api

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/util"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type recordingAuthService struct {
	domain.AuthService
	calls int
	err   error
}

func (s *recordingAuthService) Login(context.Context, dto.LoginRequest) (dto.LoginResponse, error) {
	s.calls++
	return dto.LoginResponse{}, s.err
}

func postLogin(t *testing.T, app *fiber.App, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(content)
}

func TestInvalidLoginNeverCallsService(t *testing.T) {
	for _, body := range []string{`{`, `{}`, `{"email":"not-an-email","password":"x"}`} {
		t.Run(body, func(t *testing.T) {
			svc := &recordingAuthService{}
			app := fiber.New()
			NewLogin(app, svc)
			status, _ := postLogin(t, app, body)
			if svc.calls != 0 {
				t.Fatalf("invalid payload reached service %d times", svc.calls)
			}
			if status != 400 {
				t.Fatalf("status=%d, want 400", status)
			}
		})
	}
}

func TestFailedLoginsAreLimitedPerAccount(t *testing.T) {
	svc := &recordingAuthService{err: util.ErrUnauthorized}
	app := fiber.New()
	NewLogin(app, svc)
	attempt := func(email string) int {
		status, _ := postLogin(t, app, fmt.Sprintf(`{"email":%q,"password":"x"}`, email))
		return status
	}
	for range maxFailedLoginsPerAccount {
		if status := attempt("owner@example.com"); status != 401 {
			t.Fatalf("status=%d, want 401 before the limit", status)
		}
	}
	if status := attempt("OWNER@example.com"); status != 429 {
		t.Fatalf("status=%d, want 429 after the limit", status)
	}
	if status := attempt("admin@example.com"); status != 401 {
		t.Fatalf("another account must not be blocked, got %d", status)
	}
}

func TestSuccessfulLoginsAreNotLimited(t *testing.T) {
	app := fiber.New()
	NewLogin(app, &recordingAuthService{})
	for range maxFailedLoginsPerAccount + 5 {
		if status, _ := postLogin(t, app, `{"email":"owner@example.com","password":"x"}`); status != 200 {
			t.Fatalf("status=%d, want 200", status)
		}
	}
}

func TestInternalErrorsAreNotExposed(t *testing.T) {
	app := fiber.New()
	NewLogin(app, &recordingAuthService{err: errors.New(`pq: relation "users" does not exist`)})
	status, body := postLogin(t, app, `{"email":"owner@example.com","password":"x"}`)
	if status != 500 || strings.Contains(body, "pq:") {
		t.Fatalf("internal detail leaked: %d %s", status, body)
	}
}

func TestOpenAPISpecIsSerializableAndResolvesReferences(t *testing.T) {
	raw, err := json.Marshal(openAPISpec())
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	for _, part := range strings.Split(string(raw), `"#/components/schemas/`)[1:] {
		name, _, _ := strings.Cut(part, `"`)
		if _, ok := spec.Components.Schemas[name]; !ok {
			t.Errorf("schema %s is referenced but not defined", name)
		}
	}
}

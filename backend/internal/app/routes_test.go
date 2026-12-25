package app

import (
	"backend/internal/config"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func testConfig() config.Config {
	return config.Config{
		App:        config.App{Env: config.EnvTest},
		Server:     config.Server{ReadTimeoutSeconds: 10, WriteTimeoutSeconds: 10, IdleTimeoutSeconds: 10, RequestTimeoutSeconds: 10, BodyLimitBytes: 64 * 1024},
		Database:   config.Database{Tz: "Asia/Jakarta"},
		JWT:        config.JWT{Secret: "test-secret", ExpirationHours: 1},
		CORS:       config.CORS{AllowOrigins: "http://localhost:5173", AllowMethods: "GET,POST,PUT,DELETE", AllowHeaders: "Content-Type,Authorization"},
		Security:   config.Security{EnableSecurityHeaders: true},
		Pagination: config.Pagination{DefaultLimit: 10, MaxLimit: 100},
	}
}

// newOfflineApp builds the application on a database that is never contacted.
func newOfflineApp(t *testing.T) *fiber.App {
	t.Helper()
	db, err := sql.Open("postgres", "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	server, err := New(testConfig(), db)
	if err != nil {
		t.Fatal(err)
	}
	return server
}

func registeredRoutes(server *fiber.App) []string {
	var routes []string
	for _, route := range server.GetRoutes(true) {
		if route.Method != http.MethodHead {
			routes = append(routes, route.Method+" "+route.Path)
		}
	}
	slices.Sort(routes)
	return slices.Compact(routes)
}

var publicRoutes = []string{
	"GET /health", "GET /ready", "GET /api/docs", "GET /api/docs/openapi.json", "POST /api/auth/login",
}

func TestEveryOtherRouteRequiresAToken(t *testing.T) {
	server := newOfflineApp(t)
	protected := 0
	for _, route := range registeredRoutes(server) {
		if slices.Contains(publicRoutes, route) {
			continue
		}
		protected++
		method, path, _ := strings.Cut(route, " ")
		res, err := server.Test(httptest.NewRequest(method, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s answered %d without a token", route, res.StatusCode)
		}
	}
	if protected < 30 {
		t.Fatalf("only %d protected routes found, the route list looks incomplete", protected)
	}
}

func TestDocsMatchRoutes(t *testing.T) {
	server := newOfflineApp(t)
	res, err := server.Test(httptest.NewRequest("GET", "/api/docs/openapi.json", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	documented := []string{"GET /api/docs", "GET /api/docs/openapi.json"}
	parameter := regexp.MustCompile(`\{(\w+)\}`)
	for path, operations := range spec.Paths {
		for method := range operations {
			documented = append(documented, strings.ToUpper(method)+" "+parameter.ReplaceAllString(path, ":$1"))
		}
	}
	slices.Sort(documented)
	registered := registeredRoutes(server)
	for _, route := range registered {
		if !slices.Contains(documented, route) {
			t.Errorf("%s is registered but not documented", route)
		}
	}
	for _, route := range documented {
		if !slices.Contains(registered, route) {
			t.Errorf("%s is documented but not registered", route)
		}
	}
}

func TestFrameworkErrorsKeepTheirStatus(t *testing.T) {
	server := newOfflineApp(t)
	oversized := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(strings.Repeat("x", 65*1024)))
	for name, test := range map[string]struct {
		request *http.Request
		status  int
	}{
		"unknown page":     {httptest.NewRequest("GET", "/unknown", nil), 404},
		"method":           {httptest.NewRequest("DELETE", "/health", nil), 405},
		"database offline": {httptest.NewRequest("GET", "/ready", nil), 503},
		"unknown api path": {httptest.NewRequest("GET", "/api/unknown", nil), 401},
	} {
		res, err := server.Test(test.request, 5000)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		res.Body.Close()
		if res.StatusCode != test.status {
			t.Errorf("%s: status %d, want %d", name, res.StatusCode, test.status)
		}
	}
	res, err := server.Test(oversized)
	if err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusRequestEntityTooLarge {
			t.Errorf("oversized body: status %d, want 413", res.StatusCode)
		}
	} else if !strings.Contains(err.Error(), "body size exceeds") {
		t.Errorf("oversized body: %v", err)
	}
}

package app

import (
	"database/sql"
	"log"
	"time"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/connection"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

type Application struct {
	Config *config.Config
	DB     *sql.DB
	Fiber  *fiber.App
}

func New() *Application {
	cnf := config.Get()
	dbConnection := connection.GetDatabase(cnf.Database)
	api.ConfigureRuntime(*cnf)
	fiberApp := fiber.New(fiber.Config{
		BodyLimit:         cnf.Server.BodyLimitBytes,
		ReadTimeout:       time.Duration(cnf.Server.ReadTimeoutSeconds) * time.Second,
		WriteTimeout:      time.Duration(cnf.Server.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:       time.Duration(cnf.Server.IdleTimeoutSeconds) * time.Second,
		ProxyHeader:       fiber.HeaderXForwardedFor,
		TrustedProxies:    cnf.Server.TrustedProxies,
		EnablePrintRoutes: cnf.App.Env == "development",
		// Prevent raw Fiber/Go internal error details from reaching clients
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).
				JSON(map[string]any{"success": false, "message": "internal server error"})
		},
	})
	fiberApp.Use(recover.New())
	fiberApp.Use(requestid.New())
	fiberApp.Use(logger.New(logger.Config{
		Format: `{"time":"${time}","level":"info","requestId":"${locals:requestid}","status":${status},"method":"${method}","path":"${path}","latency":"${latency}","ip":"${ip}","error":"${error}"}` + "\n",
	}))
	if cnf.Security.EnableSecurityHeaders {
		fiberApp.Use(helmet.New())
	}
	fiberApp.Use(cors.New(cors.Config{
		AllowOrigins: cnf.CORS.AllowOrigins,
		AllowMethods: cnf.CORS.AllowMethods,
		AllowHeaders: cnf.CORS.AllowHeaders,
	}))

	log.Printf("starting Gudangin WMS env=%s host=%s port=%s db_host=%s db_name=%s cors_origins=%s",
		cnf.App.Env,
		cnf.Server.Host,
		cnf.Server.Port,
		cnf.Database.Host,
		cnf.Database.Name,
		cnf.CORS.AllowOrigins,
	)

	registerRoutes(fiberApp, dbConnection, *cnf)

	return &Application{
		Config: cnf,
		DB:     dbConnection,
		Fiber:  fiberApp,
	}
}

func registerRoutes(fiberApp *fiber.App, dbConnection *sql.DB, cnf config.Config) {
	api.NewHealth(fiberApp, dbConnection)
	authRepository := repository.NewAuth(dbConnection)
	supplierRepository := repository.NewSupplier(dbConnection)
	customerRepository := repository.NewCustomer(dbConnection)
	productRepository := repository.NewProduct(dbConnection)
	warehouseRepository := repository.NewWarehouse(dbConnection)
	inboundRepository := repository.NewInbound(dbConnection)
	outboundRepository := repository.NewOutbound(dbConnection)
	stockRepository := repository.NewStock(dbConnection)
	auditRepository := repository.NewAudit(dbConnection)
	stockAdjustmentRepository := repository.NewStockAdjustment(dbConnection)
	stockOpnameRepository := repository.NewStockOpname(dbConnection)

	auditService := service.NewAudit(auditRepository)
	authService := service.NewAuth(authRepository, auditService, cnf.JWT.Secret, time.Duration(cnf.JWT.ExpirationHours)*time.Hour)
	supplierService := service.NewSupplier(supplierRepository, auditService)
	customerService := service.NewCustomer(customerRepository, auditService)
	productService := service.NewProduct(productRepository, auditService)
	warehouseService := service.NewWarehouse(warehouseRepository, auditService)
	inboundService := service.NewInboundService(
		inboundRepository,
		stockRepository,
		productRepository,
		warehouseRepository,
		supplierRepository,
		auditService,
	)
	outboundService := service.NewOutboundService(
		outboundRepository,
		stockRepository,
		productRepository,
		warehouseRepository,
		customerRepository,
		auditService,
	)
	stockService := service.NewStockService(stockRepository)
	stockAdjustmentService := service.NewStockAdjustment(
		stockAdjustmentRepository,
		auditService,
		stockRepository,
		productRepository,
		warehouseRepository,
	)
	stockOpnameService := service.NewStockOpname(
		stockOpnameRepository,
		stockAdjustmentRepository,
		auditService,
		stockRepository,
		productRepository,
		warehouseRepository,
	)

	api.NewAuth(fiberApp, authService, cnf.JWT.Secret)
	api.NewDocs(fiberApp)
	api.NewSupplier(fiberApp, supplierService, cnf.JWT.Secret)
	api.NewCustomer(fiberApp, customerService, cnf.JWT.Secret)
	api.NewProduct(fiberApp, productService, cnf.JWT.Secret)
	api.NewWarehouse(fiberApp, warehouseService, cnf.JWT.Secret)
	api.NewInbound(fiberApp, inboundService, cnf.JWT.Secret)
	api.NewOutbound(fiberApp, outboundService, cnf.JWT.Secret)
	api.NewStock(fiberApp, stockService)
	api.NewStockAdjustment(fiberApp, stockAdjustmentService, cnf.JWT.Secret)
	api.NewStockOpname(fiberApp, stockOpnameService, cnf.JWT.Secret)
}

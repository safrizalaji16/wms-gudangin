package app

import (
	"database/sql"
	"time"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

// New builds the HTTP application on an open database.
func New(cnf config.Config, db *sql.DB) (*fiber.App, error) {
	if err := cnf.Validate(); err != nil {
		return nil, err
	}
	location, err := cnf.Database.Location()
	if err != nil {
		return nil, err
	}

	api.ConfigureRuntime(cnf)
	fiberApp := fiber.New(fiber.Config{
		AppName:               "Gudangin WMS",
		DisableStartupMessage: true,
		BodyLimit:             cnf.Server.BodyLimitBytes,
		ReadTimeout:           time.Duration(cnf.Server.ReadTimeoutSeconds) * time.Second,
		WriteTimeout:          time.Duration(cnf.Server.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:           time.Duration(cnf.Server.IdleTimeoutSeconds) * time.Second,
		// The client address is only taken from X-Real-IP when the request comes
		// from a trusted proxy. Anyone else could forge it.
		EnableTrustedProxyCheck: true,
		TrustedProxies:          cnf.Server.TrustedProxies,
		ProxyHeader:             "X-Real-IP",
		EnableIPValidation:      true,
		ErrorHandler:            api.ErrorHandler,
	})
	fiberApp.Use(requestid.New())
	fiberApp.Use(logger.New(logger.Config{
		Format: `{"time":"${time}","level":"info","requestId":"${locals:requestid}","status":${status},"method":"${method}","path":"${path}","latency":"${latency}","ip":"${ip}","error":"${error}"}` + "\n",
	}))
	fiberApp.Use(recover.New())
	if cnf.Security.EnableSecurityHeaders {
		fiberApp.Use(helmet.New())
	}
	fiberApp.Use(cors.New(cors.Config{
		AllowOrigins:  cnf.CORS.AllowOrigins,
		AllowMethods:  cnf.CORS.AllowMethods,
		AllowHeaders:  cnf.CORS.AllowHeaders,
		ExposeHeaders: fiber.HeaderContentDisposition,
	}))

	registerRoutes(fiberApp, db, cnf, location)
	return fiberApp, nil
}

func registerRoutes(fiberApp *fiber.App, db *sql.DB, cnf config.Config, location *time.Location) {
	transactions := repository.NewTransactionManager(db)
	userRepository := repository.NewUser(db)
	supplierRepository := repository.NewSupplier(db)
	customerRepository := repository.NewCustomer(db)
	productRepository := repository.NewProduct(db)
	warehouseRepository := repository.NewWarehouse(db)
	inboundRepository := repository.NewInbound(db)
	outboundRepository := repository.NewOutbound(db)
	stockRepository := repository.NewStock(db)
	auditRepository := repository.NewAudit(db)
	stockAdjustmentRepository := repository.NewStockAdjustment(db)
	stockOpnameRepository := repository.NewStockOpname(db)
	dashboardRepository := repository.NewDashboard(db)

	auditService := service.NewAudit(auditRepository)
	authService := service.NewAuth(userRepository, cnf.JWT.Secret, time.Duration(cnf.JWT.ExpirationHours)*time.Hour)
	userService := service.NewUser(userRepository, transactions, auditService)

	// Public routes. Everything registered after Authenticate needs a token.
	api.NewHealth(fiberApp, db)
	api.NewDocs(fiberApp)
	api.NewLogin(fiberApp, authService)
	fiberApp.Use("/api", api.Authenticate(authService))

	api.NewAccount(fiberApp, authService, userService)
	api.NewUser(fiberApp, userService)
	api.NewAuditLog(fiberApp, service.NewAuditTrail(auditRepository))
	api.NewDashboard(fiberApp, service.NewDashboard(dashboardRepository, inboundRepository, outboundRepository))
	api.NewSupplier(fiberApp, service.NewSupplier(supplierRepository, transactions, auditService))
	api.NewCustomer(fiberApp, service.NewCustomer(customerRepository, transactions, auditService))
	api.NewProduct(fiberApp, service.NewProduct(productRepository, transactions, auditService))
	api.NewWarehouse(fiberApp, service.NewWarehouse(warehouseRepository, transactions, auditService))
	api.NewInbound(fiberApp, service.NewInboundService(
		inboundRepository,
		stockRepository,
		productRepository,
		warehouseRepository,
		supplierRepository,
		auditService,
	))
	api.NewOutbound(fiberApp, service.NewOutboundService(
		outboundRepository,
		stockRepository,
		productRepository,
		warehouseRepository,
		customerRepository,
		auditService,
	))
	api.NewStock(fiberApp, service.NewStockService(stockRepository))
	api.NewStockAdjustment(fiberApp, service.NewStockAdjustment(
		stockAdjustmentRepository,
		auditService,
		stockRepository,
		productRepository,
		warehouseRepository,
	))
	api.NewStockOpname(fiberApp, service.NewStockOpname(
		stockOpnameRepository,
		stockAdjustmentRepository,
		auditService,
		stockRepository,
		productRepository,
		warehouseRepository,
	))
	api.NewReport(fiberApp, service.NewReport(stockRepository, productRepository, warehouseRepository, location))
}

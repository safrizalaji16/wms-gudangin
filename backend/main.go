package main

import (
	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/connection"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load config
	cnf := config.Get()

	// Connect DB
	dbConnection := connection.GetDatabase(cnf.Database)

	// Fiber App
	app := fiber.New()

	// ================================
	// REPOSITORIES
	// ================================
	supplierRepository := repository.NewSupplier(dbConnection)
	customerRepository := repository.NewCustomer(dbConnection)
	productRepository := repository.NewProduct(dbConnection)
	warehouseRepository := repository.NewWarehouse(dbConnection)

	inboundRepository := repository.NewInbound(dbConnection)
	outboundRepository := repository.NewOutbound(dbConnection)
	stockRepository := repository.NewStock(dbConnection)

	// ================================
	// SERVICES
	// ================================
	supplierService := service.NewSupplier(supplierRepository)
	customerService := service.NewCustomer(customerRepository)
	productService := service.NewProduct(productRepository)
	warehouseService := service.NewWarehouse(warehouseRepository)

	inboundService := service.NewInboundService(inboundRepository)
	outboundService := service.NewOutboundService(outboundRepository)
	stockService := service.NewStockService(stockRepository)

	// ================================
	// API ROUTES
	// ================================
	api.NewSupplier(app, supplierService)
	api.NewCustomer(app, customerService)
	api.NewProduct(app, productService)
	api.NewWarehouse(app, warehouseService)

	api.NewInbound(app, inboundService)
	api.NewOutbound(app, outboundService)
	api.NewStock(app, stockService)

	// ================================
	// RUN SERVER
	// ================================
	_ = app.Listen(cnf.Server.Host + ":" + cnf.Server.Port)
}

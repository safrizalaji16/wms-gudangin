# wms-gudangin

wms-gudangin is a warehouse and inventory management system built using **Go (Fiber)** and **PostgreSQL**, designed to handle inbound/outbound goods transactions and real-time stock reporting across multiple warehouses.

---

## Features

- Manage **Suppliers, Customers, Products, and Warehouses**
- Record **Inbound (Goods Receipt)** and **Outbound (Goods Issue)** transactions
- Automatic stock calculation (Dus & Pcs)
- Stock reporting:
  - Global Stock
  - Stock by Warehouse
  - Stock by Product
  - Stock Mutation History
- UUID-based identifiers for all entities
- Clean modular backend architecture:
  - Domain
  - Repository
  - Service
  - API
- PostgreSQL with structured SQL migrations

---

## Tech Stack

### Backend
- Go (Golang)
- Fiber Web Framework
- Goqu Query Builder
- PostgreSQL
- UUID via pgcrypto extension

### Frontend (Planned)
- React

---

## Project Structure

```
backend/
├── domain/
├── dto/
├── internal/
│   ├── api/
│   ├── config/
│   ├── connection/
│   ├── repository/
│   └── service/
├── migrations/
├── go.mod
└── main.go
```

---

## API Summary

### Suppliers
```
GET /api/suppliers
POST /api/suppliers
PUT /api/suppliers/:id
DELETE /api/suppliers/:id
GET /api/suppliers/:id
```

### Customers
```
GET /api/customers
POST /api/customers
PUT /api/customers/:id
DELETE /api/customers/:id
GET /api/customers/:id
```

### Products
```
GET /api/products
POST /api/products
PUT /api/products/:id
DELETE /api/products/:id
GET /api/products/:id
```

### Warehouses
```
GET /api/warehouses
POST /api/warehouses
PUT /api/warehouses/:id
DELETE /api/warehouses/:id
GET /api/warehouses/:id
```

### Inbound
```
GET /api/inbound
POST /api/inbound
GET /api/inbound/:id
```

### Outbound
```
GET /api/outbound
POST /api/outbound
GET /api/outbound/:id
```

### Stock Reports
```
GET /api/stock # Global stock
GET /api/stock?warehouseId={id} # Stock by warehouse
GET /api/stock/product/{productId} # Stock by product
GET /api/stock/mutation # Mutation history
```

---

## Installation

### 1. Clone Repository
git clone https://github.com/safrizalaji16/wms-gudangin
cd wms/backend


### 2. Setup PostgreSQL
Enable UUID generator:

CREATE EXTENSION IF NOT EXISTS "pgcrypto";


### 3. Run Migrations
make migrateup


### 4. Start Server
go run main.go


---

## Future Plans

- React frontend dashboard
- Role-based authentication
- Printable PDF reports
- Stock trend analytics

---

## License

This project is developed for testing and demonstration purposes.

OWNER
Email: owner@gudangin.com
Password: admin123

ADMIN
Email: admin@gudangin.com
Password: admin123

WAREHOUSE_STAFF
Email: staff@gudangin.com
Password: admin123
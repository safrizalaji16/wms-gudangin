# DESIGN.md

# Gudangin WMS System Design

## 1. Overview

Gudangin WMS is a warehouse and inventory management system for SMEs. The system manages master data, inbound transactions, outbound transactions, stock calculation, and stock reporting across multiple warehouses.

The backend is built with:

* Go
* Fiber
* PostgreSQL
* Goqu
* SQL migrations
* UUID identifiers

---

## 2. Design Goals

The system is designed to be:

* Simple to develop and maintain
* Modular and easy to extend
* Reliable for stock movement tracking
* Suitable for multi-warehouse inventory
* Ready for future frontend, authentication, and reporting features

---

## 3. High-Level Architecture

```text
Client / Frontend
      |
      v
Fiber API Layer
      |
      v
Service Layer
      |
      v
Repository Layer
      |
      v
PostgreSQL Database
```

---

## 4. Backend Layer Responsibilities

### API Layer

Responsible for:

* Defining HTTP routes
* Validating request payloads
* Parsing path/query parameters
* Returning HTTP responses
* Mapping errors into proper status codes

Example:

```text
POST /api/inbound
GET /api/stock
GET /api/stock?warehouseId={id}
```

---

### Service Layer

Responsible for:

* Business logic
* Stock calculation
* Transaction validation
* Coordinating multiple repositories
* Preventing invalid inventory operations

Example responsibilities:

* Validate product exists before inbound
* Validate warehouse exists before transaction
* Prevent outbound quantity from exceeding available stock
* Calculate stock mutation after inbound/outbound

---

### Repository Layer

Responsible for:

* Database queries
* Insert/update/delete operations
* Mapping database rows into domain objects
* Using Goqu for SQL building

Repositories should not contain business logic.

---

### Domain Layer

Responsible for:

* Core business entities
* Entity definitions
* Shared business models

Main domain entities:

* Supplier
* Customer
* Product
* Warehouse
* Inbound
* InboundItem
* Outbound
* OutboundItem
* Stock
* StockMutation

---

## 5. Proposed Project Structure

```text
backend/
├── domain/
│   ├── supplier.go
│   ├── customer.go
│   ├── product.go
│   ├── warehouse.go
│   ├── inbound.go
│   ├── outbound.go
│   └── stock.go
├── dto/
│   ├── request/
│   └── response/
├── internal/
│   ├── api/
│   ├── config/
│   ├── connection/
│   ├── repository/
│   └── service/
├── migrations/
├── main.go
└── go.mod
```

---

## 6. Database Design

### suppliers

Stores supplier master data.

```text
id UUID PK
name VARCHAR
phone VARCHAR
address TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

### customers

Stores customer master data.

```text
id UUID PK
name VARCHAR
phone VARCHAR
address TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

### products

Stores product master data.

```text
id UUID PK
sku VARCHAR UNIQUE
name VARCHAR
description TEXT
pcs_per_dus INT
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

### warehouses

Stores warehouse master data.

```text
id UUID PK
name VARCHAR
location TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

### inbound_transactions

Stores inbound transaction headers.

```text
id UUID PK
transaction_number VARCHAR UNIQUE
supplier_id UUID FK
warehouse_id UUID FK
transaction_date TIMESTAMP
note TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

### inbound_transaction_items

Stores inbound transaction details.

```text
id UUID PK
inbound_transaction_id UUID FK
product_id UUID FK
qty_dus INT
qty_pcs INT
total_pcs INT
created_at TIMESTAMP
```

---

### outbound_transactions

Stores outbound transaction headers.

```text
id UUID PK
transaction_number VARCHAR UNIQUE
customer_id UUID FK
warehouse_id UUID FK
transaction_date TIMESTAMP
note TEXT
created_at TIMESTAMP
updated_at TIMESTAMP
```

---

### outbound_transaction_items

Stores outbound transaction details.

```text
id UUID PK
outbound_transaction_id UUID FK
product_id UUID FK
qty_dus INT
qty_pcs INT
total_pcs INT
created_at TIMESTAMP
```

---

### stocks

Stores current stock balance per product per warehouse.

```text
id UUID PK
warehouse_id UUID FK
product_id UUID FK
qty_pcs INT
created_at TIMESTAMP
updated_at TIMESTAMP
UNIQUE (warehouse_id, product_id)
```

---

### stock_mutations

Stores stock movement history.

```text
id UUID PK
warehouse_id UUID FK
product_id UUID FK
reference_id UUID
reference_type VARCHAR
mutation_type VARCHAR
qty_in INT
qty_out INT
balance_after INT
created_at TIMESTAMP
```

Reference types:

```text
INBOUND
OUTBOUND
ADJUSTMENT
STOCK_OPNAME
```

Mutation types:

```text
IN
OUT
ADJUSTMENT
```

---

## 7. Stock Calculation Design

The system stores stock internally in `pcs`.

Example:

```text
1 dus = 12 pcs
2 dus + 5 pcs = 29 pcs
```

Formula:

```text
total_pcs = (qty_dus * product.pcs_per_dus) + qty_pcs
```

The API may receive quantity in `dus` and `pcs`, but database calculation should use `total_pcs`.

---

## 8. Inbound Flow

```text
Client sends inbound request
      |
      v
API validates request body
      |
      v
Service validates supplier, warehouse, and products
      |
      v
Database transaction starts
      |
      v
Create inbound header
      |
      v
Create inbound items
      |
      v
Increase stock
      |
      v
Create stock mutation records
      |
      v
Commit transaction
```

Rules:

* Product must exist.
* Supplier must exist.
* Warehouse must exist.
* Quantity must be greater than zero.
* Stock is increased after inbound is created.

---

## 9. Outbound Flow

```text
Client sends outbound request
      |
      v
API validates request body
      |
      v
Service validates customer, warehouse, and products
      |
      v
Service checks available stock
      |
      v
Database transaction starts
      |
      v
Create outbound header
      |
      v
Create outbound items
      |
      v
Decrease stock
      |
      v
Create stock mutation records
      |
      v
Commit transaction
```

Rules:

* Product must exist.
* Customer must exist.
* Warehouse must exist.
* Quantity must be greater than zero.
* Available stock must be enough.
* Stock cannot go below zero.

---

## 10. API Response Format

Recommended success response:

```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": {}
}
```

Recommended error response:

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": []
}
```

---

## 11. Error Handling Design

Recommended HTTP status usage:

```text
200 OK                  Success
201 Created             Resource created
400 Bad Request          Invalid request payload
401 Unauthorized         Authentication required
403 Forbidden            Access denied
404 Not Found            Resource not found
409 Conflict             Duplicate or invalid state
500 Internal Server Error Unexpected server error
```

---

## 12. Transaction Safety

Stock-changing operations must use database transactions.

Required transactional operations:

* Create inbound
* Create outbound
* Stock adjustment
* Stock opname
* Cancel transaction

If one step fails, all database changes must be rolled back.

---

## 13. Authentication Design

Planned authentication method:

```text
JWT Authentication
```

User roles:

```text
OWNER
ADMIN
WAREHOUSE_STAFF
```

Role permissions:

| Feature          | Owner | Admin | Warehouse Staff |
| ---------------- | ----: | ----: | --------------: |
| View Dashboard   |   Yes |   Yes |         Limited |
| Manage Products  |   Yes |   Yes |              No |
| Manage Suppliers |   Yes |   Yes |              No |
| Manage Customers |   Yes |   Yes |              No |
| Create Inbound   |   Yes |   Yes |             Yes |
| Create Outbound  |   Yes |   Yes |             Yes |
| View Reports     |   Yes |   Yes |         Limited |
| Manage Users     |   Yes |    No |              No |

---

## 14. Audit Log Design

Audit logs should track important changes.

Recommended table:

```text
audit_logs
```

Fields:

```text
id UUID PK
user_id UUID
action VARCHAR
entity_type VARCHAR
entity_id UUID
old_value JSONB
new_value JSONB
created_at TIMESTAMP
```

Tracked actions:

* Create product
* Update product
* Delete product
* Create inbound
* Create outbound
* Stock adjustment
* Cancel transaction

---

## 15. Reporting Design

Reports should be generated from stock and stock mutation data.

Required reports:

* Global stock
* Stock by warehouse
* Stock by product
* Stock mutation history

Future reports:

* Low stock report
* Fast moving products
* Slow moving products
* Stock trend analytics
* PDF export
* Excel export

---

## 16. Frontend Design Plan

Planned frontend stack:

* React
* Tailwind CSS
* Axios / TanStack Query
* React Router

Main pages:

```text
/login
/dashboard
/products
/suppliers
/customers
/warehouses
/inbound
/outbound
/stock
/reports
/users
/settings
```

---

## 17. Dashboard Design

Dashboard should show:

* Total products
* Total warehouses
* Total suppliers
* Total customers
* Current stock summary
* Low stock products
* Recent inbound transactions
* Recent outbound transactions
* Stock movement chart

---

## 18. Security Considerations

Minimum security requirements:

* Password hashing
* JWT expiration
* Input validation
* SQL injection prevention
* Role-based access control
* CORS configuration
* Environment-based configuration
* No hardcoded credentials

---

## 19. Performance Considerations

Important database indexes:

```text
products.sku
stocks.warehouse_id
stocks.product_id
stock_mutations.product_id
stock_mutations.warehouse_id
stock_mutations.created_at
inbound_transactions.transaction_date
outbound_transactions.transaction_date
```

Recommended API improvements:

* Pagination
* Search
* Filtering
* Sorting
* Response caching for reports if needed

---

## 20. Future Improvements

### Phase 1

* Authentication
* Role-based access control
* Pagination
* Filtering
* Search
* Audit log

### Phase 2

* Stock adjustment
* Stock opname
* Transaction cancelation
* PDF report
* Excel export

### Phase 3

* React dashboard
* Low stock alerts
* Barcode support
* Analytics

### Phase 4

* Multi-company support
* Mobile app
* Accounting integration
* Purchase order
* Sales order

---

## 21. Key Design Risks

### Stock inconsistency

Risk:

```text
Stock data can become inaccurate if inbound/outbound operations are not transactional.
```

Mitigation:

```text
Use database transactions for all stock-changing operations.
```

---

### Negative stock

Risk:

```text
Outbound transaction may reduce stock below zero.
```

Mitigation:

```text
Validate available stock before creating outbound transaction.
```

---

### Poor report performance

Risk:

```text
Stock mutation history may become slow as data grows.
```

Mitigation:

```text
Add proper indexes and use pagination.
```

---

### Weak access control

Risk:

```text
Warehouse staff may access sensitive business reports.
```

Mitigation:

```text
Use role-based permissions.
```

---

## 22. Design Decision Summary

| Decision                 | Reason                                                  |
| ------------------------ | ------------------------------------------------------- |
| Use Go Fiber             | Lightweight and fast REST API development               |
| Use PostgreSQL           | Reliable relational database for inventory transactions |
| Store stock in pcs       | Simplifies calculation and prevents unit mismatch       |
| Use UUID                 | Safer public identifiers                                |
| Use layered architecture | Easier maintenance and testing                          |
| Use stock mutation table | Enables accurate stock history reporting                |
| Use DB transactions      | Prevents partial stock updates                          |

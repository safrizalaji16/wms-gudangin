# AGENTS.md

# Gudangin WMS Development Rules

This file defines the rules, architecture constraints, and development guidelines for AI agents and contributors working on Gudangin WMS.

---

# Project Overview

Gudangin WMS is a warehouse management system for SMEs.

Primary goals:

* Accurate stock management
* Multi-warehouse support
* Reliable inventory transactions
* Scalable architecture
* Maintainable codebase

Refer to:

* README.md
* PRD.md
* DESIGN.md

before implementing features.

---

# Development Priorities

Always prioritize:

1. Stock consistency
2. Transaction safety
3. Data integrity
4. Maintainability
5. Performance

Never sacrifice inventory accuracy for convenience.

---

# Architecture Rules

The application follows a layered architecture.

```text
API
 ↓
Service
 ↓
Repository
 ↓
Database
```

Rules:

* API layer handles HTTP only.
* Service layer contains business logic.
* Repository layer contains database logic.
* Domain layer contains entities.

Business logic MUST NOT exist inside repositories.

SQL queries MUST NOT exist inside services.

---

# Folder Responsibilities

## domain/

Contains entities.

Do not place:

* SQL queries
* HTTP handlers
* Business logic

---

## internal/api/

Responsible for:

* Routes
* Controllers
* Request validation
* Response formatting

---

## internal/service/

Responsible for:

* Business rules
* Validation
* Stock calculation
* Transactions

---

## internal/repository/

Responsible for:

* Database operations
* SQL generation
* Data persistence

---

# Stock Rules

Stock is stored internally in pcs.

Example:

```text
1 dus = 12 pcs

2 dus + 5 pcs

total_pcs = 29
```

Never store mixed units.

Stock calculations must always use total_pcs.

---

# Stock Mutation Rules

Every stock-changing operation MUST create stock mutations.

Required mutation sources:

* Inbound
* Outbound
* Stock Adjustment
* Stock Opname

Stock history must always be traceable.

---

# Database Transaction Rules

The following operations MUST use database transactions:

* Create inbound
* Create outbound
* Stock adjustment
* Stock opname
* Transaction cancellation

If one operation fails:

```text
ROLLBACK
```

must occur.

Never allow partial stock updates.

---

# Validation Rules

Always validate:

* Product existence
* Warehouse existence
* Supplier existence
* Customer existence
* Quantity > 0

Outbound transactions must validate available stock.

Stock cannot become negative.

---

# API Rules

REST conventions:

```text
GET
POST
PUT
DELETE
```

Response format:

```json
{
  "success": true,
  "message": "",
  "data": {}
}
```

Error format:

```json
{
  "success": false,
  "message": "",
  "errors": []
}
```

---

# Error Handling

Use proper HTTP status codes.

```text
200 OK
201 Created
400 Bad Request
401 Unauthorized
403 Forbidden
404 Not Found
409 Conflict
500 Internal Server Error
```

Do not return generic 500 errors for validation issues.

---

# UUID Rules

All entities use UUID.

Never expose internal numeric identifiers.

Use PostgreSQL pgcrypto.

---

# Repository Rules

Repositories:

* Perform queries.
* Return domain objects.
* Do not validate business rules.
* Do not call other repositories.

---

# Service Rules

Services:

* Validate business rules.
* Coordinate repositories.
* Execute transactions.
* Update stock.
* Create stock mutations.

Services must remain small and focused.

---

# API Handler Rules

Handlers should:

* Parse requests.
* Validate DTOs.
* Call services.
* Return responses.

Handlers must not:

* Query databases directly.
* Calculate stock.
* Execute business logic.

---

# Logging Rules

Log:

* Application errors
* Database errors
* Transaction failures

Do not log:

* Passwords
* Tokens
* Sensitive credentials

---

# Security Rules

Required:

* JWT authentication
* Password hashing
* Role-based authorization
* Input validation
* Environment variables

Forbidden:

* Hardcoded secrets
* Plain-text passwords
* Exposed database credentials

---

# Role Definitions

OWNER

* Full access

ADMIN

* Operational management

WAREHOUSE_STAFF

* Inventory operations only

Future features must respect role permissions.

---

# Migration Rules

Schema changes require migrations.

Never modify production tables manually.

Rules:

* One migration per change.
* Migrations must be reversible.
* Test migrations locally.

---

# Testing Rules

Every service should have tests.

Prioritize tests for:

* Stock calculation
* Inbound transactions
* Outbound transactions
* Mutation creation
* Validation rules

Critical stock logic should never be released without tests.

---

# Performance Rules

Required:

* Pagination
* Filtering
* Search

Add indexes for:

* product_id
* warehouse_id
* transaction_date

Avoid N+1 queries.

---

# Future Modules

Planned:

* Authentication
* Audit log
* Stock adjustment
* Stock opname
* Dashboard
* Barcode
* PDF reports
* Purchase order
* Sales order

New modules must follow existing architecture.

---

# Code Style

* Small functions.
* Small services.
* Explicit naming.
* Clear errors.
* No unnecessary abstractions.

Prefer:

```go
CreateInboundService()
```

Avoid:

```go
Process()
Handle()
ExecuteEverything()
```

---

# Naming Conventions

Files:

```text
product_repository.go
product_service.go
product_handler.go
```

Variables:

```go
productID
warehouseID
totalPCS
```

Constants:

```go
RoleAdmin
MutationInbound
```

---

# AI Agent Instructions

Before implementing any feature:

1. Read PRD.md.
2. Read DESIGN.md.
3. Check existing architecture.
4. Follow service → repository flow.
5. Preserve stock consistency.

Never:

* Bypass services.
* Modify stock directly.
* Add business logic to repositories.
* Introduce breaking schema changes without migrations.

When uncertain:

* Prefer correctness over speed.
* Prefer explicit code over magic abstractions.
* Preserve data integrity above all else.

---

# Primary Principle

```text
Inventory accuracy is more important than feature speed.
```

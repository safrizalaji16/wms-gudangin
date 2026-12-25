# TASKS.md

# Gudangin WMS Revamp Tasks

This document tracks the migration and improvement process for the existing Gudangin WMS codebase.

---

# Phase 0 — Project Assessment

## Existing Code Audit

* [x] Review existing folder structure
* [x] Identify duplicated logic
* [x] Identify unused code
* [x] Identify dead endpoints
* [x] Review database schema
* [x] Review migration files
* [x] Review stock calculation logic
* [x] Review transaction safety
* [x] Review API consistency

---

# Phase 1 — Architecture Refactor

## Project Structure

* [x] Reorganize folders according to DESIGN.md
* [x] Separate API layer
* [x] Separate Service layer
* [x] Separate Repository layer
* [x] Move entities into domain package
* [x] Create DTO request objects
* [x] Create DTO response objects

---

## Dependency Management

* [x] Centralize configuration loading
* [x] Create application bootstrap
* [x] Refactor dependency injection
* [x] Remove circular dependencies

---

# Phase 2 — Database Improvements

## Schema Review

* [x] Review all tables
* [x] Review foreign keys
* [x] Review indexes
* [x] Review constraints

---

## Migrations

* [x] Standardize migration naming
* [x] Create missing product SKU migration
* [x] Add rollback support

---

## Performance

* [x] Add product indexes
* [x] Add warehouse indexes
* [x] Add mutation indexes
* [x] Add transaction indexes

---

# Phase 3 — Master Data Refactor

## Supplier Module

* [x] Refactor supplier repository
* [x] Refactor supplier service
* [x] Refactor supplier handler
* [x] Add validation

---

## Customer Module

* [x] Refactor customer repository
* [x] Refactor customer service
* [x] Refactor customer handler
* [x] Add validation

---

## Product Module

* [x] Refactor product repository
* [x] Refactor product service
* [x] Refactor product handler
* [x] Add SKU validation
* [x] Add SKU uniqueness support

---

## Warehouse Module

* [x] Refactor warehouse repository
* [x] Refactor warehouse service
* [x] Refactor warehouse handler
* [x] Add validation

---

# Phase 4 — Inventory Refactor

## Inbound Transaction

* [x] Refactor inbound service
* [x] Add transaction handling
* [x] Add validation rules
* [x] Create stock mutation records
* [x] Add unit conversion

---

## Outbound Transaction

* [x] Refactor outbound service
* [x] Add stock validation
* [x] Prevent negative stock
* [x] Create stock mutation records
* [x] Add transaction handling

---

## Stock Service

* [x] Centralize stock calculation
* [x] Centralize stock updates
* [x] Add stock balance checks

---

# Phase 5 — Reporting Improvements

## Stock Reports

* [x] Global stock endpoint
* [x] Stock by warehouse
* [x] Stock by product
* [x] Mutation history

---

## Query Features

* [x] Pagination
* [x] Search
* [x] Filtering
* [x] Sorting

---

# Phase 6 — Authentication

## User Module

* [x] Create users table
* [x] Create roles table
* Not needed: permissions table (the three roles are fixed, see DESIGN.md section 13)

---

## Authentication

* [x] Login endpoint
* [x] JWT authentication
* [x] Password hashing
* [x] Token middleware

---

## Authorization

* [x] Role middleware
* [x] Permission checks
* [x] Protect master data write endpoints (supplier, customer, product, warehouse — OWNER/ADMIN)
* [x] Protect inbound/outbound create (OWNER/ADMIN/WAREHOUSE_STAFF)
* [x] Remove inbound/outbound delete: it left stock and history behind. Cancellation replaces it
* [x] Require a token on every API route except login and documentation
* [x] User management and audit log for OWNER only
* [x] End sessions after a password change; apply a new role or status immediately
* [x] Limit failed logins
* [x] Auth context passed to inbound/outbound Create audit log

---

# Phase 7 — Audit & Security

## Audit Logs

* [x] Create audit_logs table
* [x] Log create operations (inbound, outbound)
* [x] Log update operations
* [x] Log delete operations
* [x] Log stock operations (adjustment + opname via AuditService)
* [x] Log cancellation operations
* [x] Log master data operations (supplier, customer, product, warehouse)
* [x] Log user creation

---

## Security

* [x] Environment variables
* [x] Input validation
* [x] Error sanitization
* [x] CORS configuration
* [x] Security headers
* [x] Panic recovery middleware
* [x] Request size limit

---

# Phase 8 — Stock Features

## Stock Adjustment

* [x] Adjustment table
* [x] Adjustment service
* [x] Adjustment API
* [x] Adjustment history API
* [x] Adjustment detail API

---

## Stock Opname

* [x] Stock opname table
* [x] Stock opname service
* [x] Stock opname API
* [x] Stock opname history API
* [x] Stock opname detail API

---

## Transaction Cancellation

* [x] Cancel inbound
* [x] Cancel outbound
* [x] Reverse stock mutation

---

# Phase 9 — Testing

## Unit Tests

* [x] Product service tests
* [x] Supplier service tests
* [x] Customer service tests
* [x] Warehouse service tests
* [x] Stock mutation pagination service tests

---

## Inventory Tests

* [x] Inbound create — stock + mutation created
* [x] Inbound create — rollback on mutation failure
* [x] Inbound list pagination
* [x] Outbound create — stock decreased + mutation created
* [x] Outbound create — reject insufficient stock + rollback
* [x] Outbound list pagination
* [x] Stock calculation (dus × pcs conversion)
* [x] Inbound cancel — reverse stock + mutation created
* [x] Outbound cancel — restore stock + mutation created
* [x] Cancel transaction — reject double cancellation
* [x] Cancel inbound — reject if stock would go negative
* [x] Cancel transaction — audit log created
* [x] Cancel transaction — rollback when audit fails

---

## Operational Safety Tests

* [x] Login success + JWT validation
* [x] Login failure (wrong password)
* [x] RBAC permission checks (CanAccess)
* [x] Stock adjustment — mutation + audit created + committed
* [x] Stock adjustment — rollback when audit fails
* [x] Stock adjustment history
* [x] Stock opname history
* [x] Stock mutation pagination and filter tests
* [x] Master data audit logging
* [x] User creation audit logging
* [x] Integration tests of the whole API on a real PostgreSQL database
* [x] Concurrent stock changes on a real PostgreSQL database

---

# Phase 10 — Frontend Preparation

* [x] API documentation
* [x] Swagger/OpenAPI
* [x] Consistent frontend API client paths
* [x] Consistent response format
* [x] Error standardization

---

# Phase 11 — React Dashboard

* [x] Authentication pages
* [x] Dashboard page
* [x] Product pages
* [x] Supplier pages
* [x] Customer pages
* [x] Warehouse pages
* [x] Inbound pages
* [x] Outbound pages
* [x] Stock pages
* [x] Report pages

---

# Phase 12 — DevOps

* [x] Dockerfile
* [x] docker-compose
* [x] Makefile improvements
* [x] CI pipeline
* [x] Linter
* [x] Formatter

---

# Phase 13 — Documentation

* [x] Update README.md
* [x] Review PRD.md (requirements unchanged)
* [x] Update DESIGN.md
* [x] Update AGENTS.md
* [x] API documentation

---

# Success Criteria

The revamp is complete when:

* All business logic lives in services.
* Repositories contain only database operations.
* Stock never becomes inconsistent.
* Transactions are atomic.
* Authentication works.
* APIs are standardized.
* Tests pass.
* Documentation is complete.

---

# Priority Order

P0 (Critical)

* Stock consistency
* Transactions
* Validation
* Architecture

P1 (High)

* Authentication
* Audit logs
* Pagination
* Search

P2 (Medium)

* Dashboard
* Reports
* Export

P3 (Future)

* Barcode
* Mobile app
* Purchase order
* Sales order

# Phase 14 — Frontend Revamp

## Frontend Foundation

- [x] Inspect existing frontend
- [x] Create React/Vite structure if missing
- Not planned: TypeScript (the frontend stays in plain JavaScript)
- [x] Add routing
- [x] Add API client
- [x] Add environment config
- [x] Add authentication state
- [x] Add protected routes
- [x] Add dashboard layout
- [x] Add sidebar navigation

## Authentication Pages

- [x] Login page (`Login.jsx`)
- [x] Auth utilities (`auth.js` — token storage, getUser, clearAuth)
- [x] Authenticated API client (`libs/api.js` — Bearer header, 401 returns to login)
- [x] Protected route component (`ProtectedRoute.jsx`)
- [x] Logout button in sidebar with user identity and role display

## Master Data Pages

- [x] Products page
- [x] Suppliers page
- [x] Customers page
- [x] Warehouses page
- [x] Create/edit forms
- [x] Delete confirmation
- [x] Search
- [x] Pagination

## Inventory Pages

- [x] Inbound list page
- [x] Inbound create form
- [x] Inbound multi-item create form
- [x] Inbound detail page
- [x] Outbound list page
- [x] Outbound create form
- [x] Outbound multi-item create form
- [x] Outbound detail page
- [x] Product selector
- [x] Warehouse selector
- [x] Supplier selector
- [x] Customer selector
- [x] Dus/pcs quantity input
- [x] Stock validation display
- [x] Cancellation actions

## Stock Report Pages

- [x] Global stock
- [x] Stock by warehouse
- [x] Stock by product
- [x] Stock mutation history
- [x] Stock mutation pagination
- [x] Filters
- [x] Export to Excel and PDF
- [x] Stock report page with status, search and sorting

## Operational History Pages

- [x] Stock adjustment history list
- [x] Stock adjustment detail modal
- [x] Stock adjustment display fields
- [x] Stock adjustment warehouse/date filters
- [x] Stock opname history list
- [x] Stock opname detail modal
- [x] Stock opname display fields
- [x] Stock opname warehouse/date filters
- [x] Stock adjustment create form
- [x] Stock opname create form, filled from the current stock
- [x] Own detail page instead of a modal

## Frontend Tests

- [x] Add Vitest, React Testing Library, and jsdom setup
- [x] Authentication protected route tests
- [x] Multi-item inbound validation tests
- [x] Multi-item outbound stock validation tests
- [x] Role-based cancellation action tests
- [x] Cancellation reason validation test
- [x] Browser smoke test on desktop and phone (`scripts/browser-smoke.mjs`)

## System Pages

- [x] Users page
- [x] Audit log page
- [x] Account page with password change

## UI Components

- [x] DataTable
- [x] FormInput
- [x] SelectInput
- [x] Button
- [x] Badge
- [x] Card
- [x] PageHeader
- [x] StatCard
- [x] FilterBar
- [x] LoadingSkeleton
- [x] Reference copy/truncation display
- [x] Modal
- [x] ConfirmDialog
- [x] Toast
- [x] LoadingState
- [x] EmptyState
- [x] ErrorState

# Phase 15 — Production Readiness

## Docker

- [x] Backend multi-stage Dockerfile
- [x] Backend minimal non-root runtime image
- [x] Backend container healthcheck
- [x] Frontend build-stage Dockerfile
- [x] Frontend nginx runtime
- [x] Frontend SPA routing support
- [x] docker-compose with Postgres, backend, frontend
- [x] Named Postgres volume

## Configuration

- [x] Root environment examples
- [x] Development environment example
- [x] Testing environment example
- [x] Production environment example
- [x] Backend timeout, CORS, body limit, JWT expiry, DB pool config
- [x] Frontend API URL config

## Observability

- [x] Request ID middleware
- [x] Structured request logging
- [x] Startup configuration logging without secrets
- [x] `/health` liveness endpoint
- [x] `/ready` readiness endpoint

## Security Hardening

- [x] Restrict CORS through environment
- [x] Security headers middleware
- [x] Panic recovery middleware
- [x] Request body limit

## CI/CD

- [x] GitHub Actions backend fmt, vet, test, build
- [x] GitHub Actions frontend install, lint, test, build
- [x] GitHub Actions integration tests on PostgreSQL, race detector, staticcheck
- [x] End-to-end test of the Docker stack (`scripts/compose_smoke.py`)

## Backup

- [x] Backup and restore scripts with a restore drill (docs/BACKUP.md)
- [ ] Schedule the daily backup on the production host

## Swagger/OpenAPI

- [x] Serve Swagger UI
- [x] Serve OpenAPI JSON spec
- [x] Build the request and response schemas from the DTOs

# PROJECT_STATUS.md

> Generated from source inspection and validation commands.
> Current focus: frontend production UI polish and operational reliability.

---

## Build Status

| Check | Result |
|-------|--------|
| `npm run build` | PASS |
| `npm run test:run` | PASS |
| `gofmt -w` on changed Go files | PASS |
| `go vet ./...` | PASS |
| `go build ./...` from `backend/` | PASS |
| `go test ./...` from `backend/` | PASS |
| `docker compose config` with dummy local `JWT_SECRET` | PASS |

Backend tests:

- `backend/internal/service` passes with 29 service tests.
- Other backend packages currently have no test files.

Frontend tests:

- Vitest/React Testing Library passes with 10 tests.

---

## Latest Backend Endpoints

### Auth

```text
POST /api/auth/login
POST /api/users                         OWNER, ADMIN
```

### Master Data

```text
GET    /api/products?page=&limit=&search=
GET    /api/products/:id
POST   /api/products                    OWNER, ADMIN
PUT    /api/products/:id                OWNER, ADMIN
DELETE /api/products/:id                OWNER, ADMIN

GET    /api/suppliers?page=&limit=&search=
GET    /api/suppliers/:id
POST   /api/suppliers                   OWNER, ADMIN
PUT    /api/suppliers/:id               OWNER, ADMIN
DELETE /api/suppliers/:id               OWNER, ADMIN

GET    /api/customers?page=&limit=&search=
GET    /api/customers/:id
POST   /api/customers                   OWNER, ADMIN
PUT    /api/customers/:id               OWNER, ADMIN
DELETE /api/customers/:id               OWNER, ADMIN

GET    /api/warehouses?page=&limit=&search=
GET    /api/warehouses/:id
POST   /api/warehouses                  OWNER, ADMIN
PUT    /api/warehouses/:id              OWNER, ADMIN
DELETE /api/warehouses/:id              OWNER, ADMIN
```

Product DTO now includes:

- `productPK`
- `sku`
- `productName`
- `pcsPerDus`
- timestamps

Product SKU behavior:

- SKU is required.
- SKU is trimmed before persistence.
- SKU is unique through migration `000013_product_sku`.
- Duplicate SKU returns conflict from the service layer.
- Product search includes product name and SKU.

### Inventory

```text
GET    /api/inbound
GET    /api/inbound?page=&limit=
GET    /api/inbound/:id
POST   /api/inbound                     OWNER, ADMIN, WAREHOUSE_STAFF
DELETE /api/inbound/:id                 OWNER, ADMIN
POST   /api/inbound/:id/cancel          OWNER, ADMIN

GET    /api/outbound
GET    /api/outbound?page=&limit=
GET    /api/outbound/:id
POST   /api/outbound                    OWNER, ADMIN, WAREHOUSE_STAFF
DELETE /api/outbound/:id                OWNER, ADMIN
POST   /api/outbound/:id/cancel         OWNER, ADMIN
```

Paginated inbound/outbound responses use:

```json
{
  "total": 0,
  "page": 1,
  "limit": 10,
  "totalPages": 0,
  "items": []
}
```

### Stock Reports

```text
GET /api/stock
GET /api/stock?warehouseId=
GET /api/stock/product/:productId
GET /api/stock/mutations?page=&limit=&productId=&warehouseId=&startDate=&endDate=
```

Stock mutation responses now use the standard paginated shape:

```json
{
  "total": 0,
  "page": 1,
  "limit": 10,
  "totalPages": 0,
  "items": []
}
```

Stock mutation items include IDs plus display fields:

- `referenceId`
- `trxType`
- `trxNo`
- `productId`
- `productSku`
- `productName`
- `warehouseId`
- `warehouseName`
- `totalPcs`
- `balanceAfterPcs`
- `createdAt`

### Operational History

```text
POST /api/stock-adjustments             ADMIN, WAREHOUSE_STAFF
GET  /api/stock-adjustments?page=&limit=&warehouseId=&startDate=&endDate=
GET  /api/stock-adjustments/:id

POST /api/stock-opnames                 ADMIN, WAREHOUSE_STAFF
GET  /api/stock-opnames?page=&limit=&warehouseId=&startDate=&endDate=
GET  /api/stock-opnames/:id
```

### API Documentation

```text
GET /api/docs                  Swagger UI
GET /api/docs/openapi.json     OpenAPI 3.0 JSON
GET /health                    liveness
GET /ready                     readiness with database ping
```

Swagger/OpenAPI includes Bearer authentication, route summaries, query parameters, common response/error status coverage, pagination schema, selected request DTOs, and role notes in endpoint descriptions.

---

## Database Migrations

Latest migration:

- `000014_operational_indexes.up.sql`
- `000014_operational_indexes.down.sql`
- `000013_product_sku.up.sql`
- `000013_product_sku.down.sql`

`000014_operational_indexes` adds reversible indexes for:

- stock mutation filter/order patterns
- audit log timestamp/user lookups
- stock adjustment/opname warehouse/date filters
- inbound/outbound created/status ordering
- inbound/outbound detail header lookups

Migration behavior:

- Adds `products.sku`.
- Backfills existing products with `SKU-<product_uuid>`.
- Enforces `NOT NULL`.
- Adds non-empty check constraint.
- Adds unique index `idx_products_sku`.
- Down migration drops the index, constraint, and column.

---

## Current Frontend Pages

### Application Layout

- Desktop layout now uses a left sidebar and compact top header instead of the old horizontal navbar.
- Mobile layout supports a drawer-style sidebar with backdrop and close control.
- Sidebar navigation is grouped into Overview, Inventory, Master Data, and System sections.
- Active route highlighting is available through `NavLink`.
- User identity, email, and role badge are shown in the shell.
- Swagger/API documentation is linked from the System section where the backend route is available.

### Authentication

- `/login` login page.
- Protected route wrapper for application pages.
- Logout available from sidebar.
- Centralized authenticated Axios client in `frontend/src/libs/api.js`.
- Frontend runtime/build API URL is configurable with `VITE_API_URL`.

### Dashboard and Inventory

- `/` redesigned dashboard with page header, warehouse filter, stat cards, and stock overview table.
- `/inbound` paginated inbound list with status and OWNER/ADMIN cancellation action.
- `/inbound/create` multi-item inbound create form.
- `/inbound/:id` protected inbound detail page.
- `/outbound` paginated outbound list with status and OWNER/ADMIN cancellation action.
- `/outbound/create` multi-item outbound create form.
- `/outbound/:id` protected outbound detail page.

Inbound and outbound list/detail views now display joined supplier/customer, warehouse, product SKU, and product name fields when returned by the API, while preserving raw IDs in the response.

Multi-item inbound behavior:

- Select supplier and warehouse once per transaction.
- Add/remove multiple product rows.
- Each row sends actual DTO fields: `trxInDProductId`, `trxInDQtyDus`, `trxInDQtyPcs`.
- Displays selected product `pcsPerDus`.
- Calculates total PCS per row.
- Prevents duplicate products.
- Requires at least one valid row and positive quantity.
- Preserves entered values on validation/API failure.
- Form UI groups transaction fields and line items into cards.
- Submit/cancel actions remain visible at the bottom with transaction total summary.

Multi-item outbound behavior:

- Select customer and warehouse once per transaction.
- Add/remove multiple product rows.
- Each row sends actual DTO fields: `trxOutDProductId`, `trxOutDQtyDus`, `trxOutDQtyPcs`.
- Displays total PCS per row.
- Displays available stock from `GET /api/stock?warehouseId=`.
- Prevents duplicate products.
- Blocks submission when requested quantity exceeds displayed stock.
- Backend validation remains authoritative and errors are displayed clearly.
- Form UI highlights insufficient stock while keeping backend validation authoritative.
- Submit/cancel actions remain visible at the bottom with transaction total summary.

Cancellation UI:

- OWNER and ADMIN see cancel actions for active inbound/outbound rows.
- OWNER and ADMIN can cancel active inbound/outbound transactions from detail pages.
- WAREHOUSE_STAFF gets read-only inbound/outbound detail behavior in the frontend.
- Cancel action is hidden for `CANCELLED` transactions.
- Cancellation reason is required.
- Backend conflict errors are surfaced through notifications.
- Physical delete is not exposed in normal list UI.

### Master Data

- `/products` product list/create/edit/delete with SKU.
- `/suppliers` supplier list/create/edit/delete.
- `/customers` customer list/create/edit/delete.
- `/warehouses` warehouse list/create/edit/delete.

Master data pages include:

- pagination
- search
- create/edit modal
- delete confirmation
- loading, empty, and error states
- validation/API error display
- professional card layout, page header, compact actions, and localized Indonesian labels
- reference IDs are truncated with tooltip/copy affordance where useful

Role behavior:

- OWNER and ADMIN see create/edit/delete actions.
- WAREHOUSE_STAFF gets read-only master data UI.
- Backend authorization remains the source of truth; HTTP 403 is handled by the API client.

### Stock Pages

- `/stock/mutations`
  - Uses `GET /api/stock/mutations`.
  - Supports product, warehouse, start date, and end date filters.
  - Supports backend pagination with page, limit, total, totalPages, and items.
  - Resets to page 1 when filters change.
  - Shows timestamp, source, reference, SKU, product name, warehouse name, quantity change, and resulting balance.

- `/stock/products`
  - Uses `GET /api/stock/product/:productId`.
  - Provides searchable product selector.
  - Shows stock across warehouses with warehouse name and product SKU when returned.
  - Derives total stock from returned `totalPcs` values.

### Operational History

- `/stock-adjustments` paginated stock adjustment history.
- `/stock-opnames` paginated stock opname history.

Both history pages include:

- warehouse filter
- start date filter
- end date filter
- detail modal
- warehouse name
- creator name/email where available
- item SKU/product name
- item detail table based on backend response fields
- consistent filter bar, card layout, loading/empty/error states, and compact detail actions

---

## Shared Frontend Components

Added or reused:

- `Button`
- `Badge`
- `Card`
- `DataTable`
- `FilterBar`
- `PageHeader`
- `PaginationControls`
- `ReferenceText`
- `SearchInput`
- `FormInput`
- `SelectInput`
- `StatCard`
- `LoadingSkeleton`
- `Modal`
- `EmptyState`
- `ErrorState`
- existing SweetAlert notification/confirmation helpers
- existing `LoadingOverlay`
- existing `SmartSelect`

Shared page patterns:

- `MasterDataPage`
- `HistoryPage`
- `pageConfigs`

UI improvements verified in this sprint:

- left sidebar/topbar application shell
- responsive drawer navigation
- redesigned dashboard
- redesigned master data, inventory list, stock report, history, detail, and transaction form surfaces
- compact tables with sticky headers, numeric alignment, status badges, hover states, empty states, and skeleton loading
- inline form helper/error support and accessible focus styling
- icon buttons/actions through `lucide-react`

---

## Tests

Existing backend service tests pass.

Covered areas include:

- inventory stock calculation
- inbound/outbound create and cancellation
- inbound/outbound pagination service behavior
- auth/JWT/RBAC
- stock adjustment creation and rollback
- stock adjustment history
- stock opname history
- master data audit logging
- user creation audit logging
- product SKU required validation
- duplicate SKU rejection
- product search filter pass-through for SKU/name search
- stock mutation pagination
- stock mutation combined filters and pagination pass-through
- stock mutation display fields
- empty mutation pagination
- invalid mutation pagination normalization

Frontend Vitest tests cover:

- unauthenticated redirect to login
- authenticated protected route access
- multi-item inbound add/remove rows
- inbound duplicate product prevention
- inbound zero quantity rejection
- multi-item outbound add/remove rows
- outbound displayed stock validation
- outbound insufficient stock blocking
- role-based cancellation visibility
- cancellation reason validation

---

## Production Readiness

Added:

- `backend/Dockerfile` multi-stage Go build with minimal Alpine runtime, non-root user, and healthcheck.
- `frontend/Dockerfile` build-stage Vite build with nginx runtime.
- `frontend/nginx.conf` with SPA fallback, `/health`, API proxying, and basic security headers.
- `docker-compose.yml` with Postgres, backend, frontend, healthchecks, and named `postgres_data` volume.
- Root `.env.example`, `.env.development.example`, `.env.testing.example`, `.env.production.example`.
- `backend/.env.example` and `frontend/.env.example`.
- GitHub Actions workflow at `.github/workflows/ci.yml`.

Backend production controls now include:

- environment-based DB SSL mode and connection pool settings
- configurable JWT expiration
- restricted CORS origins
- request timeout and body-size limit
- panic recovery
- request IDs
- structured request logs
- security headers
- startup config logging without secrets

---

## Current Technical Debt

- Permissions table is not implemented.
- Supplier service tests, customer service tests, and warehouse service tests remain incomplete.
- Existing inbound/outbound create forms do not support inline product creation because SKU is required.
- Repository-level SQL tests are still absent for joined operational display queries.
- OpenAPI spec is source-maintained manually; generated annotations/spec validation are not yet configured.
- Docker image builds were not run in this validation pass; `docker compose config` was validated only.
- `frontend/index.html` still contains legacy Tailwind CDN and Font Awesome CDN references from the original prototype shell; the new UI components use local CSS and `lucide-react`, but full removal requires converting remaining utility-class usage.
- Browser/manual responsive inspection was not run in this validation pass; automated build and tests passed.

---

## Recommended Next Sprint

1. Remove legacy CDN dependencies from `frontend/index.html` by replacing remaining utility-class usage with local CSS or a proper build-time Tailwind setup.
2. Add browser-level responsive checks for desktop/tablet/mobile and document screenshots.
3. Add repository-level tests for joined inbound/outbound/history/stock mutation read queries.
4. Add missing supplier/customer/warehouse service tests.
5. Add generated OpenAPI workflow or schema validation for the manual spec.

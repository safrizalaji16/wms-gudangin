# DESIGN.md

# Gudangin WMS System Design

## 1. Overview

Gudangin WMS is a warehouse and inventory management system for SMEs. It manages master data, inbound and outbound transactions, stock corrections, and stock reports across several warehouses.

This document describes the system as it is built. The product requirements are in PRD.md.

The backend uses Go, Fiber, goqu and PostgreSQL. The frontend uses React, Vite and Tailwind CSS.

---

## 2. Design Goals

* Correct stock comes first: a balance always equals the sum of its mutations
* Simple to develop and maintain
* Several warehouses
* Every change can be traced to a user and a document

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

| Layer | Package | Does | Does not |
| ----- | ------- | ---- | -------- |
| API | `internal/api` | Routes, roles, request parsing and validation, status codes | Business rules, queries |
| Service | `internal/service` | Business rules, stock calculation, transactions, audit entries | SQL |
| Repository | `internal/repository` | Queries with goqu, mapping rows to entities | Business rules, calls to other repositories |
| Domain | `domain` | Entities, constants, and the interfaces of services and repositories | Logic |
| DTO | `dto` | Request and response bodies with their validation rules | Logic |

`internal/app/app.go` connects the layers. There is no dependency injection framework.

---

## 5. Project Structure

```text
backend/
├── cmd/
│   ├── create-owner/     first OWNER of a new installation
│   └── seed/             demo data, development and test only
├── domain/               entities and interfaces
├── dto/                  request and response bodies
├── internal/
│   ├── api/              handlers, middleware, OpenAPI
│   ├── app/              wiring, integration tests
│   ├── config/
│   ├── connection/
│   ├── report/           Excel and PDF files
│   ├── repository/
│   ├── service/
│   ├── testdb/           a real database for tests
│   └── util/             error kinds, validation
├── migrations/
└── main.go
frontend/                 see frontend/README.md
scripts/                  backup, restore, smoke tests
```

---

## 6. Database Design

The migrations in `backend/migrations` define the schema. All primary keys are UUIDs, and all times are `timestamptz`. Every table except `stock_mutations`, `audit_logs`, `roles` and the item tables of corrections also has `updated_at`.

The first tables use column prefixes (`trx_in_`, `trx_out_`, `whs_`). They were kept to avoid a breaking migration.

### Master data

| Table | Columns | Rules |
| ----- | ------- | ----- |
| `products` | `product_pk`, `sku`, `product_name`, `pcs_per_dus`, `min_stock_pcs` | SKU unique and not empty; `pcs_per_dus` > 0; `min_stock_pcs` >= 0, where 0 means no low-stock warning |
| `suppliers` | `supplier_pk`, `supplier_name` | |
| `customers` | `customer_pk`, `customer_name` | |
| `warehouses` | `whs_pk`, `whs_name` | |

A record that a transaction uses cannot be deleted. Foreign keys enforce this, and the API answers 409.

### Transactions

| Table | Columns | Rules |
| ----- | ------- | ----- |
| `inbound_headers` | `trx_in_pk`, `trx_in_no`, `whs_id`, `trx_in_date`, `trx_in_suppl_id`, `trx_in_notes`, `status`, `cancelled_at`, `cancelled_by`, `cancellation_reason` | Number unique; status `ACTIVE` or `CANCELLED` |
| `inbound_details` | `trx_in_d_pk`, `trx_in_idf` (header), `trx_in_d_product_id`, `trx_in_d_qty_dus`, `trx_in_d_qty_pcs`, `total_pcs` | Quantities >= 0 |
| `outbound_headers`, `outbound_details` | The same with the prefix `trx_out_` | `trx_out_suppl_id` holds the **customer** |

`total_pcs` is stored with each line. A later change of `pcs_per_dus` therefore does not change old transactions.

### Stock

| Table | Columns | Rules |
| ----- | ------- | ----- |
| `stocks` | `product_id`, `warehouse_id`, `total_pcs` | One row per product and warehouse; `total_pcs` >= 0 |
| `stock_mutations` | `mutation_pk`, `mutation_source`, `reference_id`, `reference_no`, `warehouse_id`, `product_id`, `qty_pcs`, `balance_after_pcs`, `created_at` | `qty_pcs` is negative when stock goes out |
| `stock_adjustments` | `adjustment_pk`, `adjustment_no`, `warehouse_id`, `note`, `created_by` | Number unique |
| `stock_adjustment_items` | `adjustment_item_pk`, `adjustment_id`, `product_id`, `qty_pcs`, `balance_after_pcs` | `qty_pcs` not 0, `balance_after_pcs` >= 0 |
| `stock_opnames` | `opname_pk`, `opname_no`, `warehouse_id`, `status`, `note`, `created_by` | Number unique |
| `stock_opname_items` | `opname_item_pk`, `opname_id`, `product_id`, `system_pcs`, `counted_pcs`, `difference_pcs`, `adjustment_id` | `counted_pcs` >= 0 |

`stocks` is the current balance and `stock_mutations` is the ledger behind it. Mutation sources:

```text
inbound            outbound
inbound_cancel     outbound_cancel
stock_adjustment   stock_opname
```

### Users and audit

| Table | Columns | Rules |
| ----- | ------- | ----- |
| `roles` | `role_pk`, `role_code`, `role_name` | Filled by a migration |
| `users` | `user_pk`, `role_id`, `name`, `email`, `password_hash`, `is_active`, `token_version` | Email unique, ignoring case |
| `audit_logs` | `audit_pk`, `user_id`, `action`, `entity_type`, `entity_id`, `description`, `created_at` | |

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

## 8. Stock-Changing Flows

Inbound, outbound, adjustment, opname and cancellation follow the same steps:

```text
Validate the request, master data and quantities
      |
      v
Start a database transaction
      |
      v
Write the document (header and items)
      |
      v
For every product, in a fixed order:
  lock the balance -> check the new balance -> write the balance -> write the mutation
      |
      v
Write the audit entry
      |
      v
Commit; any error before this point rolls everything back
```

`applyStockChanges` in `internal/service/stock_ledger.go` is the only code that writes balances. It locks products in a fixed order, so two transactions cannot block each other forever.

Common rules:

* Product, warehouse, supplier and customer must exist.
* A document holds at most 200 lines. An opname lists each product once.
* A document number is unique per document type.
* Stock never goes below zero.

---

## 9. Rules per Transaction

| Transaction | Effect on stock | Extra rules |
| ----------- | --------------- | ----------- |
| Inbound | Adds | Quantity greater than zero |
| Outbound | Removes | Quantity greater than zero; enough stock |
| Cancel inbound or outbound | Reverses the document | Needs a reason; only once; refused when the reversal would make stock negative |
| Stock adjustment | Adds or removes | Quantity not zero |
| Stock opname | Sets the balance to the counted quantity | Counted quantity zero or more |

A document is never edited or deleted. A wrong inbound or outbound is cancelled; a wrong adjustment or opname is corrected with a new one.

An opname compares each count with the balance while that balance is locked. Differences are written as a stock adjustment numbered `<opname number>-ADJ`, with the mutation source `stock_opname`.

---

## 10. API Conventions

The OpenAPI document at `/api/docs/openapi.json` is the reference for every endpoint. It is built from the DTOs.

Success:

```json
{
  "success": true,
  "message": "",
  "data": {}
}
```

Error. `errors` maps a field to its message and only appears for an invalid body:

```json
{
  "success": false,
  "message": "Data yang dikirim belum valid",
  "errors": { "sku": "sku wajib diisi" }
}
```

Lists:

| Endpoint | Page shape | Without `page` and `limit` |
| -------- | ---------- | -------------------------- |
| Master data, `/api/stock` | Array in `data`, with `meta` next to it | Every row |
| All other lists | `{items, total, page, limit, totalPages}` in `data` | First page |

Lists accept `search`, `sortBy` and `sortDir` where the OpenAPI document says so. An unknown `sortBy` falls back to the default order.

---

## 11. Error Handling

Services return one of the error kinds in `internal/util`. The API layer maps the kind to a status:

| Status | Meaning |
| ------ | ------- |
| 400 | Invalid request |
| 401 | No valid session |
| 403 | The role is not allowed to do this |
| 404 | Not found |
| 409 | Conflict: duplicate, not enough stock, record in use, already cancelled |
| 429 | Too many failed logins |
| 500, 504 | Unexpected error, or the request took too long |

An unexpected error is logged with its request ID. The client only gets a general message.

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

## 13. Authentication and Authorization

Login returns a JWT (HS256). Every route under `/api` needs it, except login and the API documentation.

The server reads the user on each request, so a new role or a deactivated account takes effect immediately. A password change increases the `token_version` of the user, and a token with an older version is refused.

Login is limited per five minutes to 10 failures per account and address, and to 100 failures per address.

| Feature | OWNER | ADMIN | WAREHOUSE_STAFF |
| ------- | ----: | ----: | --------------: |
| View dashboard, stock, mutations, master data | Yes | Yes | Yes |
| Create inbound, outbound, adjustment, opname | Yes | Yes | Yes |
| Cancel inbound and outbound | Yes | Yes | No |
| Change master data | Yes | Yes | No |
| Export reports | Yes | Yes | No |
| Manage users, view audit log | Yes | No | No |

The roles are fixed, so there is no permissions table. The last active OWNER cannot be deactivated or given another role, and nobody can do that to their own account.

---

## 14. Audit Log

Every change writes one row in `audit_logs`, in the same database transaction as the change. Without an audit entry there is no change.

| Action | Used for |
| ------ | -------- |
| `CREATE`, `UPDATE`, `DELETE` | Master data, users, passwords, new inbound and outbound |
| `CANCEL` | Cancelled inbound and outbound |
| `STOCK_CHANGE` | Stock adjustment and opname |

The description names the document or record. Passwords are never logged. Only an OWNER can read the log.

---

## 15. Reporting

| Report | Screen | Export |
| ------ | ------ | ------ |
| Stock, all warehouses or one | `/stock` | Excel, PDF |
| Stock of one product per warehouse | `/stock/products` | |
| Mutation history by date, product, warehouse, source | `/stock/mutations` | Excel, PDF |

An export uses the filters of the screen and holds at most 10,000 rows. A larger one is refused with a request to narrow the filters.

Stock status: `EMPTY` at 0, `LOW` at or below the minimum stock of the product, otherwise `SAFE`.

Not built yet: fast and slow moving products, stock trend analysis.

---

## 16. Frontend

React 19 with React Router, Axios and Tailwind CSS, in plain JavaScript. The interface is in Indonesian and works on phones.

```text
/login
/                       dashboard
/inbound                list, /create, /:id
/outbound               list, /create, /:id
/stock-adjustments      list, /create, /:id
/stock-opnames          list, /create, /:id
/stock                  stock report
/stock/products
/stock/mutations
/products  /suppliers  /customers  /warehouses
/users  /audit-logs     OWNER
/account                profile and password
```

The frontend hides what a role cannot do. The backend decides.

---

## 17. Dashboard

* Number of products, warehouses, suppliers and customers
* Total stock, and the number of low and empty products
* Low-stock products
* Stock movement of the last 14 days
* Latest inbound and outbound transactions

---

## 18. Security

* Passwords hashed with bcrypt
* JWT with expiry, ended early by a password change
* Input validation on every body, and limits on body size and request time
* Queries built with parameters
* CORS restricted to the configured origins, security headers, and a content security policy on the frontend
* Settings and secrets from the environment. In production the server refuses a missing, short or placeholder `JWT_SECRET`
* Demo accounts only in development and test
* The backend container runs as a normal user. PostgreSQL and the API port are bound to the local machine

---

## 19. Performance

Indexes exist for the SKU, the document numbers, the product and warehouse of `stocks` and `stock_mutations`, the transaction dates, the statuses, and the creation times that lists are ordered by.

Lists load their items with one query per page, not one per row. Lists that keep growing are always paged.

docs/PRODUCTION_READINESS.md has measured response times.

---

## 20. Future Improvements

* Barcode scanning with the camera (the product field already accepts a scanner that types the SKU)
* Email notifications for low stock
* Fast and slow moving products, stock trends
* Purchase and sales orders
* Supplier and customer portals
* Mobile app, several companies, accounting integration

---

## 21. Key Design Risks

| Risk | Mitigation |
| ---- | ---------- |
| Stock and mutations disagree | One database transaction, one function that writes balances |
| Two users take the last stock at the same time | The balance is locked before it is checked; the database also refuses a negative balance |
| Mutation history becomes slow | Indexes, paging, an export limit |
| Staff see or change more than they should | Role check on each route in the backend |
| Data loss | Backup and restore scripts, see docs/BACKUP.md. The schedule must be set up per installation |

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

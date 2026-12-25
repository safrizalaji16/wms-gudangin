# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Project rules (layering, stock/mutation/transaction rules, roles, naming) live in AGENTS.md and apply in full:

@AGENTS.md

## Commands

Backend (run from `backend/`; `make` targets load `backend/.env`, copy it from `.env.example`; plain `make` lists all targets):

```bash
make run                 # API on :3000 (Swagger UI at /api/docs)
make migrateup           # needs the golang-migrate CLI; also migratedown (1 step), migrateversion, migrateforce
make migratenew          # prompts for a name, creates a sequential up/down pair
make seed                # demo master data and one user per role; refuses to run unless APP_ENV is development or test
make check               # fmt-check, vet, staticcheck, tests: what CI runs, minus the database tests

go test ./internal/service -run '^TestName$' -v   # single test
WMS_TEST_DATABASE_URL='postgres://user:pass@localhost:5432/postgres?sslmode=disable' make test-integration
```

`WMS_TEST_DATABASE_URL` only names a server: every integration test creates and drops its own database (`internal/testdb`). Without it those tests are skipped, so a green `go test ./...` does not cover SQL.

Frontend (run from `frontend/`):

```bash
npm run dev              # Vite on :5173, proxies /api to :3000 (VITE_PROXY_TARGET changes the target)
npm run test:run         # one-shot; `npm test` starts watch mode
npx vitest run src/test/SmartSelect.test.jsx   # single file; add -t "name" for one test
npm run lint
npm run build
```

Full stack (repo root): `docker compose up --build` needs `JWT_SECRET` in the root `.env`. It migrates, then serves the frontend on :8080 (nginx proxies `/api/`). It does not seed; create the first user with `docker compose exec backend /app/create-owner -name … -email …`.

- `python3 scripts/compose_smoke.py` builds a throwaway stack, tests it end to end and removes it.
- `python3 scripts/test_compose.py` checks the compose file only.
- `node scripts/browser-smoke.mjs` opens every page in a real browser (setup in the file header). It checks menu links, headings and button texts, so update it when those change.

## Backend architecture

Go module `backend` using Fiber v2, goqu and `lib/pq`. `internal/app/app.go` is the composition root: every repository, service and handler is wired there by hand.

- `domain/` holds entities, constants, and the **interfaces** for both repositories and services. It imports `dto/`, so `dto/` must never import `domain/`.
- **Routes:** login and the docs are registered before the `Authenticate` middleware, which covers the rest of `/api`. Restrict a route with `ownerOnly`, `managersOnly` or `operatorsOnly` from `auth_middleware.go`. `RequireRoles` always admits OWNER.
- **Sessions:** `Authenticate` reads the user on every request, so a new role or a deactivation counts immediately. A password change increases `token_version`, which ends every existing session of that user.
- **OpenAPI:** `internal/api/docs.go` lists the endpoints by hand; the schemas come from the DTOs and their `validate` tags. A test fails when a registered route is missing.

### Stock-changing operations

Inbound, outbound, adjustment, opname and cancellation share the same helpers. Use them for new ones:

1. Validate and build the document before the transaction starts.
2. `inTransaction(ctx, manager, func(tx) error {...})` commits, or rolls back on any error.
3. Write the header and items with `tx`.
4. `applyStockChanges` (`stock_ledger.go`) is the only code that writes balances. It locks each balance in a fixed order, refuses a negative result and writes the mutation.
5. `auditService.Log` with the same `tx`, last.

`stocks` is the current balance per product and warehouse; `stock_mutations` is the ledger. An opname writes its differences as an adjustment numbered `<opnameNo>-ADJ`, but with the mutation source `stock_opname`.

Documents are never edited or deleted. `Cancel` reverses an inbound or outbound, updating the header status first so that a concurrent cancellation fails before it touches stock.

### Conventions that are easy to miss

- **Not found:** repository `GetByID`-style methods return a zero-value struct and a nil error. The service `find` helpers turn that into a 404.
- **Errors:** return `util.Invalid`, `NotFound`, `Conflict` or `Unauthorized` with an Indonesian message; the user sees it as is. Any other error is logged and answered with a general 500. `translateError` in the repository package turns unique and foreign key violations into conflicts.
- **`validateRequest` returns `(valid, err)`:** handlers must return `err` when `valid` is false, even if it is nil, because the 400 response has already been written.
- **Two pagination shapes:** master data and `/api/stock` return an array in `data` with a sibling `meta`, and every row when `page` and `limit` are omitted. All other lists return `{items, total, page, limit, totalPages}` inside `data` and are always paged.
- **Legacy names:** the customer on an outbound is `trx_out_suppl_id` / `TrxOutSupplID` / `trxOutSupplId`. Column names are prefixed (`trx_in_pk`, `trx_in_d_qty_dus`, `whs_pk`).
- **Service tests** use hand-written fakes shared across the `service` package (mostly in `inventory_test.go`). Changing a `domain` interface means updating them.

## Frontend architecture

React 19 with Vite, in plain JavaScript. UI text is Indonesian; reuse the wording in `utils/labels.js` and the menu in `layouts/AppLayout.jsx`.

- Most pages are generic and driven by config objects: `MasterDataPage` by `pages/pageConfigs.js`; `TransactionList`, `TransactionCreate` and `TransactionDetail` by `pages/transactionPageConfigs.js` (inbound, outbound, adjustments, opnames). Change columns, fields or API bindings in the config, not the page.
- `useResource(load)` and `usePagedList(load, …)` load data and ignore outdated answers. `load` must be a stable function, otherwise it loads in a loop. `usePagedList` keeps page, sorting and filters in the URL.
- API calls go through `services/*Api.js`. `getPage` converts the master data list shape to the page shape, so components only see one. `libs/api.js` adds the token and returns to `/login?expired=1` on a 401.
- `App` renders once. Checks that depend on the session belong in a component (`GuestRoute`, `ProtectedRoute`, `RoleRoute`), not in the route table.
- `utils/roles.js` only hides UI actions. The backend role checks are authoritative.
- `styles.css` holds the shared classes, with the Tailwind utilities last so that they can override them.
- Page tests mock `libs/api` and answer calls with `respond` from `src/test/fakeApi.js`; an unexpected request fails.

## Which docs to trust

- `DESIGN.md` describes the system as built, including the schema. `PRD.md` holds the requirements.
- `docs/PRODUCTION_READINESS.md` lists what was verified and the open release gates. The project is not approved for production.
- `TASKS.md` tracks progress, `PROJECT_STATUS.md` summarises it.

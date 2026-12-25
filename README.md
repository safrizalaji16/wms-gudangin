# Gudangin WMS

Gudangin WMS is a warehouse management system for small and medium businesses. It records goods that come in and go out of several warehouses, keeps the stock balance correct, and shows who changed what. The interface is in Indonesian.

## Features

- **Transactions:** inbound and outbound documents with several products each, in *dus* (cartons) and *pcs*. Cancelling a document reverses its stock.
- **Stock corrections:** stock adjustments, and stock opname (physical count) that corrects the differences by itself.
- **Reports:** stock per warehouse, stock per product, and the full mutation history. Export to Excel and PDF.
- **Dashboard:** totals, low-stock products, 14 days of stock movement, and the latest transactions.
- **Master data:** products (SKU, contents per dus, minimum stock), suppliers, customers and warehouses.
- **Users and audit log:** three roles, and a log of every change.

Stock is stored in pcs. Every change is written in one database transaction together with its mutation and audit entry, and a balance can never become negative.

## Technology

| Part | Stack |
|---|---|
| Backend | Go 1.26, Fiber, goqu, PostgreSQL 18 |
| Frontend | React 19, Vite, Tailwind CSS |
| Deployment | Docker Compose, nginx |

## Run with Docker

Requires Docker with Compose.

```bash
cp .env.example .env                              # then set DB_PASSWORD and JWT_SECRET
docker compose up -d --build                      # migrates the database, then starts the application
docker compose exec backend /app/create-owner -name "Your Name" -email you@example.com
```

Generate the secrets with `openssl rand -hex 24` for `DB_PASSWORD` and `openssl rand -hex 32` for `JWT_SECRET`. `create-owner` asks for a password and creates the first OWNER account. It refuses to run when an active OWNER exists.

Open <http://localhost:8080>. The API (port 3000) and PostgreSQL (port 5432) are only reachable from the same machine.

For a server, start from `.env.production.example` instead and read [docs/PRODUCTION_READINESS.md](docs/PRODUCTION_READINESS.md) first.

## Run for development

Requires Go 1.26, Node.js 24, PostgreSQL, and the [golang-migrate](https://github.com/golang-migrate/migrate) CLI.

```bash
cd backend
cp .env.example .env       # set the database login; create the database yourself
make migrateup
make seed                  # demo data and accounts
make run                   # API on http://localhost:3000
```

```bash
cd frontend
npm ci
npm run dev                # application on http://localhost:5173
```

The Vite server passes `/api` on to port 3000. Set `VITE_PROXY_TARGET` in `frontend/.env` when the backend listens elsewhere.

`make seed` creates one account per role. It only runs when `APP_ENV` is `development` or `test`, because the password is public:

| Email | Role | Password |
|---|---|---|
| `owner@gudangin.com` | OWNER | `admin123` |
| `admin@gudangin.com` | ADMIN | `admin123` |
| `staff@gudangin.com` | WAREHOUSE_STAFF | `admin123` |

## Roles

| Action | OWNER | ADMIN | WAREHOUSE_STAFF |
|---|:-:|:-:|:-:|
| View the dashboard, stock, mutations and master data | Yes | Yes | Yes |
| Create inbound, outbound, adjustments and opnames | Yes | Yes | Yes |
| Cancel inbound and outbound | Yes | Yes | No |
| Change master data | Yes | Yes | No |
| Export reports | Yes | Yes | No |
| Manage users and view the audit log | Yes | No | No |

## API

The running backend serves its own documentation: Swagger UI at `/api/docs`, OpenAPI at `/api/docs/openapi.json`. Every other route under `/api` needs a bearer token, except `POST /api/auth/login`. `/health` and `/ready` are for monitoring.

## Checks

```bash
cd backend && make check                    # format, vet, staticcheck, tests
cd frontend && npm run lint && npm run test:run && npm run build
```

The database tests are skipped unless `WMS_TEST_DATABASE_URL` points to a PostgreSQL server. Each test creates and drops its own database there:

```bash
WMS_TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable' make test-integration
```

| Script | What it proves |
|---|---|
| `python3 scripts/test_compose.py` | The Compose file keeps its safety rules |
| `python3 scripts/compose_smoke.py` | A new stack builds, migrates, books stock correctly and keeps its data. Removes everything afterwards |
| `node scripts/browser-smoke.mjs` | Every page opens on a desktop and a phone screen. Needs Playwright; see the top of the file |

CI runs everything except the two smoke scripts.

## Documentation

| File | Content |
|---|---|
| [PRD.md](PRD.md) | Product requirements |
| [DESIGN.md](DESIGN.md) | Architecture, database, stock rules and API conventions |
| [docs/BACKUP.md](docs/BACKUP.md) | Backup and restore |
| [docs/PRODUCTION_READINESS.md](docs/PRODUCTION_READINESS.md) | What has been verified and what still blocks a release |
| [PROJECT_STATUS.md](PROJECT_STATUS.md) | What is finished and what is planned |
| [TASKS.md](TASKS.md) | Task list |
| [AGENTS.md](AGENTS.md) | Development rules |

## License

This project is developed for testing and demonstration purposes.

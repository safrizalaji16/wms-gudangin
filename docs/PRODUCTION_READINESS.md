# Production readiness

**Status: the application is verified locally. It is NOT approved for production.** The open points below need decisions and access that only the owner of the installation has.

All checks ran on 25 December 2026 on a development machine, against throwaway databases and containers. No production system was touched.

## Open before a release

| Point | What is needed |
|---|---|
| HTTPS and domain | A reverse proxy or load balancer with a certificate in front of the frontend port. The frontend itself only speaks HTTP |
| Secrets | A new `JWT_SECRET` and `DB_PASSWORD`, stored outside the repository |
| Daily backup | A schedule, a second location, a retention rule, and an alert on failure. See [BACKUP.md](BACKUP.md) |
| Monitoring | Alerts on `/ready`, disk space and error logs. The 99% uptime target cannot be shown without it |
| Existing database | Back it up and test the migrations on a copy first; see [Upgrade an existing database](#upgrade-an-existing-database) |
| Review and approval | A second person reviews the changes and approves the release |

## Verified

| Gate | Evidence |
|---|---|
| Backend quality | gofmt, `go vet` and staticcheck without findings; all tests pass with the race detector on a real PostgreSQL 18 |
| Frontend quality | ESLint without findings; 55 tests pass; production build succeeds |
| Dependencies | `npm audit`: 0 vulnerabilities. `govulncheck`: 0 vulnerabilities that the code can reach |
| Authentication and roles | Integration tests call the endpoints with each role; every route except login and the documentation refuses requests without a token |
| Stock consistency | Integration tests on PostgreSQL: parallel outbounds never oversell, a parallel cancellation counts once, opposite product orders do not deadlock |
| Migrations | All migrations up, down and up again |
| New installation | `scripts/compose_smoke.py`: images build, migrations run, first owner, inbound, outbound, refused oversell, cancellation, reports |
| Persistence | The same script recreates the PostgreSQL container; the data stays |
| Browser | `scripts/browser-smoke.mjs`: 87 of 87 checks with fixtures, and 87 of 87 with the real API, on 1440 px and 390 px screens. Creating, cancelling, opname, export and user management were tested in a browser on the real API as well, with scripts that are not part of the repository |
| Backup and restore | A backup was restored into a new database with identical row counts and stock totals. A damaged bundle, an existing target and the source name as target were refused |

## Response times

Measured on the development machine with 2,000 products, 30,000 inbound documents and 120,000 stock movements. One request at a time, 20 per endpoint. The PRD asks for less than 300 ms, and for reports within 5 seconds.

| Request | 95th percentile |
|---|---:|
| Dashboard | 38 ms |
| Product, stock, inbound and mutation lists, first page | 2–24 ms |
| Last page of 120,000 mutations | 130 ms |
| All stock of one warehouse (2,000 rows) | 20 ms |
| Create an inbound or outbound with 5 products | 9 ms |
| Create an inbound or outbound with 100 products | 182 ms |

An export of 9,980 mutations took 0.2 seconds as Excel and 0.3 seconds as PDF. Response times under many simultaneous users were not measured.

## Upgrade an existing database

`make migrateversion` shows where the database is. The migrations from 15 on need attention when data exists:

| Migration | Watch for |
|---|---|
| 15 | Converts all times to `timestamptz`. It assumes that the server ran in the time zone Asia/Jakarta |
| 16 | Makes inbound and outbound numbers unique. It stops when duplicates exist |
| 17 | Adds the minimum stock per product, 0 for existing products |
| 18 | Adds the token version. Everyone has to log in again |
| 19 | Makes emails unique, ignoring case. It stops when duplicates exist |
| 20 | Adds date indexes |

Find duplicates before you start:

```sql
SELECT trx_in_no, count(*) FROM inbound_headers GROUP BY 1 HAVING count(*) > 1;
SELECT trx_out_no, count(*) FROM outbound_headers GROUP BY 1 HAVING count(*) > 1;
SELECT lower(email), count(*) FROM users GROUP BY 1 HAVING count(*) > 1;
```

## Repeat the checks

```bash
cd backend && make check && WMS_TEST_DATABASE_URL=… make test-integration
cd backend && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
cd frontend && npm ci && npm audit && npm run lint && npm run test:run && npm run build
python3 scripts/test_compose.py
python3 scripts/compose_smoke.py
node scripts/browser-smoke.mjs
```

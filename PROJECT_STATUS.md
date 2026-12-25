# Project status

The MVP of [PRD.md](PRD.md) is finished and tested, together with authentication, audit log, stock corrections, dashboard and exports. The project is **not approved for production** yet: hosting, HTTPS, scheduled backups and monitoring still have to be arranged. See [docs/PRODUCTION_READINESS.md](docs/PRODUCTION_READINESS.md).

## Finished

| Area | State |
|---|---|
| Master data | Products, suppliers, customers, warehouses, with search, sorting and paging |
| Inbound and outbound | Several products per document, filters, detail page, cancellation with a reason |
| Stock corrections | Adjustment and opname, each with a form, a history and a detail page |
| Reports | Stock, stock per product, mutation history; Excel and PDF |
| Dashboard | Totals, low stock, 14 days of movement, latest transactions |
| Users | Three roles, user management, own password change |
| Audit log | Every change, readable by the OWNER |
| Operations | Docker Compose, CI, health checks, backup and restore scripts |

## Requirements that need attention

| PRD requirement | State |
|---|---|
| Daily database backup | Scripts are ready and tested. The schedule must be set up on the production host |
| 99% uptime | Cannot be shown without a production environment and monitoring |
| 100,000+ stock movements, API below 300 ms, reports within 5 seconds | Measured with 120,000 movements; see docs/PRODUCTION_READINESS.md |

## Known limits

- An export holds at most 10,000 rows. Larger ones must be split with filters.
- Adjustments and opnames cannot be cancelled. A new one corrects them.
- The three roles are fixed. Permissions cannot be set per user.
- Stock levels are visible to all roles for all warehouses. A user cannot be tied to one warehouse.
- Fiber v2 still gets fixes but has been replaced by Fiber v3. Plan that move; it changes every handler.
- Column names of the first tables keep their old prefixes, and the outbound customer is stored as `trx_out_suppl_id`.

## Next

The future features of the PRD, in its order: low-stock email, barcode scanning with the camera, purchase and sales orders, portals, mobile app, several companies, accounting integration.

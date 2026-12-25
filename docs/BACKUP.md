# Backup and restore

`scripts/db-backup.sh` writes a consistent logical backup. `scripts/db-restore.sh` restores it into a **new** database. Neither script changes or drops an existing database.

The daily backup that the PRD asks for is not active until someone schedules it on the production host. See [Schedule](#schedule).

## Requirements

- `pg_dump` and `pg_restore` of the same major version as the server, or newer. Compose runs PostgreSQL 18, and `pg_dump` 16 refuses to dump it.
- A login without a prompt: a `~/.pgpass` file with mode 0600, or `PGPASSWORD` in the environment. The scripts never ask for a password.

When the host has no matching tools, run the scripts in a `postgres:18-alpine` container, as shown below for the backup.

## Create a backup

| Variable | Meaning |
|---|---|
| `PGHOST`, `PGPORT`, `PGUSER`, `PGDATABASE` | Database to back up. All are required, so the script never guesses a target. |
| `BACKUP_DIR` | Destination. It must belong to the current user with mode 0700. The script creates it when it does not exist. |

```bash
PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres PGDATABASE=wms-gudangin \
BACKUP_DIR=/var/backups/gudangin ./scripts/db-backup.sh
```

With the Compose stack, from the repository root. The container shares the network of the database container, which accepts local connections without a password:

```bash
install -d -m 700 "$HOME/gudangin-backups"
docker run --rm --user "$(id -u):$(id -g)" \
  --network "container:$(docker compose ps -q postgres)" \
  -e PGHOST=127.0.0.1 -e PGPORT=5432 -e PGUSER=postgres -e PGDATABASE=wms-gudangin \
  -e BACKUP_DIR=/backups \
  -v "$PWD/scripts:/scripts:ro" -v "$HOME/gudangin-backups:/backups" \
  postgres:18-alpine sh /scripts/db-backup.sh
```

Use the values of `DB_USER` and `DB_NAME` from `.env`. The printed path is the one inside the container: `/backups/...` is `$HOME/gudangin-backups/...`.

The script prints the path of the finished bundle, for example `/var/backups/gudangin/20261225T013000Z-Ab12Cd34`:

| File | Content |
|---|---|
| `database.dump` | Dump in the custom format of `pg_dump` |
| `source-db` | Name of the database that was backed up |
| `SHA256SUMS` | Checksums of the two files above |

A failed run leaves no bundle and exits with a non-zero status.

The dump contains customer data and password hashes. Keep it encrypted, and keep a copy on another machine: a backup on the same disk does not survive that disk.

## Restore

```bash
PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres RESTORE_DB=wms-gudangin-restore \
./scripts/db-restore.sh /var/backups/gudangin/20261225T013000Z-Ab12Cd34 --confirm wms-gudangin-restore
```

The script stops before it creates anything when:

- the checksums do not match;
- the target already exists, is a system database, or has the same name as the source;
- `--confirm` does not repeat the value of `RESTORE_DB`.

The restore runs in one transaction. When it fails, the new database stays behind empty so you can inspect it.

### Check the result before you use it

```sql
-- Every balance must equal the sum of its mutations. Expect no rows.
SELECT s.product_id, s.warehouse_id, s.total_pcs, COALESCE(SUM(m.qty_pcs), 0) AS from_mutations
FROM stocks s
LEFT JOIN stock_mutations m USING (product_id, warehouse_id)
GROUP BY s.product_id, s.warehouse_id, s.total_pcs
HAVING s.total_pcs <> COALESCE(SUM(m.qty_pcs), 0);

-- Expect the latest migration and dirty = false.
SELECT version, dirty FROM schema_migrations;
```

Then stop the backend, point `DB_NAME` to the restored database and start it again. Keep the old database until the application has been checked.

## Schedule

Example for cron, every day at 01:30. `/etc/gudangin/backup.env` holds the variables above and has mode 0600.

```cron
30 1 * * * . /etc/gudangin/backup.env && /opt/gudangin/scripts/db-backup.sh >> /var/log/gudangin-backup.log 2>&1
```

The variables in that file need `export`. The scripts do not delete old bundles, so add a retention rule that fits the disk. Alert on a non-zero exit status, and practise a restore regularly: only a restore proves that a backup works.

# Local data storage and archive snapshots

All farm data stays **on your machine** in development:

| Data | Where it lives |
|------|----------------|
| Animals, milk, feed, bills, users, audit, sales, etc. | PostgreSQL — Docker volume `sri-renuka-dairy-postgres-data` |
| Receipt photos, herd report images | SeaweedFS S3 — Docker volume `sri-renuka-dairy-seaweed-data` (bucket `renuka-uploads`) |
| JWT keys | `sri-renuka-dairy-api/tmp/jwt/` (not in archive — regenerate on new machine) |

Nothing is sent to a cloud host unless you configure it. Docker volumes persist until you delete them.

---

## Create a snapshot archive

With Docker running (`make docker-up` or `make dev` in another terminal):

```bash
cd /path/to/DFMS
make archive-snapshot
```

Output file:

```text
archives/sri-renuka-dairy_YYYYMMDDTHHMMSSZ.tar.gz
```

**Inside the `.tar.gz`:**

| Path | Contents |
|------|-----------|
| `snapshot/manifest.json` | Format version, timestamp, git commit, **row counts per table** |
| `snapshot/database.sql` | Full PostgreSQL dump (all business data) |
| `snapshot/uploads/` | Copy of S3 objects (if `aws` CLI can reach Seaweed on `:8333`) |
| `snapshot/README.txt` | Short description |

Copy this file to USB, NAS, or backup folder — that is your **archive**.

Optional: install [AWS CLI](https://aws.amazon.com/cli/) so uploads are included in the snapshot (`aws s3 sync` against local Seaweed).

---

## Restore from an archive

**Warning:** replaces the current database.

```bash
make archive-restore ARCHIVE=archives/sri-renuka-dairy_20251230T120000Z.tar.gz
```

You must confirm:

```bash
CONFIRM_RESTORE=yes make archive-restore ARCHIVE=archives/sri-renuka-dairy_20251230T120000Z.tar.gz
```

Then open http://127.0.0.1:3000 again.

---

## Quick SQL-only backup (legacy)

```bash
make -C sri-renuka-dairy-api backup
```

Writes `sri-renuka-dairy-api/tmp/backups/*.sql` (host `pg_dump`, not the full archive format).

---

## Production note

For a live farm server, schedule `make archive-snapshot` (cron) and store copies off the server. Rotate old archives according to your retention policy.
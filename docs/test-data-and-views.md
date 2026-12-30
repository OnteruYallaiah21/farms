# Test data and view formats

## Load data

**Default seed (empty farm — you add animals and daily records):**

```bash
cd sri-renuka-dairy-api
make migrate-up   # required on fresh DB
make seed         # farm, sheds, Admin + Supervisor (+ worker for tests only)
```

**Optional QA demo dataset** (animals, bills, 90-day milk/feed history):

```bash
make seed-demo    # SEED_DEMO=1 and SEED_BULK=1
```

**Remove all operational / demo rows** (keeps users and sheds):

```bash
make purge-demo-data
```

Docker: `docker compose exec api /app/migrate up`; seed profile runs the same `seed.sh` (demo off by default). Purge from the host: `DB_HOST=127.0.0.1 DB_PORT=5434 DB_PASSWORD=dfms-local make purge-demo-data` or exec into the seed container with `DB_HOST=postgres`.

## Accounts

| Role | Email (sign-in) | Password |
|------|-----------------|----------|
| Admin | `support@rdairyfarms.com` | `Welcome@8` |
| Supervisor | `operator@sri-renuka.local` | `Operator123!` |

Username `admin` still works for API/tests; the web app signs in with email. Only Admin can create other users under **Users and settings → Users**.

## Demo herd (`demo_farm.sql`)

| Number | Name | Status | Purpose |
|--------|------|--------|---------|
| BF-001 | Lakshmi | ACTIVE | Purchase, milk, daily activity |
| BF-002 | Ganga | ACTIVE | Pending correction |
| BF-003 | Chintu | ACTIVE | Calf |
| CT-001 | Rama | ACTIVE | Herd report incident |
| BUF-601 | Narmada | DEAD | Legacy ID |

Also seeded: submitted bill (approvals), approved bill, financial entry, milk/feed rows for farm today (Asia/Kolkata).

## UI reference

Admin: **Settings → Test data and views** (`/settings/test-data`) — login table, demo animal list, workflow map, and live **view format gallery** (tiles, tables, statuses, forms).

## View format checklist

- KPI: `.surface-card` + serif value + Lucide icon
- Modules: discovery grid in `ModuleDiscoveryGrid`
- Lists: `.table-scroll` + `thead` on `#F4F7F8`
- Status: `displayLabel()` from API enums
- Forms: `.form-label` + `.form-control`
- Long forms: `CollapsibleSection`
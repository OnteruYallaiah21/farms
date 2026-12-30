# Sri Renuka Dairy — DFMS

Farm management platform for Sri Renuka Dairy Farms: animals, milk & feed, purchases, finance, and supervisor daily work. Monorepo:

| Package | Stack | Role |
|---------|--------|------|
| [`sri-renuka-dairy-api`](sri-renuka-dairy-api/) | Go, PostgreSQL, SeaweedFS (S3) | REST API (Docker **8081**) |
| [`sri-renuka-dairy-web`](sri-renuka-dairy-web/) | Next.js | Web UI (local **3000**) |

**GitHub:** clone this repo, install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and [Node.js 20+](https://nodejs.org/), then:

```bash
make dev
```

Open **http://127.0.0.1:3000** — Docker starts Postgres, object storage, and the API automatically.

---

## Documentation

| Doc | Use when |
|-----|----------|
| [**docs/RUNBOOK.md**](docs/RUNBOOK.md) | Day-to-day: `make dev`, stop, tunnels, troubleshooting |
| [**docs/ARCHIVE.md**](docs/ARCHIVE.md) | Snapshot / restore local data |
| [**docs/test-data-and-views.md**](docs/test-data-and-views.md) | Demo accounts, seed options, UI tour |
| [**scripts/FRIEND-DEMO.md**](scripts/FRIEND-DEMO.md) | Share your laptop via Dev Tunnels |
| [**AGENTS.md**](AGENTS.md) | Engineering standards (API details in [`sri-renuka-dairy-api/AGENTS.md`](sri-renuka-dairy-api/AGENTS.md)) |

---

## Sign-in (after migrate + seed)

| Role | Email | Password |
|------|--------|----------|
| **Admin** | `support@rdairyfarms.com` | `Welcome@8` |
| **Supervisor** | `operator@sri-renuka.local` | `Operator123!` |

Default seed creates **users and farm only** (no bulk demo history). For sample animals and 90-day data:

```bash
make seed-demo
```

To wipe operational data but keep users (dev):

```bash
make purge-demo-data
```

---

## Makefile (repo root)

| Command | Purpose |
|---------|---------|
| **`make dev`** | Docker stack + Next.js on **:3000** |
| `make dev-install` | Full reinstall: migrate, seed, `npm install`, then **:3000** |
| `make bootstrap` | One-time setup without starting the web server |
| `make docker-up` / `make docker-down` | Start / stop API + DB containers |
| `make docker-migrate` / `make docker-seed` | Migrations or seed only |
| `make seed-demo` | Load demo animals and history |
| `make purge-demo-data` | Clear farm operational tables (keeps users) |
| `make archive-snapshot` | Save `archives/*.tar.gz` (DB + uploads + manifest) |
| `make archive-restore` | Restore from archive (see [ARCHIVE.md](docs/ARCHIVE.md)) |
| `make devtunnel-login` | Once per machine (Microsoft Dev Tunnels) |
| `make devtunnels` | Public HTTPS link to your **:3000** app |
| `make verify` | API integration + web unit tests |
| `make clean` | Remove `.next` and API build artifacts (not DB data) |

---

## Data backup

- **Admin UI:** **Users and settings → Data archive → Download archive** (SQL snapshot + manifest; admin only, logged in audit).
- **Full snapshot (includes receipt/photo uploads):** `make archive-snapshot` → files under `archives/` (gitignored).

---

## Repository layout

```text
DFMS/
├── sri-renuka-dairy-api/     # API, compose, migrations, seeds
├── sri-renuka-dairy-web/     # Next.js app
├── scripts/                  # dev-local.sh, bootstrap, Dev Tunnels
├── docs/                     # RUNBOOK, ARCHIVE, test data
├── archives/                 # local snapshots (created by make archive-snapshot)
└── Makefile                  # dev, docker, archive, tunnels
```

---

## Manual setup (two terminals)

Use this if you prefer not to run `make dev`, or when debugging API vs web separately.

### Terminal 1 — API + database

```bash
cd sri-renuka-dairy-api
mkdir -p tmp/jwt
openssl genrsa -out tmp/jwt/private.pem 2048
openssl rsa -in tmp/jwt/private.pem -pubout -out tmp/jwt/public.pem
docker compose up -d --build
docker compose exec api /app/migrate up
docker compose --profile seed run --rm seed
docker compose restart api
```

Check API: `curl -s http://127.0.0.1:8081/health/ready`

### Terminal 2 — Web UI

```bash
cd sri-renuka-dairy-web
cp .env.example .env.local   # API_BASE_URL=http://127.0.0.1:8081
npm install
npm run dev
```

Or from repo root: `make web-dev`.

---

## Ports

| Service | URL / connection |
|---------|------------------|
| **Web UI** | http://127.0.0.1:3000 |
| API | http://127.0.0.1:8081 ([/docs](http://127.0.0.1:8081/docs)) |
| Postgres (from host) | `127.0.0.1:5434`, user `dfms`, password `dfms-local`, db `dairy_management` |
| SeaweedFS filer (dev) | http://127.0.0.1:8888 |
| S3 API (uploads) | http://127.0.0.1:8333, bucket `renuka-uploads` |

Docker containers: `sri-renuka-dairy-postgres`, `sri-renuka-dairy-seaweedfs`, `sri-renuka-dairy-api` (image `renuka-dairy-api:latest`). Compose file: `sri-renuka-dairy-api/compose.yaml`.

Volumes: `sri-renuka-dairy-postgres-data` (SQL), `sri-renuka-dairy-seaweed-data` (images and receipts).

---

## Versions (pinned in repo)

| Component | Version |
|-----------|---------|
| Go | **1.27.5** |
| PostgreSQL (Docker) | **16.10-alpine** |
| Node.js | **20+** |
| Next.js / React | **16.5.3** / **19.3.1** |

After `git pull`, run **`make docker-migrate`** (or `docker compose exec api /app/migrate up`) before relying on login.

---

## Troubleshooting

| Problem | What to try |
|---------|-------------|
| Login **401** | `make docker-seed` or `make dev-install`; sign in with **email** + password above |
| UI cannot reach API | `sri-renuka-dairy-web/.env.local` → `API_BASE_URL=http://127.0.0.1:8081`; API healthy on **8081** |
| Port **3000** busy | `WEB_PORT=3001 make dev` (or stop the other process) |
| API container unhealthy | JWT keys in `sri-renuka-dairy-api/tmp/jwt/`; `docker compose logs api` |
| New migrations after pull | `make docker-migrate`, rebuild API if needed: `cd sri-renuka-dairy-api && docker compose up -d --build` |

More: [**docs/RUNBOOK.md**](docs/RUNBOOK.md).

---

## Share with a friend (optional)

1. Keep `make dev` running.
2. Once: `make devtunnel-login`
3. Second terminal: `make devtunnels` — send the printed `https://….devtunnels.ms/` URL.

See [**scripts/FRIEND-DEMO.md**](scripts/FRIEND-DEMO.md).

---

## Tests

```bash
make verify
# or separately:
cd sri-renuka-dairy-api && go test ./internal/... ./tests/integration/... ./tests/e2e/...
cd sri-renuka-dairy-web && npm test -- --run
```

---

## Native API (without Docker)

For Postgres on host port **5433** (API defaults):

```bash
cd sri-renuka-dairy-api
make setup && make migrate-up && make seed && make run
```

See package READMEs: [`sri-renuka-dairy-api/README.md`](sri-renuka-dairy-api/README.md), [`sri-renuka-dairy-web/README.md`](sri-renuka-dairy-web/README.md).
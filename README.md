# Sri Renuka Dairy — DFMS (run locally with Docker)

Farm management platform: **Go API** + **PostgreSQL** (Docker) + **Next.js web** (on your machine).

Give this guide to anyone setting up on their own laptop with **Docker Desktop**.

**Single runbook (all services + port 3000):** [docs/RUNBOOK.md](docs/RUNBOOK.md)

**One command from repo root:**

```bash
make dev
```

Opens **http://127.0.0.1:3000** (Docker API/DB start automatically). First run installs deps and seeds users.

### Copy-paste setup (friend checklist)

```bash
# 1) API + database
cd sri-renuka-dairy-api
mkdir -p tmp/jwt
openssl genrsa -out tmp/jwt/private.pem 2048
openssl rsa -in tmp/jwt/private.pem -pubout -out tmp/jwt/public.pem
docker compose up -d --build
docker compose exec api /app/migrate up
docker compose --profile seed run --rm seed
docker compose restart api

# Confirm admin account exists (should print 1 row)
docker compose exec postgres psql -U dfms -d dairy_management -c \
  "SELECT username, email FROM users WHERE email = 'support@rdairyfarms.com';"

# Optional: test API login before opening the web UI
curl -s -X POST http://127.0.0.1:8081/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"support@rdairyfarms.com","password":"Welcome@8"}'

# 2) Web UI (new terminal — not the DFMS repo root)
cd ../sri-renuka-dairy-web
cp .env.example .env.local
npm install
npm run dev
# open http://127.0.0.1:3000 — sign in as supervisor or admin (table below)
```

---

## What you need installed

| Tool | Why |
|------|-----|
| [Docker Desktop](https://www.docker.com/products/docker-desktop/) | Runs PostgreSQL + API containers |
| [Node.js 20+](https://nodejs.org/) | Runs the web UI (`npm run dev`) |
| **Optional:** [Go 1.27+](https://go.dev/dl/) | Only for `make seed` the easy way (demo users & data) |
| **Optional:** `psql` (PostgreSQL client) | Alternative seed path if you use Go on the host |

---

## Repository layout

```text
DFMS/
├── sri-renuka-dairy-api/    # API + docker compose (postgres + api)
├── sri-renuka-dairy-web/    # Next.js UI
├── docs/                    # Test accounts, demo data notes
└── README.md                # This file
```

---

## Quick start (Docker API + database)

All commands below assume you cloned the repo and are in the **API** folder:

```bash
cd sri-renuka-dairy-api
```

### 1. Create JWT keys (required once per machine)

The API container mounts these files for login tokens:

```bash
mkdir -p tmp/jwt
openssl genrsa -out tmp/jwt/private.pem 2048
openssl rsa -in tmp/jwt/private.pem -pubout -out tmp/jwt/public.pem
```

*(Or run `make setup` if you have Make + OpenSSL; it also creates keys.)*

### 2. Build and start Docker containers

```bash
docker compose up -d --build
```

Wait until both services are healthy:

```bash
docker compose ps
```

You should see **`sri-renuka-dairy-postgres`**, **`sri-renuka-dairy-seaweedfs`**, and **`sri-renuka-dairy-api`** running.

### 3. Apply database migrations (required before login)

Creates all tables (users, animals, milk, bills, sales, etc.). **Do this on every fresh database and after `git pull` when migrations changed.**

```bash
docker compose exec api /app/migrate up
```

Check migration version (optional; expect **25** or higher):

```bash
docker compose exec api /app/migrate version
```

### 4. Load demo users, admin account, and sample farm data (seed)

**Without seed**, the database has **no admin user** and the web login returns **401 Invalid credentials**.

Seed creates:

- **Admin** `support@rdairyfarms.com` / `Welcome@8`
- **Supervisor** `operator@sri-renuka.local` / `Operator123!`
- Demo animals, milk/feed history, pending bills, herd reports (see [docs/test-data-and-views.md](docs/test-data-and-views.md))

**Option A — Docker seed container (recommended):**

```bash
docker compose --profile seed run --rm seed
```

The seed image uses `DB_HOST=postgres` inside Compose. Host `.env` (port `5433`) does **not** override Docker DB settings.

**Option B — From your Mac against Docker Postgres (port 5434):**

```bash
DB_HOST=127.0.0.1 DB_PORT=5434 DB_PASSWORD=dfms-local DB_USER=dfms DB_NAME=dairy_management ./scripts/seed.sh
```

Or:

```bash
DB_HOST=127.0.0.1 DB_PORT=5434 DB_PASSWORD=dfms-local DB_USER=dfms DB_NAME=dairy_management make seed
```

Restart the API container after seeding (safe habit):

```bash
docker compose restart api
```

**Verify admin record and login:**

```bash
docker compose exec postgres psql -U dfms -d dairy_management -c \
  "SELECT username, email FROM users;"

curl -s -X POST http://127.0.0.1:8081/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"support@rdairyfarms.com","password":"Welcome@8"}'
```

You want `"success":true` in the JSON response.

### 5. Verify the API

```bash
curl -s http://127.0.0.1:8081/health/live
curl -s http://127.0.0.1:8081/health/ready
```

Open in a browser:

- API docs: [http://127.0.0.1:8081/docs](http://127.0.0.1:8081/docs)
- OpenAPI: [http://127.0.0.1:8081/docs/openapi.yaml](http://127.0.0.1:8081/docs/openapi.yaml)

---

## Start the web app (not in Docker yet)

In a **second terminal** (run from **`sri-renuka-dairy-web`**, not the repo root — there is no `package.json` in `DFMS/`):

```bash
cd sri-renuka-dairy-web
cp .env.example .env.local
npm install
npm run dev
```

From the repo root you can instead run: `make web-dev`

Open [http://127.0.0.1:3000](http://127.0.0.1:3000).

`.env.local` should point at the API:

```env
API_BASE_URL=http://127.0.0.1:8081
```

---

## Pinned versions (repo)

| Component | Version |
|-----------|---------|
| Go | **1.27.5** (`go.work`, API module) |
| PostgreSQL (Docker) | **16.10-alpine** |
| Node.js | **20+** |
| Next.js / React | **16.5.3** / **19.3.1** |

After `git pull`, always run **`docker compose exec api /app/migrate up`** (or `make migrate` from the repo root on native Postgres) before seeding.

## Demo sign-in (only works after migrate + seed)

| Role | Email | Password |
|------|--------|----------|
| **Admin** | `support@rdairyfarms.com` | `Welcome@8` |
| **Supervisor** | `operator@sri-renuka.local` | `Operator123!` |

More detail: [docs/test-data-and-views.md](docs/test-data-and-views.md).

**Supervisor home tasks:** Feeding, Milk collection, Milk selling, Incident reports, Purchase form.

---

## Docker images and containers

| Name | Image | Host port | Purpose |
|------|--------|-----------|---------|
| `sri-renuka-dairy-postgres` | `postgres:16.10-alpine` (pulled) | **5434** → 5432 | Database `dairy_management` |
| `sri-renuka-dairy-seaweedfs` | `chrislusf/seaweedfs:3.85` | **8888** (filer UI), **8333** (S3), **9333** (cluster) | Object storage for images |
| `sri-renuka-dairy-api` | `renuka-dairy-api:latest` (built from `deployments/docker/Dockerfile`) | **8081** | REST API |

Compose project name: **`sri-renuka-dairy`** (`compose.yaml` top-level `name:`).

Compose file: `sri-renuka-dairy-api/compose.yaml`.

Persistent data (Docker volumes):

- `sri-renuka-dairy-postgres-data` — SQL
- `sri-renuka-dairy-seaweed-data` — uploaded photos (herd reports, bill receipts)

### Image storage (SeaweedFS)

Supervisor **incident report photos** and **purchase receipt uploads** are stored in **SeaweedFS** (S3 API), not on the API container disk.

- Bucket: `renuka-uploads` (created automatically on first upload)
- Postgres still holds metadata (`image_key`, `storage_key`, size, content-type)
- Docker API env (in `compose.yaml`): `STORAGE_PROVIDER=s3`, endpoint `http://seaweedfs:8333`
- Dev credentials: `deployments/docker/seaweed-s3.json` (`renuka_access` / `renuka_secret`)

**Browse uploads in the browser (dev):** after `docker compose up -d`, open [http://127.0.0.1:8888](http://127.0.0.1:8888) for the SeaweedFS **filer** UI. S3 objects from the app usually appear under **`/buckets/renuka-uploads/`** (e.g. `herd-reports/…`, `bill-receipts/…`). Cluster JSON only: [http://127.0.0.1:9333/cluster/status](http://127.0.0.1:9333/cluster/status).

**Native API** with Docker Seaweed only:

```bash
export STORAGE_PROVIDER=s3
export S3_ENDPOINT=http://127.0.0.1:8333
export S3_BUCKET=renuka-uploads
export S3_ACCESS_KEY_ID=renuka_access
export S3_SECRET_ACCESS_KEY=renuka_secret
make run
```

**Local disk only** (no Seaweed): `STORAGE_PROVIDER=local` and `STORAGE_LOCAL_PATH=tmp/uploads`.

---

## Docker Desktop images (this repo vs old stacks)

| Image name | Keep? | Notes |
|------------|-------|--------|
| **`renuka-dairy-api:latest`** | Yes | Current DFMS API (from `make docker-up` / `compose.yaml`) |
| `postgres:16.10-alpine` | Yes | Pulled DB image used by compose |
| `chrislusf/seaweedfs:3.85` | Yes | Object storage for uploads |
| `golang:1.27.5-alpine` | Optional | Only for one-shot `seed` profile |
| `renukafarms-api` / `renukafarms-web` | Optional | **Older Renuka project** (~3 months) — safe to delete if you no longer run that stack |
| `siridhara-api` / `siridhara-web` | Optional | Different app — delete if unused |
| `r-farms-api` | Remove | Superseded by `renuka-dairy-api:latest` |
| `sri-renuka-dairy-api:local` | Remove | Old tag — rebuild pulls `renuka-dairy-api:latest` |
| `sri-renuka-dairy-api-api` | Remove | Accidental duplicate name from compose auto-tagging |
| `ksheera-*` / `busybox` placeholders | Optional | Unrelated registry placeholders — prune if unused |
| `pgvector/pgvector`, `keycloak`, `aws-cli` | Optional | Not part of this compose file |

Rebuild the canonical API image after pulling:

```bash
cd sri-renuka-dairy-api
docker compose build --no-cache api
```

Prune **dangling** layers only (safe):

```bash
docker image prune
```

Remove specific obsolete tags (only if no container uses them):

```bash
docker rmi r-farms-api:latest sri-renuka-dairy-api:local sri-renuka-dairy-api-api:latest 2>/dev/null || true
```

There is **no `renuka-dairy-web` image** in this repo yet; the Next.js app runs via `npm run dev` in `sri-renuka-dairy-web/`.

---

## Everyday Docker commands

```bash
cd sri-renuka-dairy-api

# Start (background)
docker compose up -d

# Rebuild API after code changes
docker compose up -d --build

# Follow logs
docker compose logs -f api
docker compose logs -f postgres

# Stop containers (keep database volume)
docker compose down

# Stop and DELETE all database data
docker compose down -v

# Shell into Postgres
docker compose exec postgres psql -U dfms -d dairy_management
```

After pulling new code, run migrations (and re-seed if the database was wiped):

```bash
cd sri-renuka-dairy-api
docker compose up -d --build
docker compose exec api /app/migrate up
# If login fails with 401, run seed again:
docker compose --profile seed run --rm seed
docker compose restart api
```

---

## Ports summary

| Service | URL / port |
|---------|------------|
| Web UI | http://127.0.0.1:3000 |
| API | http://127.0.0.1:8081 |
| Postgres (from host tools) | `127.0.0.1:5434`, user `dfms`, password `dfms-local`, db `dairy_management` |

---

## Troubleshooting

**`sri-renuka-dairy-api` exits or unhealthy**

- Confirm JWT files exist: `ls tmp/jwt/private.pem tmp/jwt/public.pem`
- Check logs: `docker compose logs api`
- Ensure migrations ran: `docker compose exec api /app/migrate up`

**Web login returns 401 (Invalid username or password)**

- Migrations + seed must both succeed. Check users:  
  `docker compose exec postgres psql -U dfms -d dairy_management -c "SELECT COUNT(*) FROM users;"`
- If count is **0**, run seed (step 4 above), then `docker compose restart api`.
- Use **email** on the web form: `support@rdairyfarms.com` / `Welcome@8` (admin).

**Web shows network errors or `npm run dev` fails with missing `package.json`**

- Run the UI from `sri-renuka-dairy-web` (or `make web-dev` from repo root).
- API ready: `curl http://127.0.0.1:8081/health/ready`
- `sri-renuka-dairy-web/.env.local` has `API_BASE_URL=http://127.0.0.1:8081`

**Permission denied on milk selling / 403 on new features**

- Run latest migrations: `docker compose exec api /app/migrate up` (includes sales permissions)

**Port already in use**

- Change host ports in `compose.yaml` (e.g. `8082:8081`) and update `API_BASE_URL` in the web `.env.local`.

---

## Development without Docker (optional)

If you prefer native Postgres on port **5433** (project default):

```bash
cd sri-renuka-dairy-api
make setup
make migrate-up
make seed
make run
```

See [sri-renuka-dairy-api/README.md](sri-renuka-dairy-api/README.md) and [sri-renuka-dairy-web/README.md](sri-renuka-dairy-web/README.md).

---

## Tests before production

```bash
cd sri-renuka-dairy-api
go test ./internal/... ./tests/integration/... ./tests/e2e/...

cd sri-renuka-dairy-web
npm test -- --run
```

Engineering standards: [AGENTS.md](AGENTS.md).
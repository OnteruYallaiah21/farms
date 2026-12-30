# Sri Renuka Dairy — DFMS (run locally with Docker)

Farm management platform: **Go API** + **PostgreSQL** (Docker) + **Next.js web** (on your machine).

Give this guide to anyone setting up on their own laptop with **Docker Desktop**.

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

# 2) Web UI (new terminal)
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

You should see **`dairy-postgres`** and **`dairy-api`** running.

### 3. Apply database migrations (required after first start)

```bash
docker compose exec api /app/migrate up
```

Check migration version (optional):

```bash
docker compose exec api /app/migrate version
```

### 4. Load demo users and sample farm data (seed)

**Option A — Docker only (recommended for your friend):**

```bash
docker compose --profile seed run --rm seed
```

**Option B — Go on the laptop:**

```bash
DB_HOST=127.0.0.1 DB_PORT=5434 DB_PASSWORD=dfms-local DB_USER=dfms DB_NAME=dairy_management make seed
```

Restart the API container after seeding (safe habit):

```bash
docker compose restart api
```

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

In a **second terminal**:

```bash
cd sri-renuka-dairy-web
cp .env.example .env.local
npm install
npm run dev
```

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

After `git pull`, always run **`docker compose exec api /app/migrate up`** (or `make migrate` on native Postgres) before seeding.

## Demo sign-in (after seed)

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
| `dairy-postgres` | `postgres:16.10-alpine` (pulled) | **5434** → 5432 | Database `dairy_management` |
| `dairy-api` | Built from `deployments/docker/Dockerfile` | **8081** | REST API |

Compose file: `sri-renuka-dairy-api/compose.yaml`.

Persistent data: Docker volume `dairy-postgres-data` (survives `docker compose down`).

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

After pulling new code, run migrations again:

```bash
docker compose up -d --build
docker compose exec api /app/migrate up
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

**`dairy-api` exits or unhealthy**

- Confirm JWT files exist: `ls tmp/jwt/private.pem tmp/jwt/public.pem`
- Check logs: `docker compose logs api`
- Ensure migrations ran: `docker compose exec api /app/migrate up`

**Web shows login errors / network errors**

- API ready: `curl http://127.0.0.1:8081/health/ready`
- `sri-renuka-dairy-web/.env.local` has `API_BASE_URL=http://127.0.0.1:8081`
- Restart web: `npm run dev`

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
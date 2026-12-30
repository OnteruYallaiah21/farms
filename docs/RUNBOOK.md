# Sri Renuka DFMS — single local runbook (port **3000**)

Everything runs on your machine. **You only open the website on port 3000.**  
The API and database run in Docker on **8081** / **5434** (automatic; no separate browser tab).

---

## Prerequisites (once per laptop)

1. [Docker Desktop](https://www.docker.com/products/docker-desktop/) — **running**
2. [Node.js 20+](https://nodejs.org/)
3. Clone the repo:

```bash
cd /path/to/DFMS
```

---

## One command — start all services + port 3000

From **repo root**:

```bash
make dev
```

This script (`scripts/dev-local.sh`):

| Step | What |
|------|------|
| 1 | API JWT keys + `.env` (if needed) |
| 2 | **Docker:** Postgres, SeaweedFS, API (`docker compose up -d --build`) |
| 3 | **First time only:** migrations + seed users + `npm install` |
| 4 | **Next.js on port 3000** (foreground — leave terminal open) |

### URLs (use **3000** only)

| Page | URL |
|------|-----|
| **Home** | http://127.0.0.1:3000 |
| **Sign in** | http://127.0.0.1:3000/login |
| Dashboard (after login) | http://127.0.0.1:3000/dashboard |

### Logins (after seed)

| Role | Email | Password |
|------|--------|----------|
| Admin | `support@rdairyfarms.com` | `Welcome@8` |
| Supervisor | `operator@sri-renuka.local` | `Operator123!` |

---

## Force full reinstall

```bash
make dev-install
```

Same as `make dev --install`: migrations, seed, `npm install`, then port **3000**.

---

## Stop

| Action | Command |
|--------|---------|
| Stop web (port 3000) | `Ctrl+C` in the `make dev` terminal |
| Stop Docker stack | `make docker-down` |
| Clean build cache | `make clean` |

---

## Share with a friend (optional)

1. Keep `make dev` running (port **3000**).
2. Once: `make devtunnel-login`
3. **Second terminal:** `make devtunnels` — send the printed `https://….devtunnels.ms/` link.

Details: [scripts/FRIEND-DEMO.md](../scripts/FRIEND-DEMO.md)

---

## Optional data

```bash
make seed-demo          # demo animals + 90-day history
make purge-demo-data    # wipe operational data; keep users (needs DB env on host)
```

---

## Local storage and archive snapshot

All application data is stored **locally** (Docker volumes on your Mac). To save a **full snapshot file** (database + manifest + uploads):

```bash
make archive-snapshot
```

File: `archives/sri-renuka-dairy_<timestamp>.tar.gz` — copy it to USB/NAS as your archive.

Restore (replaces DB): `CONFIRM_RESTORE=yes make archive-restore ARCHIVE=archives/….tar.gz`

Details: [ARCHIVE.md](ARCHIVE.md)

---

## Troubleshooting

| Problem | Fix |
|---------|-----|
| Login fails | `make dev-install` or `make docker-seed` |
| Port **3000** in use | Stop other app or `WEB_PORT=3001 make dev` |
| API errors in UI | Check `sri-renuka-dairy-web/.env.local` has `API_BASE_URL=http://127.0.0.1:8081` |
| After `git pull` with new SQL | `make docker-migrate` then restart `make dev` |

---

## Makefile quick reference

| Target | Purpose |
|--------|---------|
| **`make dev`** | **Start Docker + web on :3000** |
| `make dev-install` | Full bootstrap + :3000 |
| `make docker-down` | Stop containers |
| `make devtunnels` | Public URL to port 3000 |
| `make verify` | Run tests |

Backend-only health check (optional): http://127.0.0.1:8081/health/ready
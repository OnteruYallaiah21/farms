# Sri Renuka Dairy Management API

Modular monolith REST API for Sri Renuka Dairy operations.

## Layout

This project lives in `sri-renuka-dairy-api/` and follows the structure in `AGENTS.md`.

## Local setup

**Docker (easiest for a new machine):** see the root [../README.md](../README.md) — `docker compose up`, migrate, and seed. Compose includes **SeaweedFS** for supervisor/admin image uploads (S3-compatible).

**Native Go + Postgres:**

```bash
cd sri-renuka-dairy-api
make setup
make migrate-up
make seed
make run
```

The local API listens on `http://127.0.0.1:8081`.

Health checks:

- `GET /health/live`
- `GET /health/ready`

API documentation:

- Interactive docs: `http://127.0.0.1:8081/docs`
- OpenAPI spec: `http://127.0.0.1:8081/docs/openapi.yaml`
- Designed API catalog: `http://127.0.0.1:8081/docs/api-catalog.md`

## Useful commands

```bash
make fmt
make vet
make test
make test-race
make build
make migrate-up
make migrate-down
make seed
```

# Deployment

Build the API image with:

```bash
make docker-build
```

Local Compose starts PostgreSQL and the API:

```bash
make docker-up
```

Compose publishes PostgreSQL on `127.0.0.1:5434` so it does not collide with the existing local cluster on `5433`.

Run migrations once per deployment with `cmd/migrate up`. Do not run destructive production migrations automatically.

The existing Keycloak Compose file in `deployments/local/compose.yaml` remains available for the current frontend.

# API guidelines

Business endpoints use `/api/v1/`.

Successful responses:

```json
{
  "success": true,
  "message": "Login successful",
  "data": {},
  "request_id": "..."
}
```

Error responses:

```json
{
  "success": false,
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "Invalid username or password"
  },
  "request_id": "..."
}
```

List endpoints are paginated. Default page size is 20 and the maximum is 100.

Interactive API documentation is served at `/docs`, where each endpoint can be inspected and tested. The OpenAPI specification is served at `/docs/openapi.yaml`. Source files live in `api/openapi/` and `docs/`.

The full designed catalog is in `docs/api-catalog.md`.

Live Phase 1 endpoints:

- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`
- `GET /api/v1/farms`
- `GET /api/v1/farms/{id}`
- `POST /api/v1/farms`
- `PATCH /api/v1/farms/{id}`
- `GET /api/v1/users`
- `GET /api/v1/users/{id}`
- `POST /api/v1/users`
- `PATCH /api/v1/users/{id}`
- `GET /api/v1/roles`
- `GET /api/v1/permissions`
- `GET /api/v1/audit-logs`
- `GET /api/v1/sheds`
- `GET /api/v1/animals`
- `POST /api/v1/animals`
- `GET /api/v1/animals/{id}`
- `GET /api/v1/animals/{id}/purchase`
- `GET /api/v1/reports/overview`
- `GET /api/v1/financial-entries`
- `POST /api/v1/financial-entries`
- `GET /api/v1/bills`
- `POST /api/v1/bills`
- `GET /api/v1/bills/{id}`
- `POST /api/v1/bills/{id}/decisions`
- `GET /api/v1/animal-change-requests`
- `POST /api/v1/animal-change-requests`
- `GET /api/v1/animal-change-requests/{id}`
- `POST /api/v1/animal-change-requests/{id}/decisions`
- `GET /api/v1/milk-entries`
- `POST /api/v1/milk-entries/starts`
- `POST /api/v1/milk-entries`
- `GET /api/v1/feed-entries`
- `POST /api/v1/feed-entries`

`POST /api/v1/animals`, `POST /api/v1/financial-entries`, `POST /api/v1/bills`, `POST /api/v1/bills/{id}/decisions`, `POST /api/v1/animal-change-requests`, `POST /api/v1/animal-change-requests/{id}/decisions`, `POST /api/v1/milk-entries/starts`, `POST /api/v1/milk-entries`, and `POST /api/v1/feed-entries` require `Idempotency-Key`. Repeating the same key and payload returns the saved response. The same key with a different payload returns `409`.

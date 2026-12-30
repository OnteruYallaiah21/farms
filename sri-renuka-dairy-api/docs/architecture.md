# Architecture

The backend is a modular monolith.

HTTP requests pass through middleware, handlers, services, repositories, and PostgreSQL.

Live Phase 1 modules:

- `auth`
- `users`
- `roles`
- `farms`
- `audit`

Designed modules from the product playbook:

- `herd` — animals, sheds, birth, and exit
- `care` — observations, breeding, treatment, and milk holds
- `tasks` — shifts, assignments, and submitted work
- `milk` — sessions, quality tests, batches, and movements
- `stock` — feed lots, issues, water logs, and counts
- `sales` — buyers, daily sales, invoices, and receipts
- `finance` — operating bills, payments, and partner movements
- `review` — approvals, corrections, and audit
- `reports` — shift, day close, and overview

Business modules own their handlers, services, and persistence. Shared infrastructure lives in `internal/platform`. Application startup lives in `internal/app`.

The new Next.js app in `sri-renuka-dairy-web` talks to this API through a BFF. Designed routes are listed in `docs/api-catalog.md`.

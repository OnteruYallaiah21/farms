# API catalog

This is the designed HTTP catalog for Sri Renuka Dairy. It follows `docs/Sri-Renuka-Product-Design.html` and the `/api/v1` rules in `AGENTS.md`.

Phase 1 auth, farm, user, role, and audit routes are live. Every other route in this catalog is designed and ready for implementation. The interactive explorer at `/docs` lists the full catalog.

## Conventions

- All business routes start with `/api/v1`.
- JSON envelopes include `success`, `request_id`, and either `data` or `error`.
- Farm identity comes from the authenticated membership. Clients do not send a trusted `farm_id`.
- Resource identifiers are UUIDs.
- Money is a decimal string in ₹ with two places. Quantities are decimal strings with three places.
- Lists are paginated. Default page size is 20 and the maximum is 100.
- Mutating daily and financial posts require `Idempotency-Key`. Repeating the same key and payload returns the saved response. The same key with a different payload returns `409`.
- Versioned edits and decisions require `expected_version` or `version`. A stale write returns `409`.
- File uploads use `multipart/form-data`. Downloads check farm, role, and linked record on every request.
- Private animal acquisition fields never appear on operational animal, bill, search, report, notification, or export payloads.

## Product design mapping

The product playbook named session routes. This API keeps the live JWT routes.

| Product route | Designed route |
|---|---|
| `POST /sessions` | `POST /api/v1/auth/login` |
| `GET /me` | `GET /api/v1/auth/me` |
| `DELETE /sessions/current` | `POST /api/v1/auth/logout` |
| `POST /memberships` | `POST /api/v1/users` |
| `PATCH /memberships/{id}` | `PATCH /api/v1/users/{id}` |
| `GET /audit-events` | `GET /api/v1/audit-logs` |

## Status codes

| Code | Use |
|---|---|
| 200 | Read, update, or decision completed |
| 201 | Record created |
| 401 | Sign-in required |
| 403 | Role, farm, assignment, or private-field denial |
| 404 | Resource not found in the current farm |
| 409 | Conflict, duplicate key, stale version, or closed date |
| 422 | Field validation failed, including blank bill comments or missing proof |

## Live Phase 1 routes

| Method | Route | Role | Result |
|---|---|---|---|
| POST | `/api/v1/auth/login` | All | Sign in and issue tokens |
| POST | `/api/v1/auth/refresh` | All | Rotate refresh token |
| POST | `/api/v1/auth/logout` | All | Revoke refresh token |
| GET | `/api/v1/auth/me` | All | Current user, farm, role, and permissions |
| GET | `/api/v1/farms` | All | Farms the user can access |
| GET | `/api/v1/farms/{id}` | All | Farm detail |
| POST | `/api/v1/farms` | ADMIN | Create farm |
| PATCH | `/api/v1/farms/{id}` | ADMIN | Update farm |
| GET | `/api/v1/users` | ADMIN | Farm users |
| GET | `/api/v1/users/{id}` | ADMIN | User detail |
| POST | `/api/v1/users` | ADMIN | Invite user and assign role |
| PATCH | `/api/v1/users/{id}` | ADMIN | Suspend user or change role |
| GET | `/api/v1/roles` | ADMIN | Role catalog |
| GET | `/api/v1/permissions` | ADMIN | Permission catalog |
| GET | `/api/v1/audit-logs` | ADMIN | Trace actor, record, and revisions |

## Designed P0 routes

| Method | Route | Role | Result |
|---|---|---|---|
| GET | `/api/v1/sheds` | All | List sheds and pens |
| POST | `/api/v1/sheds` | ADMIN | Create shed or pen |
| GET | `/api/v1/animals` | All | Safe animal list. Workers see assigned animals only |
| POST | `/api/v1/animals` | ADMIN | Register animal. Purchased origin creates a private purchase in the same transaction |
| GET | `/api/v1/animals/{id}` | All | Permitted details and timeline. No purchase price |
| PATCH | `/api/v1/animals/{id}` | ADMIN | Update master fields with reason and expected version |
| GET | `/api/v1/animals/{id}/purchase` | ADMIN | Private cost, seller, payments, and proof |
| PATCH | `/api/v1/animals/{id}/purchase` | ADMIN | Versioned correction with reason and adjustment for posted amounts |
| POST | `/api/v1/animals/{id}/purchase-files` | ADMIN | Upload protected acquisition evidence |
| GET | `/api/v1/animals/{id}/purchase-files/{file_id}` | ADMIN | Download private acquisition evidence |
| POST | `/api/v1/animals/{id}/purchase-payments` | ADMIN | Record private acquisition payment |
| POST | `/api/v1/shifts` | OPERATOR | Create dated shift and assignments |
| GET | `/api/v1/shifts` | OPERATOR, ADMIN | List shifts |
| GET | `/api/v1/shifts/{id}` | OPERATOR, ADMIN | Shift detail and assignment progress |
| GET | `/api/v1/tasks` | All | Scoped due tasks or shift review queue |
| POST | `/api/v1/tasks/{id}/entries` | OPERATOR, WORKER | Save assigned daily draft for a form type |
| PATCH | `/api/v1/entries/{id}` | OPERATOR, WORKER | Original author revises draft or returned entry |
| POST | `/api/v1/entries/{id}/submit` | OPERATOR, WORKER | Lock revision and select a different reviewer |
| POST | `/api/v1/milk-entries/starts` | OPERATOR, WORKER | Start buffalo milking. Date and start time are stamped automatically |
| POST | `/api/v1/milk-entries` | OPERATOR, WORKER | Submit buffalo-wise milk litres and fat. Collection time is stamped. Locked after submit |
| GET | `/api/v1/milk-entries` | OPERATOR, ADMIN, WORKER | List started and submitted milk entries in scope |
| POST | `/api/v1/feed-entries` | OPERATOR, WORKER | Submit animal-wise feed type and kilograms. Feeding time is stamped. Locked after submit |
| GET | `/api/v1/feed-entries` | OPERATOR, ADMIN, WORKER | List submitted feeding records in scope |
| POST | `/api/v1/observations` | OPERATOR, WORKER | Temperature, weight, water, or symptoms |
| GET | `/api/v1/observations` | OPERATOR, ADMIN, assigned WORKER | Observation history |
| POST | `/api/v1/feed-events` | OPERATOR, WORKER | Lot, group, offered, leftover, waste, stock issue |
| GET | `/api/v1/feed-events` | OPERATOR, ADMIN, assigned WORKER | Feed history |
| POST | `/api/v1/water-events` | OPERATOR, WORKER | Trough or animal water log and losses |
| GET | `/api/v1/water-events` | OPERATOR, ADMIN, assigned WORKER | Water history |
| GET | `/api/v1/reviews` | OPERATOR, ADMIN | Pending shifts, approvals, and reasons |
| POST | `/api/v1/reviews/{id}/decisions` | OPERATOR, ADMIN | Shift entry review only. Never bills or animal edits |
| POST | `/api/v1/reviews/{id}/return-requests` | OPERATOR, WORKER | Ask for return of own pending item |
| GET | `/api/v1/reports/shift` | OPERATOR, ADMIN | Expected entries, approved totals, held litres |
| POST | `/api/v1/bills` | OPERATOR | Operating draft with lines. Animal acquisition is rejected |
| PATCH | `/api/v1/bills/{id}` | OPERATOR | Edit own draft or returned version |
| POST | `/api/v1/bills/{id}/attachments` | OPERATOR | Store private bill or receipt |
| GET | `/api/v1/bills/{id}/attachments/{file_id}` | ADMIN, submitting OPERATOR | Restricted download |
| POST | `/api/v1/bills/{id}/submit` | OPERATOR | Require receipt, freeze version, queue review |
| GET | `/api/v1/bills` | ADMIN, OPERATOR | Admin queue or own bills |
| GET | `/api/v1/bills/{id}` | ADMIN, submitting OPERATOR | Authorized details, proof links, comments |
| POST | `/api/v1/bills/{id}/decisions` | ADMIN | Approve, return, or reject with nonblank comment |
| POST | `/api/v1/corrections/{id}/decisions` | ADMIN | Approve or reject a daily correction |

## Designed P1 routes

| Method | Route | Role | Result |
|---|---|---|---|
| POST | `/api/v1/settings/versions` | ADMIN | Publish approved limits, rates, and effective date |
| GET | `/api/v1/settings` | ADMIN, OPERATOR | Current approved settings |
| PATCH | `/api/v1/tasks/{id}` | OPERATOR, WORKER | Assign or update permitted fields |
| POST | `/api/v1/animals/{id}/events` | OPERATOR | Operational observations only |
| POST | `/api/v1/health-holds` | OPERATOR, WORKER | Raise milk or movement restriction immediately |
| GET | `/api/v1/health-holds` | OPERATOR, ADMIN | Active and historical holds |
| POST | `/api/v1/health-holds/{id}/release` | OPERATOR | Release with evidence and valid dates |
| POST | `/api/v1/treatments` | OPERATOR | Professional instructions, dose log, restriction |
| GET | `/api/v1/treatments` | OPERATOR, ADMIN | Treatment history |
| POST | `/api/v1/breeding-events` | OPERATOR | Heat, service, pregnancy, or calving |
| POST | `/api/v1/stock-movements` | OPERATOR | Receive, count, or request adjustment |
| GET | `/api/v1/stock` | OPERATOR, ADMIN | Available stock, expiry, and low items |
| POST | `/api/v1/milk-batches` | OPERATOR | Allocate verified entries without double counting |
| GET | `/api/v1/milk-batches` | OPERATOR, ADMIN | Batch balances |
| POST | `/api/v1/quality-tests` | OPERATOR, WORKER | Scope, result, and sample reference |
| POST | `/api/v1/milk-movements` | OPERATOR | Dispatch, calf use, return, hold, or loss |
| POST | `/api/v1/buyers` | OPERATOR | Customer or collection centre |
| GET | `/api/v1/buyers` | OPERATOR, ADMIN | Buyer list |
| POST | `/api/v1/sales` | OPERATOR | Accepted quantity, batch, price version, deductions |
| GET | `/api/v1/sales` | OPERATOR, ADMIN | Daily sales register |
| POST | `/api/v1/receipts` | OPERATOR | Verify cash or UPI and allocate to invoices |
| GET | `/api/v1/balances` | OPERATOR, ADMIN | Buyer and supplier dues |
| POST | `/api/v1/payments` | OPERATOR, ADMIN | Operating payments only |
| POST | `/api/v1/partner-movements` | ADMIN | Contribution, loan, withdrawal, or distribution |
| GET | `/api/v1/partner-statements` | ADMIN | Verified movements and balances |
| POST | `/api/v1/corrections` | All | Daily correction request. No animal master or prices |
| GET | `/api/v1/corrections` | All | Own requests, or queue for Admin |
| GET | `/api/v1/reports/day` | OPERATOR, ADMIN | Milk, stock, receipt, and cash differences |
| POST | `/api/v1/day-closes` | OPERATOR | Recheck balances, lock date, write snapshot |
| GET | `/api/v1/day-closes` | OPERATOR, ADMIN | Close snapshots |
| GET | `/api/v1/reports/overview` | ADMIN | Signed daily and monthly results |
| POST | `/api/v1/animal-change-requests` | OPERATOR | Master correction request for animal details |
| GET | `/api/v1/animal-change-requests` | ADMIN, OPERATOR | Change-request queue |
| GET | `/api/v1/animal-change-requests/{id}` | ADMIN, OPERATOR | Change-request detail |
| POST | `/api/v1/animal-change-requests/{id}/decisions` | ADMIN | Approve or reject a correction. Approval updates the animal master |
| POST | `/api/v1/supply-needs` | WORKER | Quantity request. No prices or purchase rights |
| GET | `/api/v1/supply-needs` | OPERATOR, ADMIN, submitting WORKER | Supply need queue |

## Privacy rules

- Animal purchase price, seller, transport, and acquisition proof are Admin-only.
- Operators may enter prices on ordinary feed, medical, and supply bills.
- Animal acquisition stays out of routine expenses, receipts, searches, reports, notifications, exports, and Operator cash totals.
- A mixed invoice goes privately to the Admin for separation.
- Daily endpoints reject private purchase fields with `422`.
- Animal summary and private purchase use separate response types. Price data is never sent and then hidden in the UI.

## First acceptance examples

### Milk entry

`POST /api/v1/milk-entries`

```json
{
  "task_id": "42000000-0000-0000-0000-000000000001",
  "animal_id": "b0000000-0000-0000-0000-000000000001",
  "session": "AM",
  "quantity": "6.500",
  "unit": "L",
  "occurred_at": "2027-01-01T05:12:00+05:30"
}
```

Header: `Idempotency-Key: shift-420-buf001-am-01`

`201 Created`

```json
{
  "success": true,
  "message": "Milk entry submitted",
  "data": {
    "id": "78100000-0000-0000-0000-000000000001",
    "state": "submitted",
    "review_id": "90100000-0000-0000-0000-000000000001"
  },
  "request_id": "7f3c1a2e-4b90-4d11-9c8a-1e2f3a4b5c6d"
}
```

### Bill decision

`POST /api/v1/bills/{id}/decisions`

```json
{
  "decision": "return",
  "comment": "Please attach the full receipt.",
  "expected_version": 1
}
```

`200 OK`

```json
{
  "success": true,
  "message": "Bill returned",
  "data": {
    "bill_id": "11700000-0000-0000-0000-000000000001",
    "state": "returned",
    "revision": 1
  },
  "request_id": "7f3c1a2e-4b90-4d11-9c8a-1e2f3a4b5c6d"
}
```

A blank comment or missing proof returns `422`. A stale decision returns `409`. An Operator calling an animal write, private price endpoint, or bill decision gets `403`.

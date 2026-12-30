# Dairy Farm Management — Spec alignment

Baseline: [`Dairy_Farm_Management_Full_Requirements_and_Field_Specification.pdf`](requirements/Dairy_Farm_Management_Full_Requirements_and_Field_Specification.pdf) (28 Dec 2026).

Test traceability: [`spec-test-matrix.md`](./spec-test-matrix.md).

## Roles (PDF §1.2, §4)

| PDF role | API code | UI label | Notes |
|----------|----------|----------|--------|
| Admin | `ADMIN` | Admin | Full business, approvals, configuration |
| Supervisor | `OPERATOR` | Supervisor | Primary supervisor login (`operator` seed user) |
| (legacy) | `WORKER` | Supervisor | Same UI as Supervisor; narrower API permissions until removed |

**Product rule:** Only **Admin** and **Supervisor** are shown to users (homepage, sign-in, user management). The `WORKER` role code remains in the API for backward-compatible seeds/tests only.

## Navigation cross-check (PDF §2)

### Admin — PDF §2.1 (10 tabs)

| # | PDF tab | Route | Backend | UI status |
|---|---------|-------|---------|-----------|
| 1 | Dashboard | `/dashboard` | `reports/overview` | **Live** — herd KPIs, milk today, approvals (Admin) |
| 2 | Animal management | `/animals` | `animals` | **Live** — list, 360, register (Admin) |
| 3 | Daily activity | `/daily-activity` | `daily-activities`, milk/feed | **Partial** — unified form + legacy sessions |
| 4 | Health management | `/health` | `herd-reports` | **Placeholder** — Phase 2 |
| 5 | Inventory & purchases | `/inventory` | `bills` | **Partial** — operating bills |
| 6 | Milk sales | `/sales` | — | **Placeholder** — Phase 4 |
| 7 | Customer management | `/customers` | — | **Placeholder** — Phase 4 |
| 8 | Expenses & finance | `/finance` | finance, bills | **Partial** — Admin only |
| 9 | Reports & analytics | `/reports` | `reports` | **Partial** — three-level report hierarchy (PDF §3.11) + dashboard embed; exports planned |
| 10 | Users & settings | `/settings` | `users`, `roles`, `audit` | **Live** — Admin only |

### Supervisor — PDF §2.2 vs current UI

| PDF tab | Spec expectation | Current web sidebar | API access |
|---------|------------------|---------------------|------------|
| Dashboard | Operational KPIs | **Yes** `/dashboard` | `reports/overview` |
| Animal management | View; limited edit | **Yes** `/animals` | `animals.read`, change requests |
| Daily activity | Enter observations | **Yes** `/daily-activity` | `daily-activities`, milk |
| Health … Daily reports (§2.2 items 4–8) | Full operational modules | **Hidden** (Admin placeholders only) | Mostly not implemented |
| Financial analytics | No | **Blocked** `/finance` | `financial-entries` forbidden |

**Product decision:** Supervisor sidebar is limited to three tabs (homepage copy). Seed dummy data and Admin module shells are unchanged. Expanding Supervisor to PDF §2.2 eight-tab navigation is Phase 1–2 follow-up.

## Permission matrix (PDF §4.2) — API enforcement

| Module / action | Admin | Supervisor (`OPERATOR`) | Verified by |
|-----------------|-------|----------------------|-------------|
| Animal register | Yes | No | `spec_rbac_test.go` |
| Purchase read | Yes | No | `animals_test.go` |
| Daily activity create | Yes | Yes | `daily_activities_test.go` |
| Bill submit | No (policy) | Yes | `finance_bills_test.go` |
| Bill approve | Yes | No | `finance_bills_test.go` |
| Financial entries | Yes | No | `finance_bills_test.go` |
| Users / audit | Yes | No | `spec_rbac_test.go` |
| Reports overview | Yes | Yes | `animals_test.go` |
| Legacy `WORKER` reports overview | No | — | `spec_rbac_test.go` (API only) |

## Functional areas — gap summary

| PDF section | Topic | Status |
|-------------|--------|--------|
| §3.1–3.2 | Onboarding fields | DB migration `000015`; forms incomplete |
| §3.3 | Daily activity | Table + API **done**; duplicate guard **done** |
| §3.4–3.5 | Health records & sick dashboard | Phase 2 |
| §3.7 | Inventory / stock | Phase 3 (bills partial) |
| §3.8–3.9 | Sales, customers, reconciliation | Phase 4–5 |
| §5 | Role dashboards | Admin/Operator home cards; not full KPI set |
| §9 | Phases 1–6 | See matrix in prior revision |

## Animal ID (PDF §3.2, Part B)

- Spec example `BUF-001`; implementation uses **`BF-###`** (buffalo) and **`CT-###`** (cattle) with permanent records and locked numbers on correction.

## Related files

| Area | Path |
|------|------|
| Web nav | `sri-renuka-dairy-web/src/lib/navigation/spec-navigation.ts`, `role-workspace.ts` |
| Daily activity API | `sri-renuka-dairy-api/internal/modules/dailyactivity/` |
| Migrations | `000014`–`000016` |
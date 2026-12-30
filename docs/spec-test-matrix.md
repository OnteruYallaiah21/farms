# Spec test matrix

Baseline document: `docs/requirements/Dairy_Farm_Management_Full_Requirements_and_Field_Specification.pdf` (28 Dec 2026).  
Automated tests live under `sri-renuka-dairy-api/tests/integration/` and `sri-renuka-dairy-web/src/lib/navigation/`.

## How to run

```bash
# API unit tests (no database)
cd sri-renuka-dairy-api && go test ./internal/modules/dailyactivity/...

# API integration (requires test DB / harness — same as CI)
cd sri-renuka-dairy-api && make test-integration

# Web navigation / role workspace (Node)
cd sri-renuka-dairy-web && npm test
```

## MVP acceptance criteria (PDF §11) — traceability

| ID | Spec criterion | Status | Automated test |
|----|----------------|--------|----------------|
| RBAC-01 | Admin and Supervisor see different navigation after login | Partial UI | `role-workspace.test.ts`, manual |
| RBAC-02 | Supervisor cannot access financial analytics / user admin | Implemented API | `spec_rbac_test.go` |
| RBAC-03 | Supervisor cannot register animals (Admin only) | Implemented API | `spec_rbac_test.go`, `animals_test.go` |
| RBAC-04 | Supervisor cannot approve purchases | Implemented API | `finance_bills_test.go` |
| RBAC-05 | Purchase price hidden from Supervisor | Implemented API | `animals_test.go` |
| AN-01 | Permanent Animal ID (BF-/CT- series) | Implemented | `animals_test.go` |
| AN-02 | Full onboarding field set (seller milk, calf, insurance…) | Schema only | Manual — migration `000015` |
| DA-01 | Morning/evening daily activity fields | Implemented API | `daily_activities_test.go` |
| DA-02 | Duplicate animal/date/session blocked | Implemented API | `daily_activities_test.go` |
| DA-03 | Abnormal flag requires notes (health handoff Phase 2) | Implemented API | `daily_activities_test.go` |
| HR-01 | Health record from abnormal | Planned Phase 2 | — |
| INV-01 | Purchase with invoice / stock movement | Partial (bills) | `finance_bills_test.go` |
| SAL-01 | Milk sales channels | Planned Phase 4 | — |
| RPT-01 | Admin reports vs Supervisor operational | Partial | `spec_rbac_test.go` (worker denied overview) |

## UI role workspace (product + homepage copy)

| Role | Expected first screen | Sidebar (current) | Test |
|------|----------------------|-------------------|------|
| Admin | `/dashboard` | 10 spec tabs | `role-workspace.test.ts` |
| Supervisor (`OPERATOR`) | `/dashboard` | Home, Animals, Daily activity | `role-workspace.test.ts` |

**Note:** PDF §2.2 lists eight Supervisor tabs. The web UI currently exposes three Operator tabs (herd, details, daily work) by product decision; API permissions remain aligned with Supervisor operational vs Admin financial split. Full eight-tab Supervisor UI is tracked in `docs/spec-alignment.md`.

## Manual QA checklist (seed data)

Use `admin` / `Admin123!` and `operator` / `Operator123!` (Supervisor).

1. **Admin** — Home shows herd metrics, pending approvals panel, Finance link; can open `/animals` and register; can approve a submitted bill.
2. **Supervisor** — Sidebar shows only three items; cannot open `/finance` or `/settings` (redirect to Home); can list animals, open Animal 360, submit daily activity and bills.
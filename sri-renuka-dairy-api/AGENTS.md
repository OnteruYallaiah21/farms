Below is the **enterprise-level `AGENTS.md`** I recommend for your Sri Renuka Dairy Go backend.

Keep this file in the root directory of your repository. It gives AI coding agents consistent instructions when creating APIs, implementing business logic, modifying databases, writing tests and reviewing code.

```text
sri-renuka-dairy-api/
├── AGENTS.md
├── cmd/
├── internal/
├── database/
├── tests/
├── Makefile
├── go.mod
└── README.md
```

The security guidelines incorporate Go security recommendations and OWASP authorization, SQL injection prevention and file upload practices. [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html?utm_source=chatgpt.com)

Copy the following content into your `AGENTS.md`.

---

# AGENTS.md

## 1. Project Overview

**Project Name:** Sri Renuka Dairy Management API

**Project Type:** Enterprise Backend REST API

**Architecture:** Modular Monolith with Clean Architecture principles

**Primary Goal:** Build a secure, maintainable, scalable and testable dairy farm management platform.

The application manages:

- Animal registration and lifecycle
- Animal purchase information
- Milk production and quality
- Feed and water consumption
- Animal health and breeding
- Inventory management
- Daily operational expenses
- Purchases and receipt attachments
- Approval workflows
- Milk sales and customer payments
- Employee management
- Partner investments
- Financial reporting
- Audit history

All implementations must follow the architecture, security and coding standards defined in this document.

---

## 2. Technology Stack

| Category | Technology |
|---|---|
| Programming language | Go |
| Architecture | Modular Monolith |
| API | REST |
| HTTP router | Chi |
| Database | PostgreSQL |
| Database driver | pgx |
| SQL generation | sqlc |
| Database migrations | golang-migrate |
| Authentication | JWT access tokens |
| Authorization | RBAC with resource-level permissions |
| Input validation | go-playground/validator |
| Logging | slog |
| Configuration | Environment variables |
| API documentation | OpenAPI |
| Unit testing | Go testing, Testify |
| Integration testing | Testcontainers |
| Mocking | GoMock or lightweight test doubles |
| Linting | golangci-lint |
| Vulnerability scanning | govulncheck |
| Containerization | Docker |
| Build automation | Makefile |
| CI/CD | GitHub Actions, future phase |

### Technology rules

- Follow the Go version declared in `go.mod`.
- Prefer the Go standard library wherever appropriate.
- Reuse existing dependencies before introducing new ones.
- Document the reason for introducing a new dependency.
- Use maintained, compatible dependency versions.
- Avoid unnecessary frameworks and abstraction layers.
- Do not introduce Kafka, Kubernetes, Redis or microservices without a demonstrated requirement.
- Treat the technology stack as the target architecture. Preserve existing implementations until an intentional migration is approved.

---

## 3. Mandatory Project Structure

Follow the directory conventions below.

```text
sri-renuka-dairy-api/
│
├── AGENTS.md
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── migrate/
│       └── main.go
│
├── internal/
│   │
│   ├── app/
│   │   ├── bootstrap.go
│   │   ├── dependencies.go
│   │   ├── server.go
│   │   ├── routes.go
│   │   └── shutdown.go
│   │
│   ├── config/
│   │   ├── config.go
│   │   ├── database.go
│   │   └── config_test.go
│   │
│   ├── middleware/
│   │   ├── authentication.go
│   │   ├── authorization.go
│   │   ├── cors.go
│   │   ├── logger.go
│   │   ├── recovery.go
│   │   ├── request_id.go
│   │   ├── rate_limit.go
│   │   ├── timeout.go
│   │   └── authorization_test.go
│   │
│   ├── modules/
│   │   ├── auth/
│   │   ├── users/
│   │   ├── roles/
│   │   ├── farms/
│   │   ├── animals/
│   │   ├── milk/
│   │   ├── feeding/
│   │   ├── health/
│   │   ├── breeding/
│   │   ├── inventory/
│   │   ├── purchases/
│   │   ├── expenses/
│   │   ├── approvals/
│   │   ├── sales/
│   │   ├── customers/
│   │   ├── payments/
│   │   ├── employees/
│   │   ├── attendance/
│   │   ├── tasks/
│   │   ├── investments/
│   │   ├── reports/
│   │   ├── dashboard/
│   │   ├── notifications/
│   │   ├── attachments/
│   │   └── audit/
│   │
│   ├── platform/
│   │   ├── database/
│   │   ├── logger/
│   │   ├── storage/
│   │   ├── security/
│   │   └── monitoring/
│   │
│   ├── shared/
│   │   ├── constants/
│   │   ├── errors/
│   │   ├── response/
│   │   ├── pagination/
│   │   ├── validation/
│   │   └── money/
│   │
│   └── jobs/
│       ├── daily_summary.go
│       ├── payment_reminder.go
│       ├── stock_alert.go
│       └── health_reminder.go
│
├── api/
│   └── openapi/
│       ├── openapi.yaml
│       ├── paths/
│       └── schemas/
│
├── database/
│   ├── migrations/
│   ├── seeds/
│   ├── queries/
│   └── schema/
│
├── tests/
│   ├── integration/
│   ├── e2e/
│   ├── performance/
│   ├── fixtures/
│   └── testhelpers/
│
├── scripts/
│   ├── setup.sh
│   ├── migrate.sh
│   ├── seed.sh
│   ├── backup.sh
│   └── deploy.sh
│
├── deployments/
│   ├── docker/
│   │   └── Dockerfile
│   └── nginx/
│       └── nginx.conf
│
├── docs/
│   ├── architecture.md
│   ├── database-design.md
│   ├── api-guidelines.md
│   ├── permissions.md
│   ├── testing.md
│   ├── security.md
│   └── deployment.md
│
├── .github/
│   └── workflows/
│       ├── ci.yml
│       └── deploy.yml
│
├── .env.example
├── .gitignore
├── .dockerignore
├── .golangci.yml
├── sqlc.yaml
├── compose.yaml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

### Structure rules

- Do not create unnecessary empty folders.
- Create modules when implementing their functionality.
- Follow existing naming conventions.
- Keep business logic inside business modules.
- Keep infrastructure implementations inside `platform`.
- Keep application initialization inside `app`.
- Keep entry points small.
- Create `cmd/worker` when background processing is required.
- Create `cmd/migrate` only when a custom migration executable is needed.
- Use the migration CLI initially.

---

## 4. Standard Business Module Structure

Every business module must follow a consistent structure.

### Initial module structure

```text
internal/modules/animals/
├── module.go
├── routes.go
├── handler.go
├── service.go
├── repository.go
├── postgres.go
├── model.go
├── request.go
├── response.go
├── validator.go
├── mapper.go
├── errors.go
├── handler_test.go
├── service_test.go
├── postgres_test.go
└── validator_test.go
```

### Extended module structure

When a module becomes sufficiently large, organize related responsibilities into subpackages.

```text
internal/modules/animals/
│
├── domain/
│   ├── animal.go
│   ├── purchase.go
│   ├── status.go
│   └── errors.go
│
├── dto/
│   ├── request.go
│   ├── response.go
│   └── filter.go
│
├── handler/
│   ├── handler.go
│   ├── create_animal.go
│   ├── update_animal.go
│   ├── list_animals.go
│   └── handler_test.go
│
├── service/
│   ├── service.go
│   ├── interfaces.go
│   ├── create_animal.go
│   ├── update_animal.go
│   └── service_test.go
│
├── repository/
│   ├── postgres.go
│   ├── animal_repository.go
│   ├── purchase_repository.go
│   └── repository_test.go
│
├── mapper/
│   ├── mapper.go
│   └── mapper_test.go
│
├── validator/
│   ├── validator.go
│   └── validator_test.go
│
├── routes.go
└── module.go
```

Do not create both structures simultaneously for the same module.

### Layer responsibilities

| Layer | Responsibility |
|---|---|
| Routes | API endpoint registration |
| Handler | HTTP request and response handling |
| DTO | Request and response contracts |
| Validator | Input validation |
| Service | Business logic and authorization |
| Repository | Data access interface |
| PostgreSQL | Database implementation |
| Domain | Business entities and invariants |
| Mapper | Data conversion |
| Module | Dependency initialization |

---

## 5. Architecture Rules

Follow this execution flow.

```mermaid
flowchart TD
    A[HTTP Request] --> B[Middleware]
    B --> C[Handler]
    C --> D[Request DTO]
    D --> E[Validation]
    E --> F[Service]
    F --> G[Business Rules]
    G --> H[Repository Interface]
    H --> I[PostgreSQL Implementation]
    I --> J[(PostgreSQL)]
    J --> K[Domain Entity]
    K --> L[Response Mapper]
    L --> M[Response DTO]
    M --> N[JSON Response]
```

### Mandatory rules

- Handlers must call services.
- Services must depend on repository interfaces where substitution is useful.
- Repositories must handle database operations.
- Handlers must never execute SQL directly.
- Services must never depend on HTTP request or response objects.
- Domain entities should remain independent of infrastructure.
- Avoid circular dependencies.
- Use constructor-based dependency injection.
- Define interfaces close to the code that consumes them.
- Avoid global mutable variables.
- Avoid business logic inside `main.go`.
- Avoid duplicating business logic across modules.
- Modules must communicate through clearly defined interfaces.
- Cross-module writes must respect the owning module's business rules.
- Use transactions when multiple related database changes must succeed together.

---

## 6. Go Coding Standards

### General rules

- Follow idiomatic Go conventions.
- Format all Go files using `gofmt`.
- Use `goimports` when configured.
- Follow Effective Go principles.
- Keep functions focused on one responsibility.
- Prefer early returns.
- Avoid deeply nested conditional statements.
- Use meaningful variable and function names.
- Minimize unnecessary abstractions.
- Avoid unused parameters and dead code.
- Avoid hardcoded business values.
- Prefer composition over inheritance-like designs.
- Avoid unnecessary pointer usage.
- Avoid `any` when the data structure is known.
- Do not use `panic` for expected business errors.
- Do not call `log.Fatal` inside reusable application packages.
- Do not ignore errors without a documented reason.

### Naming conventions

| Component | Convention | Example |
|---|---|---|
| Package | lowercase | `animals` |
| File | snake_case | `create_animal.go` |
| Exported function | PascalCase | `CreateAnimal` |
| Private function | camelCase | `validateAnimal` |
| Struct | PascalCase | `AnimalService` |
| Variable | camelCase | `animalID` |
| JSON fields | snake_case | `animal_number` |
| Database table | plural snake_case | `milk_records` |
| Environment variable | UPPER_SNAKE_CASE | `DB_HOST` |
| API path | kebab-case | `/milk-records` |
| Test file | `_test.go` | `service_test.go` |

### Function naming

Prefer descriptive names.

```go
CreateAnimal()
GetAnimalByID()
ListAnimals()
UpdateAnimal()
RegisterAnimalPurchase()
RecordMilkProduction()
ApproveExpense()
RejectExpense()
SubmitExpense()
```

Avoid ambiguous names.

```go
Process()
DoWork()
HandleData()
ExecuteLogic()
ManageEverything()
```

---

## 7. Context Management

Every database operation and external service call must support context propagation.

### Correct example

```go
func (s *Service) GetAnimal(
    ctx context.Context,
    farmID string,
    animalID string,
) (Animal, error) {
    return s.repository.GetByID(ctx, farmID, animalID)
}
```

### Rules

- Pass `context.Context` as the first argument.
- Use `r.Context()` for HTTP requests.
- Propagate context through service and repository layers.
- Respect cancellation and deadlines.
- Configure database and external API timeouts.
- Avoid creating `context.Background()` inside request-processing code.
- Avoid storing context in long-lived structs.
- Always release timeout resources using `cancel()`.

---

## 8. Security Standards

Security is mandatory for every feature.

### 8.1. Authentication

- Authenticate every protected endpoint.
- Verify token signatures and allowed algorithms.
- Validate token expiration, issuer and audience.
- Reject expired, malformed and invalid tokens.
- Keep access tokens short-lived.
- Support refresh token rotation and revocation when refresh tokens are used.
- Validate account status.
- Revoke access for disabled accounts.
- Apply login rate limiting.
- Use established authentication libraries.
- Never implement custom cryptographic algorithms.
- Never trust client-supplied identity or role headers.
- Never enable demo authentication in production.

### 8.2. Password security

- Never store plain-text passwords.
- Use established Argon2id password hashing implementations.
- Use secure, unique salts through the selected library.
- Never return password hashes through APIs.
- Never log passwords.
- Never send passwords through query parameters.
- Require secure password reset tokens with limited validity.
- Require stronger authentication for privileged Admin accounts before production.

### 8.3. Authorization

Follow deny-by-default authorization.

The application supports exactly three primary business roles.

```text
ADMIN
OPERATOR
WORKER
```

Use permission-based authorization internally.

```text
animals.create
animals.read
animals.update
animals.purchase.read
animals.purchase.write

milk.create
milk.read
milk.verify

expenses.create
expenses.submit
expenses.approve
expenses.reject
expenses.return

reports.read
financial_reports.read

users.manage
audit.read
```

### Role permission matrix

| Action | Admin | Operator | Worker |
|---|:---:|:---:|:---:|
| Register animal | ✅ | ❌ | ❌ |
| Edit animal profile | ✅ | ❌ | ❌ |
| View purchase price | ✅ | ❌ | ❌ |
| Edit purchase price | ✅ | ❌ | ❌ |
| View operational animal details | ✅ | ✅ | Assigned |
| Enter milk production | Review | ✅ | Assigned |
| Verify milk production | ✅ | ✅ | ❌ |
| Record feed consumption | Review | ✅ | Assigned |
| Record temperature | Review | ✅ | Assigned |
| Submit operating bill | ❌ | ✅ | ❌ |
| Report supply requirement | ❌ | ✅ | ✅ |
| Approve operating bill | ✅ | ❌ | ❌ |
| View investment details | ✅ | ❌ | ❌ |
| Manage user accounts | ✅ | ❌ | ❌ |
| View financial reports | ✅ | ❌ | ❌ |
| Record milk sales | Review | ✅ | ❌ |
| Request correction | ✅ | ✅ | Own records |
| Approve corrections | ✅ | ❌ | ❌ |

### Authorization implementation rules

- Validate permissions on the backend.
- Never rely solely on frontend visibility.
- Verify permissions for every protected action.
- Validate ownership and farm membership.
- Enforce assigned-resource restrictions.
- Validate access before retrieving private information.
- Prevent users from approving their own submissions.
- Restrict privileged operations to explicitly authorized users.
- Apply authorization to reports, exports, attachments and background operations.
- Prevent users from modifying their own role or elevating permissions.

### 8.4. Farm-level data isolation

Every farm-owned resource must include a farm identifier.

Correct query:

```sql
SELECT
    id,
    animal_number,
    breed
FROM animals
WHERE id = $1
  AND farm_id = $2;
```

Avoid:

```sql
SELECT *
FROM animals
WHERE id = $1;
```

The authorized farm identity must be established from verified user membership.

Never trust the incoming `farm_id` without validating access.

Use farm-scoped foreign keys and uniqueness constraints where applicable.

---

## 9. Confidential Data Protection

Animal purchase information is strictly confidential.

Maintain separate tables.

```text
animals
animal_purchases
animal_purchase_payments
animal_purchase_attachments
```

### Operational information

- Animal number
- Breed
- Species
- Age
- Weight
- Shed
- Health status
- Milk production

### Admin-only information

- Purchase price
- Seller information
- Purchase payment
- Commission
- Transportation cost
- Purchase receipt
- Outstanding purchase balance
- Investment information

### Mandatory rules

- Never include confidential purchase information in Worker responses.
- Never include confidential purchase information in Operator responses.
- Use separate response DTOs.
- Use separate database queries.
- Never expose private information through logs.
- Never include animal acquisition costs in ordinary Operator expense totals.
- Prevent confidential information from appearing in search results, notifications and exports.
- Restrict attachment downloads using the same authorization rules.
- Test every sensitive response for unauthorized field exposure.

---

## 10. Database Standards

### General rules

- Use PostgreSQL.
- Use parameterized queries.
- Use pgx connection pooling.
- Use sqlc for approved query generation when configured.
- Avoid `SELECT *`.
- Explicitly select required columns.
- Use foreign key constraints.
- Use appropriate unique constraints.
- Use database check constraints for critical invariants.
- Create indexes based on query patterns.
- Avoid unnecessary indexes.
- Prevent N+1 queries.
- Use pagination for list endpoints.
- Avoid unrestricted full-table queries.
- Handle database errors safely.
- Never expose SQL statements to end users.

### Standard columns

Include the following where applicable.

```sql
id UUID PRIMARY KEY,
farm_id UUID NOT NULL,
status VARCHAR(50) NOT NULL,
created_by UUID NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
updated_by UUID,
updated_at TIMESTAMPTZ,
version INTEGER NOT NULL DEFAULT 1
```

### Data type standards

| Information | Recommended type |
|---|---|
| Primary key | UUID |
| Money | BIGINT in paise |
| Milk quantity | INTEGER in millilitres |
| Feed quantity | INTEGER or BIGINT in grams |
| Water quantity | INTEGER in millilitres |
| Temperature | NUMERIC(5,2) |
| Fat percentage | NUMERIC(5,2) |
| Animal weight | NUMERIC(8,2) |
| Timestamp | TIMESTAMPTZ |
| Business date | DATE |
| Boolean status | BOOLEAN |
| Structured metadata | JSONB where justified |

### Financial calculations

- Never use floating-point values for financial calculations.
- Store INR amounts in paise.
- Perform calculations on the backend.
- Validate amounts before database insertion.
- Prevent negative amounts unless explicitly supported by an adjustment workflow.
- Store payment references.
- Prevent duplicate payment processing.
- Record the currency when multiple currencies are supported.
- Define rounding rules explicitly.

### Time management

- Store event timestamps using `TIMESTAMPTZ`.
- Use UTC for machine-to-machine timestamp representation.
- Use `Asia/Kolkata` for dairy farm business dates.
- Store actual activity time separately from submission time.
- Avoid relying on the application server's local timezone.

---

## 11. Database Migration Rules

```text
database/migrations/
├── 000001_create_users.up.sql
├── 000001_create_users.down.sql
├── 000002_create_animals.up.sql
├── 000002_create_animals.down.sql
├── 000003_create_milk_records.up.sql
└── 000003_create_milk_records.down.sql
```

### Mandatory rules

- Create a migration for every schema change.
- Never manually modify production schemas.
- Never modify migrations already applied to shared environments.
- Use sequential migration versions.
- Provide a safe rollback strategy.
- Document irreversible migrations explicitly.
- Preserve existing data during schema changes.
- Separate schema migrations from sample seed data.
- Test migrations against a disposable database.
- Test upgrades from the previous supported schema.
- Avoid long-running locks during production migrations.
- Never execute a destructive production migration without explicit authorization.
- Use separate database credentials for migrations and application runtime.

---

## 12. Transaction Management

Use transactions whenever multiple related database operations must succeed together.

### Example — Animal registration

```mermaid
flowchart TD
    A[Begin transaction] --> B[Insert animal]
    B --> C[Insert purchase details]
    C --> D[Insert payment]
    D --> E[Insert audit record]
    E --> F{All successful?}
    F -->|Yes| G[Commit]
    F -->|No| H[Rollback]
```

### Transactions are mandatory for

- Animal registration with purchase information
- Expense approvals with financial posting
- Inventory purchases with stock updates
- Milk sales with inventory deductions
- Payment recording with balance updates
- Investment verification
- Approved financial corrections
- Linked audit records for critical changes

### Transaction rules

- Always handle rollback.
- Check commit errors.
- Keep transactions short.
- Avoid external network calls inside database transactions.
- Prevent duplicate processing.
- Use optimistic locking or appropriate database locks.
- Use database constraints as the final consistency safeguard.
- Use an outbox pattern when reliable asynchronous event delivery becomes necessary.

---

## 13. API Design Standards

### API versioning

All business APIs must use a versioned prefix.

```text
/api/v1/
```

### Standard endpoints

```text
POST   /api/v1/animals
GET    /api/v1/animals
GET    /api/v1/animals/{id}
PATCH  /api/v1/animals/{id}

POST   /api/v1/milk-records
GET    /api/v1/milk-records

POST   /api/v1/expenses
GET    /api/v1/expenses
POST   /api/v1/expenses/{id}/submit
POST   /api/v1/expenses/{id}/approve
POST   /api/v1/expenses/{id}/reject
POST   /api/v1/expenses/{id}/return
```

### API rules

- Use plural resource names.
- Use lowercase URL paths.
- Use appropriate HTTP methods.
- Use JSON for standard API communication.
- Use multipart requests for file uploads.
- Maintain consistent response structures.
- Document all endpoints in OpenAPI.
- Validate request bodies.
- Reject unexpected request fields.
- Reject multiple JSON documents in a single request.
- Limit request body sizes.
- Validate filtering and sorting fields against an allowlist.
- Support idempotency for critical financial and submission operations.
- Maintain backward compatibility within the same API version.
- Never expose internal database errors.

### HTTP status codes

| Code | Usage |
|---|---|
| 200 | Successful request |
| 201 | Resource created |
| 202 | Background processing accepted |
| 204 | Successful operation without response body |
| 400 | Malformed request |
| 401 | Authentication required |
| 403 | Permission denied |
| 404 | Resource not found |
| 409 | Duplicate, stale version or invalid state |
| 413 | Request body too large |
| 415 | Unsupported media type |
| 422 | Business validation failure |
| 429 | Rate limit exceeded |
| 500 | Internal server error |
| 503 | Service unavailable |

---

## 14. Standard API Response

### Success response

```json
{
  "success": true,
  "message": "Animal registered successfully",
  "data": {
    "id": "63c462fa-aac7-44f4-b974-998400153ae4",
    "animal_number": "BUF-001",
    "breed": "Murrah"
  },
  "request_id": "req-123456"
}
```

### Error response

```json
{
  "success": false,
  "error": {
    "code": "ANIMAL_ALREADY_EXISTS",
    "message": "Animal number already exists",
    "details": [
      {
        "field": "animal_number",
        "message": "Animal number must be unique"
      }
    ]
  },
  "request_id": "req-123456"
}
```

### Pagination response

```json
{
  "success": true,
  "data": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_records": 150,
    "total_pages": 8
  },
  "request_id": "req-123456"
}
```

Default pagination settings:

```text
Default page size = 20
Maximum page size = 100
Minimum page number = 1
```

Use cursor-based pagination for large, frequently changing datasets when appropriate.

---

## 15. Error Handling Standards

### Rules

- Return errors explicitly.
- Wrap errors with meaningful context.
- Use `errors.Is()` and `errors.As()` where appropriate.
- Define module-specific business errors.
- Centralize HTTP error mapping.
- Never expose internal stack traces.
- Never expose raw SQL errors.
- Never return sensitive internal details.
- Log unexpected errors with request identifiers.
- Avoid logging the same error multiple times.

### Example

```go
var (
    ErrAnimalNotFound = errors.New(
        "animal not found",
    )

    ErrAnimalAlreadyExists = errors.New(
        "animal already exists",
    )

    ErrPermissionDenied = errors.New(
        "permission denied",
    )
)
```

### Error wrapping

```go
animal, err := s.repository.GetByID(
    ctx,
    farmID,
    animalID,
)

if err != nil {
    return Animal{}, fmt.Errorf(
        "retrieve animal: %w",
        err,
    )
}
```

---

## 16. Approval Workflow Standards

All approval-based features must follow explicit state transitions.

```mermaid
stateDiagram-v2
    [*] --> DRAFT
    DRAFT --> SUBMITTED
    SUBMITTED --> APPROVED
    SUBMITTED --> RETURNED
    SUBMITTED --> REJECTED
    RETURNED --> DRAFT
    APPROVED --> LOCKED
    REJECTED --> [*]
    LOCKED --> [*]
```

### Editing permissions

| Status | Editable | Responsible person |
|---|---|---|
| DRAFT | Yes | Original author |
| SUBMITTED | No | Reviewer |
| RETURNED | Yes, new revision | Original author |
| APPROVED | No | Locked |
| REJECTED | No | Locked |
| LOCKED | No | Correction workflow required |

### Mandatory business rules

- Operators can submit operating expenses.
- Receipt attachment is mandatory for operating bills.
- Admin approval is mandatory.
- Admin comments are mandatory for approval, return and rejection.
- Users cannot approve their own submissions.
- Submitted records cannot be directly edited.
- Returned records must preserve previous versions.
- Approved financial records must never be overwritten.
- Corrections must reference the original record.
- Every approval decision must generate an audit record.
- Repeated approval requests must never create duplicate financial postings.
- Concurrent approvals must result in only one successful decision.
- Enforce state transitions on the server.

---

## 17. File Upload Security

Applicable to:

- Purchase bills
- Payment receipts
- Animal photographs
- Medical documents
- Supporting invoices
- Investment documents

### Initial upload policy

| Setting | Allowed value |
|---|---|
| File types | PDF, JPG, JPEG, PNG |
| Maximum size | 10 MB per file |
| Storage | Private |
| File name | Server-generated unique identifier |
| Download | Authorized access only |

### Mandatory rules

- Validate file extensions.
- Validate actual file signatures and content.
- Never trust the client-provided MIME type alone.
- Generate unique storage names.
- Prevent path traversal.
- Never execute uploaded files.
- Store files outside publicly accessible application directories.
- Restrict downloads by role, farm and record ownership.
- Use short-lived signed URLs when object storage requires them.
- Scan uploaded documents for malware before making them available.
- Keep unverified files quarantined.
- Never expose permanent public links to financial documents.
- Protect original receipts from replacement after submission.
- Record attachment metadata and upload history.

---

## 18. Logging and Audit Standards

Use structured logging through `log/slog`.

### Application log example

```json
{
  "level": "INFO",
  "request_id": "req-12345",
  "module": "animals",
  "action": "create_animal",
  "user_id": "user-101",
  "farm_id": "farm-001",
  "status": 201,
  "duration_ms": 42
}
```

### Never log

- Passwords
- Access tokens
- Refresh tokens
- Authorization headers
- Database credentials
- Private keys
- Full request and response bodies by default
- Animal purchase prices
- Bank account details
- Private receipt contents
- Sensitive personal information

### Audit records

Maintain a separate audit table.

```text
audit_logs
├── id
├── farm_id
├── user_id
├── module
├── action
├── resource_type
├── resource_id
├── previous_values
├── updated_values
├── reason
├── request_id
└── created_at
```

### Audit requirements

- Audit records must be append-only for normal application users.
- Record the authenticated actor and actual timestamp.
- Record the reason for sensitive changes.
- Redact secrets and unnecessary personal information.
- Restrict private financial audit history to authorized Admins.
- Prevent unauthorized audit modification or deletion.
- Maintain operational logs separately from business audit records.

---

## 19. Testing Standards

Every feature must include appropriate automated tests.

### Test structure

```text
internal/modules/animals/
├── handler.go
├── handler_test.go
├── service.go
├── service_test.go
├── postgres.go
├── postgres_test.go
├── validator.go
└── validator_test.go

tests/
├── integration/
├── e2e/
├── performance/
├── fixtures/
└── testhelpers/
```

### Required test categories

| Test category | Requirement |
|---|---|
| Unit tests | Business logic |
| Handler tests | HTTP request and response |
| Validation tests | Invalid and boundary inputs |
| Repository tests | PostgreSQL queries |
| Integration tests | Connected components |
| Authorization tests | Role-based permissions |
| Negative tests | Invalid operations |
| Concurrency tests | Duplicate submissions and approvals |
| End-to-end tests | Complete business workflows |
| Regression tests | Previously identified defects |

### Testing rules

- Prefer table-driven tests.
- Use meaningful test names.
- Keep tests deterministic.
- Mock external dependencies during unit testing.
- Use real disposable PostgreSQL instances for integration testing.
- Never connect automated tests to production databases.
- Never use real customer or employee information.
- Avoid hardcoded production credentials.
- Test successful and failed operations.
- Test transaction rollback.
- Test authorization failures.
- Test missing and expired authentication credentials.
- Test concurrent updates.
- Test cross-farm data isolation.
- Test sensitive field exposure.
- Run race detection where supported.
- Every bug fix should include a regression test.

### Test naming convention

```go
func TestCreateAnimal_Success(t *testing.T)

func TestCreateAnimal_DuplicateNumber(t *testing.T)

func TestCreateAnimal_UnauthorizedUser(t *testing.T)

func TestCreateAnimal_InvalidAge(t *testing.T)

func TestApproveExpense_SelfApprovalDenied(t *testing.T)

func TestApproveExpense_ConcurrentRequests(t *testing.T)
```

### Proposed coverage targets

| Component | Target |
|---|---:|
| Business services | 90% |
| Validators | 90% |
| Handlers | 80% |
| Repositories | 80% |
| Authorization rules | All permission scenarios |
| Financial calculations | All critical scenarios |
| Overall project | 80% |

Coverage targets are engineering goals. Meaningful assertions and critical business scenarios take priority.

### Required test commands

```bash
go test ./...

go test -race ./...

go test -cover ./...

go test -coverprofile=coverage.out ./...

go tool cover -func=coverage.out

go vet ./...

golangci-lint run

govulncheck ./...
```

Run the commands applicable to the changed code and available environment. Report any checks that could not be executed.

---

## 20. Performance and Scalability Rules

- Use database connection pooling.
- Configure connection limits and timeouts.
- Use pagination.
- Avoid loading unnecessary columns.
- Avoid N+1 query patterns.
- Use appropriate database indexes.
- Keep transactions short.
- Use bulk insert operations where appropriate.
- Prevent unbounded goroutine creation.
- Use bounded worker pools for parallel background tasks.
- Respect request cancellation.
- Avoid storing user sessions in application memory when scaling across replicas.
- Keep API instances stateless where practical.
- Design critical operations to support safe retries.
- Move expensive reports to background workers when required.
- Measure performance before introducing caching.
- Document known scalability limitations.
- Prevent duplicate scheduled jobs across application replicas.

### Background job rules

Every important background job should support:

- Idempotency
- Context cancellation
- Configurable schedules
- Execution timeouts
- Limited retries
- Failure logging
- Execution history
- Duplicate execution prevention

---

## 21. Configuration Management

Maintain an `.env.example` file.

```env
APP_NAME=sri-renuka-dairy-api
APP_ENV=development
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_NAME=dairy_management
DB_USER=dairy_user
DB_PASSWORD=
DB_SSL_MODE=

JWT_ISSUER=
JWT_AUDIENCE=
JWT_PUBLIC_KEY_PATH=

LOG_LEVEL=info
APP_TIMEZONE=Asia/Kolkata

STORAGE_PROVIDER=local
MAX_UPLOAD_SIZE_MB=10

CORS_ALLOWED_ORIGINS=http://localhost:5173

READ_TIMEOUT_SECONDS=10
WRITE_TIMEOUT_SECONDS=30
SHUTDOWN_TIMEOUT_SECONDS=15
```

### Rules

- Validate required configuration at startup.
- Fail startup when mandatory configuration is missing.
- Never hardcode production credentials.
- Never commit `.env` files containing real secrets.
- Use a secret manager for production credentials.
- Use separate credentials for each environment.
- Require encrypted database connections in production.
- Restrict CORS to approved origins.
- Configure HTTPS for production traffic.
- Disable debug functionality in production.
- Disable demonstration accounts in production.
- Never silently fall back to insecure authentication settings.

---

## 22. Makefile Standards

Provide consistent commands for development and deployment.

```text
make setup
make run
make dev
make build
make clean

make fmt
make lint
make vet
make security

make test
make test-unit
make test-integration
make test-e2e
make test-race
make coverage

make db-up
make db-down
make migrate-up
make migrate-down
make migrate-create
make seed
make sqlc

make docker-build
make docker-up
make docker-down

make verify
make deploy
```

### Makefile rules

- Use `.PHONY` for command targets.
- Fail commands when an underlying operation fails.
- Avoid embedding secrets.
- Keep build commands reproducible.
- Separate development and production commands.
- Never automatically delete persistent database volumes.
- Never automatically execute destructive database migrations.
- Document commands in `README.md`.
- Provide a single `make verify` command for routine quality checks.
- Only advertise implemented targets as available.

---

## 23. Docker and Deployment Standards

- Use multi-stage Docker builds.
- Use trusted, maintained base images.
- Pin deployment image versions.
- Run application containers as a non-root user.
- Avoid including unnecessary development tools in runtime images.
- Never copy secrets into Docker images.
- Maintain `.dockerignore`.
- Configure health checks.
- Implement graceful shutdown.
- Configure resource limits appropriate to the environment.
- Use persistent PostgreSQL storage.
- Maintain database backups.
- Test database restoration.
- Restrict public exposure of database ports.
- Use TLS in production.
- Run migrations once per deployment.
- Maintain an application rollback strategy.

### Health endpoints

```text
GET /health/live
GET /health/ready
```

| Endpoint | Purpose |
|---|---|
| `/health/live` | Application process is running |
| `/health/ready` | Application can serve requests and reach required dependencies |

Health endpoints must not expose credentials, internal configuration or stack traces.

---

## 24. Git and Branching Standards

### Branch naming

```text
main

feature/animal-registration
feature/milk-production
feature/expense-approval

fix/duplicate-milk-entry
fix/purchase-price-access

refactor/animal-service

test/expense-approval

docs/api-documentation
```

### Commit message convention

Use Conventional Commits.

```text
feat(animals): add buffalo registration API

feat(milk): implement daily milk submission

fix(expenses): prevent duplicate approvals

test(auth): add role permission tests

refactor(database): improve transaction handling

docs(api): update animal registration schema

chore(deps): update postgres driver
```

### Git rules

- Keep changes focused.
- Avoid unrelated formatting changes.
- Never commit secrets.
- Never commit generated binaries.
- Never commit local database files.
- Preserve existing user changes.
- Do not overwrite unrelated files.
- Do not force-push protected branches.
- Do not commit, push or create pull requests unless requested.
- Review the final diff before completing a task.

---

## 25. Future GitHub Actions CI/CD

Use the same Makefile commands locally and in CI.

```mermaid
flowchart TD
    A[Developer Push] --> B[Build and Format Checks]
    B --> C[Lint and Go Vet]
    C --> D[Unit Tests]
    D --> E[Integration Tests]
    E --> F[Security Scan]
    F --> G{All checks passed?}
    G -->|No| H[Stop pipeline]
    G -->|Yes| I[Build Docker Image]
    I --> J[Deploy to Staging]
    J --> K[Smoke Tests]
    K --> L{Release approved?}
    L -->|Yes| M[Production Deployment]
    L -->|No| N[Wait for approval]
```

### CI/CD rules

- Use minimum required workflow permissions.
- Pin third-party GitHub Actions to reviewed immutable revisions.
- Protect deployment secrets.
- Do not expose secrets to untrusted pull requests.
- Prevent deployment when required checks fail.
- Use separate staging and production environments.
- Promote the same tested build artifact.
- Require production deployment authorization.
- Keep deployment history and rollback instructions.

---

## 26. API Documentation Standards

Every new endpoint must include:

- Endpoint path
- HTTP method
- Business purpose
- Required permission
- Authentication requirements
- Request parameters
- Request body
- Field validation rules
- Required and optional fields
- Sample request
- Sample success response
- Sample error response
- HTTP status codes
- Business restrictions
- Editing permissions
- Approval requirements

Maintain the OpenAPI specification alongside implementation changes.

```text
api/openapi/
├── openapi.yaml
├── paths/
│   ├── animals.yaml
│   ├── milk.yaml
│   ├── expenses.yaml
│   └── approvals.yaml
└── schemas/
    ├── animal.yaml
    ├── milk.yaml
    ├── expense.yaml
    └── error.yaml

API documentation is served at `/docs`. The OpenAPI files are served at `/docs/openapi.yaml`.
```

---

## 27. AI Agent Working Instructions

These instructions apply to AI coding agents working in this repository.

### Before implementing any feature

1. Read `AGENTS.md` and applicable module instructions.
2. Read the relevant business requirements.
3. Inspect the existing project structure.
4. Inspect related database migrations.
5. Inspect existing API contracts.
6. Identify affected business modules.
7. Identify required permissions.
8. Identify sensitive information.
9. Identify affected tests.
10. Check for existing implementations that can be reused.

### During implementation

- Follow existing architecture.
- Keep changes within the requested scope.
- Implement complete functionality for the requested feature.
- Preserve existing working behavior.
- Maintain backward compatibility where required.
- Use meaningful names.
- Follow established error handling patterns.
- Add validation.
- Add authorization checks.
- Add audit logging where required.
- Add automated tests.
- Update API documentation.
- Update database migrations when required.
- Avoid placeholders in completed functionality.
- Avoid unnecessary dependencies.
- Do not weaken security controls to make tests pass.
- Never remove failing tests merely to obtain a successful build.
- Never substitute production logic with hardcoded dummy responses.
- Never introduce authentication bypasses.

### After implementation

Run applicable checks.

```bash
gofmt -l .

go vet ./...

go test ./...

go test -race ./...

golangci-lint run

govulncheck ./...

go build ./...
```

When configured, prefer:

```bash
make verify
```

### Agent must report

- What was implemented
- Files created or modified
- API endpoints added or changed
- Database migrations added
- Permission changes
- Security considerations
- Tests executed
- Tests passed or failed
- Checks that could not be executed
- Remaining limitations
- Commands required to run the feature

Never claim that a command, test or deployment succeeded without verifying its result.

### Actions requiring explicit authorization

- Dropping database tables
- Deleting production records
- Resetting production databases
- Running destructive migrations
- Deploying to production
- Rotating production credentials
- Removing existing security restrictions
- Changing established business permissions
- Publishing private project information
- Pushing changes to remote repositories
- Introducing paid infrastructure or external services

---

## 28. Definition of Done

A feature is complete when the applicable items below are satisfied.

### Functional checklist

- [ ] Business requirements implemented
- [ ] API routes registered
- [ ] Request DTO implemented
- [ ] Response DTO implemented
- [ ] Input validation implemented
- [ ] Business rules implemented
- [ ] Repository implemented
- [ ] Database migration implemented
- [ ] Error handling implemented
- [ ] Approval workflow implemented where required

### Security checklist

- [ ] Authentication enforced
- [ ] Authorization enforced
- [ ] Farm-level isolation verified
- [ ] Sensitive fields protected
- [ ] SQL queries parameterized
- [ ] Request size limited
- [ ] File uploads validated where applicable
- [ ] Secrets excluded from source code
- [ ] Audit logging implemented where required
- [ ] Unauthorized access scenarios tested

### Testing checklist

- [ ] Unit tests passed
- [ ] Handler tests passed
- [ ] Integration tests passed
- [ ] Negative scenarios tested
- [ ] Permission scenarios tested
- [ ] Duplicate submissions tested
- [ ] Transaction rollback tested where applicable
- [ ] Race detection passed where supported
- [ ] Existing regression tests passed

### Code quality checklist

- [ ] Code formatted
- [ ] Go vet passed
- [ ] Lint checks passed
- [ ] Vulnerability scan reviewed
- [ ] No unnecessary dependencies introduced
- [ ] No unrelated changes included
- [ ] Application builds successfully

### Documentation checklist

- [ ] OpenAPI updated
- [ ] README updated where required
- [ ] Database changes documented
- [ ] Permissions documented
- [ ] Configuration changes documented
- [ ] Deployment instructions updated where required

---

## 29. Development Priorities

Implement functionality in the following order.

### Phase 1 — Foundation

- [ ] Project initialization
- [ ] Configuration management
- [ ] PostgreSQL connection
- [ ] Database migrations
- [ ] Structured logging
- [ ] Standard error handling
- [ ] Standard API responses
- [ ] Authentication
- [ ] Authorization
- [ ] Farm management
- [ ] User management
- [ ] Audit logging
- [ ] Makefile
- [ ] Docker Compose

### Phase 2 — Animal management

- [ ] Animal registration
- [ ] Private purchase details
- [ ] Animal profile updates
- [ ] Shed management
- [ ] Calf registration
- [ ] Animal lifecycle history

### Phase 3 — Daily management

- [ ] Task assignments
- [ ] Milk production
- [ ] Milk fat percentage
- [ ] Feed consumption
- [ ] Water consumption
- [ ] Animal temperature
- [ ] Animal weight
- [ ] Health records
- [ ] Daily verification

### Phase 4 — Expenses and approvals

- [ ] Vendor management
- [ ] Supply purchases
- [ ] Expense submission
- [ ] Receipt attachments
- [ ] Admin approval
- [ ] Return and resubmission
- [ ] Rejection
- [ ] Inventory updates
- [ ] Payment management

### Phase 5 — Sales and reporting

- [ ] Customer management
- [ ] Milk sales
- [ ] Collection tracking
- [ ] Outstanding balances
- [ ] Partner investments
- [ ] Daily reconciliation
- [ ] Financial reports
- [ ] Dashboard

### Phase 6 — Automation

- [ ] Background workers
- [ ] Scheduled reminders
- [ ] Automated reports
- [ ] Inventory alerts
- [ ] Monitoring
- [ ] GitHub Actions
- [ ] Advanced analytics

---

## 30. Final Engineering Principles

Every implementation must prioritize these principles.

1. Security
2. Data integrity
3. Business correctness
4. Simplicity
5. Maintainability
6. Testability
7. Readability
8. Reliability
9. Observability
10. Scalability

Avoid premature optimization and unnecessary infrastructure.

Build the simplest solution that satisfies current business requirements while maintaining clear boundaries for future expansion.

**End of AGENTS.md**

---

## My additional recommendation

As your project grows, maintain separate instruction files for important areas.

```text
```text
sri-renuka-dairy-api/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── migrate/
│       └── main.go
│
├── internal/
│   │
│   ├── app/
│   │   ├── bootstrap.go
│   │   ├── dependencies.go
│   │   ├── server.go
│   │   ├── routes.go
│   │   └── shutdown.go
│   │
│   ├── config/
│   │   ├── config.go
│   │   ├── database.go
│   │   └── config_test.go
│   │
│   ├── middleware/
│   │   ├── authentication.go
│   │   ├── authorization.go
│   │   ├── cors.go
│   │   ├── logger.go
│   │   ├── recovery.go
│   │   ├── request_id.go
│   │   ├── rate_limit.go
│   │   └── authorization_test.go
│   │
│   ├── modules/
│   │   ├── auth/
│   │   ├── users/
│   │   ├── roles/
│   │   ├── farms/
│   │   ├── animals/
│   │   ├── milk/
│   │   ├── feeding/
│   │   ├── health/
│   │   ├── breeding/
│   │   ├── inventory/
│   │   ├── purchases/
│   │   ├── expenses/
│   │   ├── approvals/
│   │   ├── sales/
│   │   ├── customers/
│   │   ├── payments/
│   │   ├── employees/
│   │   ├── attendance/
│   │   ├── tasks/
│   │   ├── investments/
│   │   ├── reports/
│   │   ├── dashboard/
│   │   ├── notifications/
│   │   ├── attachments/
│   │   └── audit/
│   │
│   ├── platform/
│   │   ├── database/
│   │   │   ├── postgres.go
│   │   │   ├── connection.go
│   │   │   └── transaction.go
│   │   ├── logger/
│   │   │   └── logger.go
│   │   ├── storage/
│   │   │   ├── storage.go
│   │   │   ├── local.go
│   │   │   └── s3.go
│   │   ├── security/
│   │   │   ├── token.go
│   │   │   └── password.go
│   │   └── monitoring/
│   │       ├── metrics.go
│   │       └── health.go
│   │
│   ├── shared/
│   │   ├── constants/
│   │   ├── errors/
│   │   ├── response/
│   │   ├── pagination/
│   │   ├── validation/
│   │   └── money/
│   │
│   └── jobs/
│       ├── daily_summary.go
│       ├── payment_reminder.go
│       ├── stock_alert.go
│       └── health_reminder.go
│
├── api/
│   └── openapi/
│       ├── openapi.yaml
│       ├── paths/
│       └── schemas/
│
├── database/
│   ├── migrations/
│   ├── seeds/
│   ├── queries/
│   └── schema/
│
├── tests/
    ├── cmd/
    │   └── api/
    │       └── main_test.go
    └── internal/
        ├── config/
        │   └── config_test.go
        ├── middleware/
        │   ├── authentication_test.go
        │   └── authorization_test.go
        └── modules/
            ├── animals/
            │   ├── handler_test.go
            │   ├── service_test.go
            │   └── repository_test.go
            └── milk/
                ├── handler_test.go
                ├── service_test.go
                └── repository_test.go
├── scripts/
│   ├── setup.sh
│   ├── migrate.sh
│   ├── seed.sh
│   ├── backup.sh
│   └── deploy.sh
│
├── deployments/
│   ├── docker/
│   │   └── Dockerfile
│   └── nginx/
│       └── nginx.conf
│
├── docs/
│   ├── architecture.md
│   ├── database-design.md
│   ├── api-guidelines.md
│   ├── permissions.md
│   ├── testing.md
│   └── deployment.md
│
├── .github/
│   └── workflows/
│       ├── ci.yml
│       └── deploy.yml
│
├── .env.example
├── .gitignore
├── .dockerignore
├── .golangci.yml
├── compose.yaml
├── Makefile
├── go.mod
├── go.sum
└── README.md

give rules for agnets .md file    best prcuties and secury wise give project stcrure and everything
```
```

Start with the **single root `AGENTS.md`** provided above. Introduce module-specific instructions as the business rules become more detailed. This will help agents maintain consistent engineering standards throughout your project.
package constants

const (
	RoleAdmin    = "ADMIN"
	RoleOperator = "OPERATOR"
	RoleWorker   = "WORKER"
)

const (
	PermissionUsersManage       = "users.manage"
	PermissionUsersRead         = "users.read"
	PermissionFarmsManage       = "farms.manage"
	PermissionFarmsRead         = "farms.read"
	PermissionAuditRead         = "audit.read"
	PermissionReportsRead       = "reports.read"
	PermissionFinancialRead     = "financial_reports.read"
	PermissionAnimalsCreate     = "animals.create"
	PermissionAnimalsRead       = "animals.read"
	PermissionAnimalsUpdate     = "animals.update"
	PermissionPurchaseRead      = "animals.purchase.read"
	PermissionPurchaseWrite     = "animals.purchase.write"
	PermissionMilkCreate        = "milk.create"
	PermissionMilkRead          = "milk.read"
	PermissionMilkVerify        = "milk.verify"
	PermissionFeedCreate        = "feed.create"
	PermissionFeedRead          = "feed.read"
	PermissionHerdReportsCreate = "herd_reports.create"
	PermissionHerdReportsRead   = "herd_reports.read"
	PermissionExpensesCreate    = "expenses.create"
	PermissionExpensesSubmit    = "expenses.submit"
	PermissionExpensesApprove   = "expenses.approve"
	PermissionExpensesReject    = "expenses.reject"
	PermissionExpensesReturn    = "expenses.return"
	PermissionHealthCreate      = "health.create"
	PermissionHealthRead        = "health.read"
	PermissionHealthRelease     = "health.release"
	PermissionTreatmentsCreate  = "treatments.create"
	PermissionTreatmentsRead    = "treatments.read"
	PermissionSalesCreate       = "sales.create"
	PermissionSalesRead         = "sales.read"
)

const (
	StatusActive   = "ACTIVE"
	StatusDisabled = "DISABLED"
	StatusInactive = "INACTIVE"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

const (
	HeaderRequestID      = "X-Request-ID"
	HeaderIdempotencyKey = "Idempotency-Key"
	ContextRequestID     = "request_id"
	ContextPrincipal     = "principal"
)

const (
	BusinessTimezone = "Asia/Kolkata"
)

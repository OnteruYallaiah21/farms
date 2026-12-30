/** Mirrors `database/seeds/demo_farm.sql` for QA and UI reference (not loaded from API). */

export const demoLogins = [
  {
    role: "Admin",
    username: "admin",
    email: "support@rdairyfarms.com",
    password: "Welcome@8",
    note: "Full farm modules and approvals",
  },
  {
    role: "Supervisor",
    username: "operator",
    email: "operator@sri-renuka.local",
    password: "Operator123!",
    note: "Animals, daily work, bill submit",
  },
] as const;

export const demoAnimals = [
  { no: "BF-001", name: "Lakshmi", status: "ACTIVE", note: "Milking; 90-day bulk milk/feed history" },
  { no: "BF-002", name: "Ganga", status: "ACTIVE", note: "Milking; pending name correction" },
  { no: "BF-003", name: "Chintu", status: "ACTIVE", note: "Calf — feed + daily activity only" },
  { no: "BF-004 … BF-010", name: "Yamuna … Tungabhadra", status: "ACTIVE", note: "Extra bulk milking buffaloes (make seed-bulk)" },
  { no: "CT-001", name: "Rama", status: "ACTIVE", note: "Male cattle; demo incident report" },
  { no: "BUF-601", name: "Narmada", status: "DEAD", note: "Legacy number; permanent history" },
] as const;

export const bulkSeedSummary = {
  command: "make seed-bulk (or make seed with SEED_BULK=1)",
  window: "90 farm days by default (BULK_HISTORY_DAYS env)",
  perBuffalo: "Morning + evening feed; milk + daily activity when ELIGIBLE",
  analytics: "6 months of [bulk] milk sales + approved feed bills for Trends charts",
} as const;

export const demoWorkflows = [
  { area: "Approvals", where: "Home → Pending approvals or Finance", sample: "Green Fodder Mart bill SUBMITTED (₹4,800)" },
  { area: "Corrections", where: "Home → Pending approvals", sample: "Ganga → Ganga Devi (PENDING)" },
  { area: "Milk", where: "Home → Milk table / Daily activity", sample: "Lakshmi morning 6.75 L @ 7.1% fat" },
  { area: "Daily activity", where: "Daily activity → unified form list", sample: "Lakshmi MORNING spec row" },
  { area: "Finance", where: "Finance", sample: "Admin feed entry ₹12,500" },
] as const;

export const viewFormatLabels = {
  metricTile: "KPI tile (animal counts, milk litres)",
  moduleCard: "Farm module discovery card",
  dataTable: "Bordered table with sticky header (.table-scroll)",
  statusChip: "Title case status via displayLabel()",
  formField: ".form-control + .form-label",
  collapsible: "CollapsibleSection for long forms",
} as const;
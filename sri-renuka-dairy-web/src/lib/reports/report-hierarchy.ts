/** PDF §3.11, §5 — report levels for navigation and roadmap (not API routes yet). */

export type ReportAccess = "admin" | "supervisor" | "both";

export type ReportStatus = "live" | "partial" | "planned";

export type ReportLeaf = {
  id: string;
  title: string;
  summary: string;
  access: ReportAccess;
  status: ReportStatus;
  href?: string;
};

export type ReportGroup = {
  id: string;
  title: string;
  summary: string;
  access: ReportAccess;
  reports: ReportLeaf[];
};

export type ReportLevel = {
  level: 1 | 2 | 3;
  title: string;
  description: string;
  groups: ReportGroup[];
};

export const reportHierarchyLevels: ReportLevel[] = [
  {
    level: 1,
    title: "Farm overview",
    description: "Day-to-day totals — what is happening today on the farm.",
    groups: [
      {
        id: "L1-dashboard",
        title: "Dashboard",
        summary: "Animal counts, milk today, recent arrivals.",
        access: "both",
        reports: [
          {
            id: "overview-kpi",
            title: "Home overview",
            summary: "Buffaloes, cattle, milk litres, milk entries.",
            access: "both",
            status: "live",
            href: "/dashboard",
          },
          {
            id: "daily-supervisor",
            title: "Daily supervisor summary",
            summary: "End-of-day exceptions and photos.",
            access: "supervisor",
            status: "planned",
            href: "/daily-reports",
          },
        ],
      },
    ],
  },
  {
    level: 2,
    title: "Animal and milk",
    description: "Production and activity by animal and by day.",
    groups: [
      {
        id: "L2-daily",
        title: "Daily activity",
        summary: "Morning and evening entries per animal.",
        access: "both",
        reports: [
          {
            id: "missing-activity",
            title: "Missing entries",
            summary: "Animals without morning or evening activity.",
            access: "both",
            status: "planned",
          },
          {
            id: "activity-completion",
            title: "Completion by day",
            summary: "How much daily work is finished.",
            access: "both",
            status: "planned",
          },
          {
            id: "unified-daily-list",
            title: "Unified daily activity list",
            summary: "Spec form rows (milk, feed, behaviour).",
            access: "both",
            status: "partial",
            href: "/milk-management?tab=feed",
          },
        ],
      },
      {
        id: "L2-milk",
        title: "Milk production",
        summary: "Litres and fat by animal and period.",
        access: "both",
        reports: [
          {
            id: "milk-by-animal",
            title: "Milk by animal",
            summary: "Today’s milk table on Home.",
            access: "both",
            status: "live",
            href: "/dashboard",
          },
          {
            id: "milk-fat-trend",
            title: "Milk and fat trends",
            summary: "Daily, weekly, and monthly charts.",
            access: "both",
            status: "planned",
          },
          {
            id: "legacy-milk-feed",
            title: "Milk and feed sessions",
            summary: "Milk management and feed management tabs.",
            access: "both",
            status: "live",
            href: "/milk-management",
          },
        ],
      },
    ],
  },
  {
    level: 3,
    title: "Health, stock, sales, and money",
    description: "Follow-up, purchases, customers, and business results.",
    groups: [
      {
        id: "L3-health",
        title: "Health",
        summary: "Sick animals and treatment history.",
        access: "both",
        reports: [
          {
            id: "sick-queue",
            title: "Sick animals and follow-ups",
            summary: "Open cases and overdue checks.",
            access: "both",
            status: "partial",
            href: "/health",
          },
          {
            id: "health-history",
            title: "Health record history",
            summary: "Treatment, medicine, and recovery.",
            access: "both",
            status: "planned",
          },
          {
            id: "farm-reports",
            title: "Incident reports",
            summary: "Submitted reports with photos.",
            access: "both",
            status: "partial",
            href: "/health",
          },
        ],
      },
      {
        id: "L3-inventory",
        title: "Inventory and purchases",
        summary: "Stock, usage, and bills.",
        access: "both",
        reports: [
          {
            id: "stock-purchase",
            title: "Purchases and stock",
            summary: "Categories, invoices, low stock.",
            access: "both",
            status: "partial",
            href: "/inventory",
          },
          {
            id: "bills-status",
            title: "Operating bills",
            summary: "Submitted and approved expenses.",
            access: "both",
            status: "live",
            href: "/inventory",
          },
        ],
      },
      {
        id: "L3-sales",
        title: "Milk sales and customers (finance)",
        summary: "Collection, retail, and home delivery.",
        access: "both",
        reports: [
          {
            id: "sales-channel",
            title: "Sales by channel",
            summary: "Centre, retail, and delivery.",
            access: "both",
            status: "planned",
            href: "/finance#milk-sales",
          },
          {
            id: "customer-ledger",
            title: "Customer ledger",
            summary: "Balances and payments.",
            access: "both",
            status: "planned",
            href: "/finance#customers",
          },
        ],
      },
      {
        id: "L3-finance",
        title: "Finance and analytics",
        summary: "Revenue, expenses, and profit view.",
        access: "admin",
        reports: [
          {
            id: "financial-entries",
            title: "Expense register",
            summary: "Admin financial entries.",
            access: "admin",
            status: "partial",
            href: "/finance",
          },
          {
            id: "reconciliation",
            title: "Milk reconciliation",
            summary: "Produced vs sold vs other use.",
            access: "admin",
            status: "planned",
          },
          {
            id: "pl-export",
            title: "Profit and export",
            summary: "P&L and CSV exports.",
            access: "admin",
            status: "planned",
            href: "/dashboard",
          },
        ],
      },
    ],
  },
];

export function accessLabel(access: ReportAccess): string {
  if (access === "admin") {
    return "Admin only";
  }
  if (access === "supervisor") {
    return "Supervisor only";
  }
  return "Admin and supervisor";
}

export function statusLabel(status: ReportStatus): string {
  if (status === "live") {
    return "Available now";
  }
  if (status === "partial") {
    return "Partly available";
  }
  return "Coming later";
}
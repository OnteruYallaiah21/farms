/** Colour keys for reports charts (brand + distinct series). */

export const chartColors = {
  milk: "#00B2A9",
  milkSoft: "#B8EDE8",
  sales: "#2D7FF9",
  salesSoft: "#C5DCFF",
  expense: "#E85D4C",
  expenseSoft: "#FFD4CF",
  feed: "#F5A623",
  medical: "#9B59B6",
  supply: "#6B5CE7",
  maintenance: "#63666A",
  buffalo: "#00786C",
  cattle: "#4A90D9",
  other: "#94A3B8",
} as const;

export const billStatusColors: Record<string, string> = {
  APPROVED: chartColors.milk,
  SUBMITTED: chartColors.sales,
  DRAFT: chartColors.other,
  RETURNED: chartColors.feed,
  REJECTED: chartColors.expense,
};

export const categoryColors: Record<string, string> = {
  FEED: chartColors.feed,
  MEDICAL: chartColors.medical,
  SUPPLY: chartColors.supply,
  MAINTENANCE: chartColors.maintenance,
  SALARY: chartColors.cattle,
  SALE: chartColors.sales,
  PAYMENT: chartColors.milk,
  OTHER: chartColors.other,
};
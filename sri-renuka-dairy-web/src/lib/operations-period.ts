export const OPERATION_PERIODS = [
  { id: "day", label: "Day" },
  { id: "week", label: "Week" },
  { id: "month", label: "Month" },
  { id: "year", label: "Year" },
] as const;

export type OperationPeriodId = (typeof OPERATION_PERIODS)[number]["id"];

export function addToOperationAnchor(period: OperationPeriodId, anchor: string, delta: number): string {
  const d = new Date(`${anchor}T12:00:00`);
  if (period === "day") {
    d.setDate(d.getDate() + delta);
  } else if (period === "week") {
    d.setDate(d.getDate() + delta * 7);
  } else if (period === "month") {
    d.setMonth(d.getMonth() + delta);
  } else {
    d.setFullYear(d.getFullYear() + delta);
  }
  return d.toISOString().slice(0, 10);
}

export function operationPeriodCaption(
  period: OperationPeriodId,
  rangeStart: string | undefined,
  rangeEnd: string | undefined,
  anchorDate: string | undefined,
): string {
  if (!rangeStart || !rangeEnd) {
    return "";
  }
  if (period === "day") {
    return anchorDate ?? rangeStart;
  }
  if (period === "year") {
    return (anchorDate ?? rangeStart).slice(0, 4);
  }
  return `${rangeStart} — ${rangeEnd}`;
}
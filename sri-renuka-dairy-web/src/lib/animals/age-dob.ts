/** Calendar age and DOB helpers for animal registration (farm-local YYYY-MM-DD strings). */

export function parseLocalYmd(value: string): Date | null {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return null;
  }
  const [year, month, day] = value.split("-").map(Number);
  const date = new Date(year, month - 1, day);
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) {
    return null;
  }
  return date;
}

export function formatLocalYmd(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${date.getFullYear()}-${month}-${day}`;
}

export function ymdToYearMonth(ymd: string): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(ymd)) {
    return "";
  }
  return ymd.slice(0, 7);
}

export function yearMonthToYmd(ym: string): string {
  if (!/^\d{4}-\d{2}$/.test(ym)) {
    return "";
  }
  return `${ym}-01`;
}

export function ageAtDate(dobYmd: string, asOfYmd: string): { years: string; months: string } {
  const dob = parseLocalYmd(dobYmd);
  const asOf = parseLocalYmd(asOfYmd);
  if (!dob || !asOf || asOf < dob) {
    return { years: "", months: "" };
  }
  let totalMonths = (asOf.getFullYear() - dob.getFullYear()) * 12 + (asOf.getMonth() - dob.getMonth());
  if (asOf.getDate() < dob.getDate()) {
    totalMonths -= 1;
  }
  if (totalMonths < 0) {
    totalMonths = 0;
  }
  const years = Math.floor(totalMonths / 12);
  const months = totalMonths % 12;
  return { years: String(years), months: String(months) };
}

/** Estimated DOB: first day of the birth month, from age at `asOfYmd`. */
export function dobFromAge(asOfYmd: string, years: number, months: number): string {
  const asOf = parseLocalYmd(asOfYmd);
  if (!asOf) {
    return "";
  }
  const totalMonths = Math.max(0, years) * 12 + Math.max(0, Math.min(11, months));
  const birth = new Date(asOf.getFullYear(), asOf.getMonth() - totalMonths, 1);
  return formatLocalYmd(birth);
}

export function parseNonNegativeInt(value: string): number {
  const n = Number.parseInt(value, 10);
  if (Number.isNaN(n) || n < 0) {
    return 0;
  }
  return n;
}
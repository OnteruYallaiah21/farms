"use client";

import { categoryColors, chartColors } from "@/lib/reports/chart-colors";
import { displayLabel } from "@/lib/labels";

function parseNum(value: string | number | undefined): number {
  if (value === undefined) {
    return 0;
  }
  const n = typeof value === "number" ? value : Number.parseFloat(value);
  return Number.isFinite(n) ? n : 0;
}

export function formatMonthLabel(month: string): string {
  const [year, mon] = month.split("-");
  const d = new Date(Number(year), Number(mon) - 1, 1);
  return d.toLocaleDateString("en-IN", { month: "short", year: "2-digit" });
}

export function formatFarmDate(iso: string): string {
  const [year, mon, day] = iso.split("-").map((part) => Number.parseInt(part, 10));
  const d = new Date(year, mon - 1, day);
  return d.toLocaleDateString("en-IN", { day: "numeric", month: "short", year: "numeric" });
}

export function firstDayMonthsBefore(farmDateIso: string, monthsBack: number): string {
  const [year, mon, day] = farmDateIso.split("-").map((part) => Number.parseInt(part, 10));
  const d = new Date(year, mon - 1, day);
  d.setDate(1);
  d.setMonth(d.getMonth() - (monthsBack - 1));
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const dd = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${dd}`;
}

export function formatInr(value: string): string {
  const n = parseNum(value);
  return new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR", maximumFractionDigits: 0 }).format(n);
}

type BarSeries = { key: string; label: string; color: string };

export function GroupedBarChart({
  title,
  months,
  series,
  getValue,
  valueSuffix = "",
  selectedMonth,
  onSelectMonth,
}: {
  title: string;
  months: string[];
  series: BarSeries[];
  getValue: (month: string, key: string) => number;
  valueSuffix?: string;
  selectedMonth?: string;
  onSelectMonth?: (month: string) => void;
}) {
  const max = Math.max(
    1,
    ...months.flatMap((month) => series.map((s) => getValue(month, s.key))),
  );

  return (
    <div>
      <h3 className="mb-4 font-medium text-[#00313C]">{title}</h3>
      <div className="flex items-end gap-3 overflow-x-auto pb-2" role="img" aria-label={title}>
        {months.map((month) => {
          const selected = selectedMonth === month;
          return (
            <button
              key={month}
              type="button"
              onClick={() => onSelectMonth?.(month)}
              className={`min-w-[3.5rem] flex-1 rounded-lg px-1 pb-1 transition ${
                selected ? "bg-[#E6F9F7] ring-2 ring-[#00B2A9]" : onSelectMonth ? "hover:bg-[#F4F7F8]" : ""
              }`}
              disabled={!onSelectMonth}
            >
              <p
                className={`mb-2 text-center text-[10px] font-medium uppercase tracking-wide ${
                  selected ? "text-[#00313C]" : "text-[#63666A]"
                }`}
              >
                {formatMonthLabel(month)}
              </p>
              <div className="flex h-40 items-end justify-center gap-1.5">
                {series.map((s) => {
                  const value = getValue(month, s.key);
                  const height = Math.max(4, (value / max) * 100);
                  return (
                    <div
                      key={s.key}
                      className="w-6 rounded-t-md"
                      style={{ height: `${height}%`, backgroundColor: s.color, minHeight: value > 0 ? 6 : 2 }}
                      title={`${s.label}: ${value}${valueSuffix}`}
                    />
                  );
                })}
              </div>
            </button>
          );
        })}
      </div>
      <ul className="mt-4 flex flex-wrap gap-3 text-xs text-[#63666A]">
        {series.map((s) => (
          <li key={s.key} className="flex items-center gap-1.5">
            <span className="inline-block h-2.5 w-2.5 rounded-sm" style={{ backgroundColor: s.color }} />
            {s.label}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Bar chart with numeric labels — clearer than line chart for week/month/year ranges. */
export function YieldPeriodBarChart({
  title,
  points,
  color = chartColors.milk,
  unitSuffix = "",
}: {
  title: string;
  points: { label: string; value: number }[];
  color?: string;
  unitSuffix?: string;
}) {
  const max = Math.max(1, ...points.map((p) => p.value));
  const total = points.reduce((sum, p) => sum + p.value, 0);
  const peak = Math.max(...points.map((p) => p.value));

  if (points.length === 0) {
    return (
      <div className="min-h-[12rem] rounded-2xl border border-dashed border-[rgb(136_139_141_/_0.35)] p-4">
        <h3 className="mb-2 font-medium text-[#00313C]">{title}</h3>
        <p className="text-sm text-[#63666A]">No data for this period.</p>
      </div>
    );
  }

  if (total <= 0) {
    return (
      <div className="min-h-[12rem] rounded-2xl border border-dashed border-[rgb(136_139_141_/_0.35)] p-4">
        <h3 className="mb-2 font-medium text-[#00313C]">{title}</h3>
        <p className="text-sm text-[#63666A]">No litres or kg recorded in this range yet.</p>
        <div className="mt-3 flex h-24 items-end gap-1">
          {points.map((p) => (
            <div key={p.label} className="flex min-w-[1.75rem] flex-1 flex-col items-center justify-end">
              <div className="h-1 w-full max-w-7 rounded-full bg-[#E5E8EA]" />
              <span className="mt-1 text-[9px] text-[#63666A]">{p.label}</span>
            </div>
          ))}
        </div>
      </div>
    );
  }

  const formatBarValue = (value: number) => {
    if (value <= 0) {
      return "";
    }
    const rounded = Math.round(value * 10) / 10;
    return `${rounded}${unitSuffix}`;
  };

  return (
    <div className="min-h-[12rem] rounded-2xl border border-[rgb(136_139_141_/_0.2)] bg-white p-4">
      <div className="mb-1 flex flex-wrap items-baseline justify-between gap-2">
        <h3 className="font-medium text-[#00313C]">{title}</h3>
        <p className="text-xs text-[#63666A]">
          Peak <span className="font-semibold text-[#00313C]">{formatBarValue(peak)}</span>
        </p>
      </div>
      <div className="overflow-x-auto pb-1" role="img" aria-label={title}>
        <div className="flex min-w-full items-end gap-1.5 pt-2" style={{ minHeight: "10.5rem" }}>
          {points.map((p) => {
            const barMaxPx = 120;
            const barHeight = p.value > 0 ? Math.max(10, Math.round((p.value / max) * barMaxPx)) : 4;
            return (
              <div
                key={`${p.label}-${p.value}`}
                className="flex min-w-[2.5rem] flex-1 flex-col items-center justify-end"
              >
                <span className="mb-1 min-h-[1.25rem] text-center text-[9px] font-semibold leading-tight text-[#00313C]">
                  {formatBarValue(p.value)}
                </span>
                <div
                  className="w-full max-w-9 rounded-t-md"
                  style={{
                    height: `${barHeight}px`,
                    backgroundColor: color,
                    opacity: p.value > 0 ? 1 : 0.3,
                  }}
                  title={`${p.label}: ${formatBarValue(p.value) || "0"}`}
                />
                <span className="mt-1 w-full truncate text-center text-[9px] text-[#63666A]" title={p.label}>
                  {p.label}
                </span>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}

export function LineAreaChart({
  title,
  points,
  color = chartColors.milk,
}: {
  title: string;
  points: { label: string; value: number }[];
  color?: string;
}) {
  if (points.length === 0) {
    return (
      <div>
        <h3 className="mb-3 font-medium text-[#00313C]">{title}</h3>
        <p className="text-sm text-[#63666A]">No data for chart.</p>
      </div>
    );
  }
  const max = Math.max(1, ...points.map((p) => p.value));
  const width = 100;
  const height = 48;
  const coords = points.map((p, i) => {
    const x = points.length <= 1 ? width / 2 : (i / (points.length - 1)) * width;
    const y = height - (p.value / max) * (height - 4);
    return `${x},${y}`;
  });
  const polyline = coords.join(" ");
  const area = `${coords[0]?.split(",")[0] ?? 0},${height} ${polyline} ${coords[coords.length - 1]?.split(",")[0] ?? width},${height}`;

  return (
    <div>
      <h3 className="mb-3 font-medium text-[#00313C]">{title}</h3>
      <svg viewBox={`0 0 ${width} ${height}`} className="h-32 w-full" role="img" aria-label={title}>
        <polygon points={area} fill={chartColors.milkSoft} />
        <polyline points={polyline} fill="none" stroke={color} strokeWidth="1.5" strokeLinejoin="round" />
      </svg>
      <div className="mt-1 flex justify-between text-[10px] text-[#63666A]">
        <span>{points[0]?.label}</span>
        <span>{points[points.length - 1]?.label}</span>
      </div>
    </div>
  );
}

export function DonutChart({
  title,
  slices,
}: {
  title: string;
  slices: { key: string; value: number; color: string; label?: string }[];
}) {
  const total = slices.reduce((sum, s) => sum + s.value, 0);
  if (total <= 0) {
    return (
      <div>
        <h3 className="mb-2 font-medium text-[#00313C]">{title}</h3>
        <p className="text-sm text-[#63666A]">No data yet.</p>
      </div>
    );
  }
  let cursor = 0;
  const gradient = slices
    .map((s) => {
      const pct = (s.value / total) * 100;
      const start = cursor;
      cursor += pct;
      return `${s.color} ${start}% ${cursor}%`;
    })
    .join(", ");

  return (
    <div>
      <h3 className="mb-3 font-medium text-[#00313C]">{title}</h3>
      <div className="relative mx-auto h-36 w-36">
        <div
          className="absolute inset-0 rounded-full"
          style={{ background: `conic-gradient(${gradient})` }}
          role="img"
          aria-label={title}
        />
        <div className="absolute inset-[28%] rounded-full bg-white" />
      </div>
      <ul className="mt-4 space-y-1.5 text-sm">
        {slices.map((s) => (
          <li key={s.key} className="flex items-center justify-between gap-2">
            <span className="flex items-center gap-2 text-[#63666A]">
              <span className="h-2 w-2 rounded-full" style={{ backgroundColor: s.color }} />
              {s.label ?? (displayLabel(s.key) !== s.key ? displayLabel(s.key) : s.key)}
            </span>
            <span className="font-medium text-[#00313C]">{s.value}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

export function HorizontalBars({
  title,
  items,
}: {
  title: string;
  items: { key: string; value: number; label: string }[];
}) {
  const max = Math.max(1, ...items.map((i) => i.value));
  return (
    <div>
      <h3 className="mb-3 font-medium text-[#00313C]">{title}</h3>
      <ul className="space-y-3">
        {items.map((item) => {
          const color = categoryColors[item.key] ?? chartColors.other;
          const width = (item.value / max) * 100;
          return (
            <li key={item.key}>
              <div className="mb-1 flex justify-between text-xs text-[#63666A]">
                <span>{item.label}</span>
                <span className="font-medium text-[#00313C]">{formatInr(String(item.value))}</span>
              </div>
              <div className="h-2.5 overflow-hidden rounded-full bg-[#F4F7F8]">
                <div className="h-full rounded-full" style={{ width: `${width}%`, backgroundColor: color }} />
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

export function KpiCard({
  label,
  value,
  sub,
  accent,
}: {
  label: string;
  value: string;
  sub?: string;
  accent: string;
}) {
  return (
    <div className="surface-card rounded-2xl border-l-4 p-4" style={{ borderLeftColor: accent }}>
      <p className="text-xs font-medium uppercase tracking-wide text-[#63666A]">{label}</p>
      <p className="mt-1 font-serif text-2xl text-[#00313C]">{value}</p>
      {sub ? <p className="mt-1 text-xs text-[#63666A]">{sub}</p> : null}
    </div>
  );
}
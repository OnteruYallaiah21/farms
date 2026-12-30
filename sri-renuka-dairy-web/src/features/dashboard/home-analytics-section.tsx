"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";

import {
  DonutChart,
  GroupedBarChart,
  HorizontalBars,
  KpiCard,
  LineAreaChart,
  firstDayMonthsBefore,
  formatFarmDate,
  formatInr,
  formatMonthLabel,
} from "@/components/report-charts";
import { PythonChartImage } from "@/components/python-chart-image";
import { LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { ChartVisualsResponse, ReportAnalytics, ReportMonthAnalytics, ReportOverview } from "@/lib/api/types";
import { billStatusColors, chartColors } from "@/lib/reports/chart-colors";
import { displayLabel } from "@/lib/labels";

const MONTH_OPTIONS = [3, 6, 12] as const;
type RangePreset = (typeof MONTH_OPTIONS)[number] | "custom";

type CustomRange = { from: string; to: string };

function analyticsQueryPath(preset: RangePreset, custom: CustomRange | null): string | null {
  if (preset === "custom") {
    if (!custom?.from || !custom.to) {
      return null;
    }
    return `reports/analytics?from=${encodeURIComponent(custom.from)}&to=${encodeURIComponent(custom.to)}`;
  }
  return `reports/analytics?months=${preset}`;
}

const ALL_SERIES = [
  { key: "milk", label: "Milk (L)", color: chartColors.milk },
  { key: "sales", label: "Sales (₹)", color: chartColors.sales },
  { key: "expense", label: "Expenses (₹)", color: chartColors.expense },
] as const;

function parseNum(value: string | undefined): number {
  if (!value) {
    return 0;
  }
  const n = Number.parseFloat(value);
  return Number.isFinite(n) ? n : 0;
}

function AnalyticsRangeControls({
  rangePreset,
  onSelectPreset,
  onSelectCustom,
  customDraft,
  onCustomDraftChange,
  onApplyCustom,
  farmDate,
}: {
  rangePreset: RangePreset;
  onSelectPreset: (n: (typeof MONTH_OPTIONS)[number]) => void;
  onSelectCustom: () => void;
  customDraft: CustomRange;
  onCustomDraftChange: (value: CustomRange) => void;
  onApplyCustom: () => void;
  farmDate: string;
}) {
  const customInvalid =
    Boolean(customDraft.from && customDraft.to) && customDraft.from > customDraft.to;

  return (
    <div className="flex flex-col items-end gap-2">
      <div className="flex flex-wrap items-center justify-end gap-2">
        <span className="text-xs font-medium uppercase tracking-wide text-[#63666A]">Range</span>
        {MONTH_OPTIONS.map((n) => (
          <button
            key={n}
            type="button"
            onClick={() => onSelectPreset(n)}
            className={`rounded-full px-3 py-1.5 text-sm font-medium transition ${
              rangePreset === n ? "bg-[#00B2A9] text-white" : "bg-[#F4F7F8] text-[#00313C] hover:bg-[#E6F9F7]"
            }`}
          >
            {n} mo
          </button>
        ))}
        <button
          type="button"
          onClick={onSelectCustom}
          className={`rounded-full px-3 py-1.5 text-sm font-medium transition ${
            rangePreset === "custom" ? "bg-[#00B2A9] text-white" : "bg-[#F4F7F8] text-[#00313C] hover:bg-[#E6F9F7]"
          }`}
        >
          Custom
        </button>
      </div>
      {rangePreset === "custom" ? (
        <div className="flex flex-wrap items-end justify-end gap-2">
          <label className="text-xs text-[#63666A]">
            From
            <input
              type="date"
              className="form-control mt-0.5 block text-sm"
              value={customDraft.from}
              max={customDraft.to || farmDate || undefined}
              onChange={(event) => onCustomDraftChange({ ...customDraft, from: event.target.value })}
            />
          </label>
          <label className="text-xs text-[#63666A]">
            To
            <input
              type="date"
              className="form-control mt-0.5 block text-sm"
              value={customDraft.to}
              min={customDraft.from || undefined}
              max={farmDate || undefined}
              onChange={(event) => onCustomDraftChange({ ...customDraft, to: event.target.value })}
            />
          </label>
          <button
            type="button"
            disabled={!customDraft.from || !customDraft.to || customInvalid}
            onClick={onApplyCustom}
            className="btn btn-primary rounded-full px-4 py-1.5 text-sm disabled:opacity-50"
          >
            Apply
          </button>
        </div>
      ) : null}
    </div>
  );
}

export function HomeAnalyticsSection({ overview }: { overview: ReportOverview | undefined }) {
  const [rangePreset, setRangePreset] = useState<RangePreset>(6);
  const [customDraft, setCustomDraft] = useState<CustomRange>({ from: "", to: "" });
  const [customApplied, setCustomApplied] = useState<CustomRange | null>(null);
  const [seriesOn, setSeriesOn] = useState<Record<string, boolean>>({ milk: true, sales: true, expense: true });
  const [selectedMonth, setSelectedMonth] = useState<string | undefined>();

  const farmDate = overview?.farm_date ?? "";

  useEffect(() => {
    if (rangePreset !== "custom" || !farmDate || (customDraft.from && customDraft.to)) {
      return;
    }
    setCustomDraft({
      from: firstDayMonthsBefore(farmDate, 6),
      to: farmDate,
    });
  }, [rangePreset, farmDate, customDraft.from, customDraft.to]);

  useEffect(() => {
    if (rangePreset !== "custom" || customApplied || !customDraft.from || !customDraft.to) {
      return;
    }
    if (customDraft.from > customDraft.to) {
      return;
    }
    setCustomApplied({ from: customDraft.from, to: customDraft.to });
  }, [rangePreset, customDraft, customApplied]);

  const analyticsPath = analyticsQueryPath(
    rangePreset,
    rangePreset === "custom" ? customApplied : null,
  );
  const visualsPath =
    analyticsPath?.replace("reports/analytics", "reports/chart-visuals") ?? null;

  const analytics = useQuery({
    queryKey: ["reports", "analytics", rangePreset, customApplied],
    enabled: Boolean(analyticsPath),
    queryFn: () => clientRequest<ReportAnalytics>(backendPath(analyticsPath!)),
  });

  const chartVisuals = useQuery({
    queryKey: ["reports", "chart-visuals", rangePreset, customApplied],
    enabled: Boolean(visualsPath),
    queryFn: () => clientRequest<ChartVisualsResponse>(backendPath(visualsPath!)),
  });

  const py = chartVisuals.data?.data;
  const usePythonCharts = py?.engine === "python" && Object.keys(py.charts ?? {}).length > 0;

  const monthKeys = useMemo(() => analytics.data?.data.months.map((m) => m.month) ?? [], [analytics.data]);
  const monthMap = useMemo(() => {
    const map = new Map<string, ReportMonthAnalytics>();
    for (const row of analytics.data?.data.months ?? []) {
      map.set(row.month, row);
    }
    return map;
  }, [analytics.data]);

  useEffect(() => {
    if (monthKeys.length === 0) {
      return;
    }
    setSelectedMonth((current) => (current && monthKeys.includes(current) ? current : monthKeys[monthKeys.length - 1]));
  }, [monthKeys]);

  const visibleSeries = ALL_SERIES.filter((s) => seriesOn[s.key]);

  const dailyPoints = useMemo(() => {
    return (analytics.data?.data.daily_milk ?? []).map((p) => ({
      label: p.date.slice(5),
      value: parseNum(p.litres),
    }));
  }, [analytics.data]);

  const expenseBars = useMemo(() => {
    return Object.entries(analytics.data?.data.expense_by_category ?? {})
      .map(([key, val]) => ({
        key,
        value: parseNum(val),
        label: displayLabel(key) !== key ? displayLabel(key) : key,
      }))
      .filter((i) => i.value > 0)
      .sort((a, b) => b.value - a.value);
  }, [analytics.data]);

  const billSlices = useMemo(() => {
    return Object.entries(analytics.data?.data.bills_by_status ?? {}).map(([key, value]) => ({
      key,
      value,
      color: billStatusColors[key] ?? chartColors.other,
      label: displayLabel(key),
    }));
  }, [analytics.data]);

  const herdSlices = useMemo(() => {
    if (!overview) {
      return [];
    }
    return [
      { key: "BUFFALO", value: overview.buffalo_animals, color: chartColors.buffalo, label: "Barre (బర్రు)" },
      { key: "CATTLE", value: overview.cattle_animals, color: chartColors.cattle, label: displayLabel("CATTLE") },
    ].filter((s) => s.value > 0);
  }, [overview]);

  const selectedRow = selectedMonth ? monthMap.get(selectedMonth) : undefined;
  const rangeStart = analytics.data?.data.range_start;
  const rangeEnd = analytics.data?.data.range_end;

  const monthPeriodLabel = (row: ReportMonthAnalytics | undefined): string => {
    if (!row?.month_start || !row.month_end) {
      return "";
    }
    return `${formatFarmDate(row.month_start)} – ${formatFarmDate(row.month_end)}`;
  };

  function selectPreset(n: (typeof MONTH_OPTIONS)[number]) {
    setRangePreset(n);
    setCustomApplied(null);
  }

  function applyCustomRange() {
    if (!customDraft.from || !customDraft.to || customDraft.from > customDraft.to) {
      return;
    }
    setCustomApplied({ from: customDraft.from, to: customDraft.to });
  }

  function selectCustom() {
    setRangePreset("custom");
  }

  if (analytics.isLoading) {
    return (
      <section className="space-y-3">
        <h2 className="font-serif text-2xl text-[#00313C]">Trends &amp; analytics</h2>
        <LoadingPanel message="Loading charts…" />
      </section>
    );
  }

  if (analytics.isError) {
    return null;
  }

  return (
    <section className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="section-kicker">Interactive visuals</p>
          <h2 className="font-serif text-2xl text-[#00313C]">Trends &amp; analytics</h2>
          <p className="mt-1 text-sm text-[#63666A]">
            {usePythonCharts
              ? "Colour charts rendered with pandas and matplotlib (litres and ₹ on correct scales)."
              : "Tap a month on the chart to inspect milk, sales, and expenses for that calendar month."}
          </p>
          {rangeStart && rangeEnd ? (
            <p className="mt-2 text-sm font-medium text-[#00313C]">
              Analysis period: {formatFarmDate(rangeStart)} – {formatFarmDate(rangeEnd)}
            </p>
          ) : null}
          {selectedRow && monthPeriodLabel(selectedRow) ? (
            <p className="mt-1 text-xs text-[#63666A]">
              Selected month ({formatMonthLabel(selectedMonth ?? "")}): {monthPeriodLabel(selectedRow)}
            </p>
          ) : null}
        </div>
        <AnalyticsRangeControls
          rangePreset={rangePreset}
          onSelectPreset={selectPreset}
          onSelectCustom={selectCustom}
          customDraft={customDraft}
          onCustomDraftChange={setCustomDraft}
          onApplyCustom={applyCustomRange}
          farmDate={farmDate}
        />
      </div>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard label="Milk today (L)" value={overview?.milk_today_litres ?? "0"} accent={chartColors.milk} />
        <KpiCard
          label={selectedMonth ? `${formatMonthLabel(selectedMonth)} milk (L)` : "Month milk (L)"}
          value={selectedRow?.milk_litres ?? "0"}
          accent={chartColors.milk}
        />
        <KpiCard
          label={selectedMonth ? `${formatMonthLabel(selectedMonth)} sales` : "Month sales"}
          value={formatInr(selectedRow?.sales_inr ?? "0")}
          accent={chartColors.sales}
        />
        <KpiCard
          label={selectedMonth ? `${formatMonthLabel(selectedMonth)} expenses` : "Month expenses"}
          value={formatInr(selectedRow?.expenses_inr ?? "0")}
          accent={chartColors.expense}
        />
      </div>

      <div className="surface-card rounded-[1.6rem] p-5">
        {usePythonCharts ? (
          <>
            <h3 className="mb-3 font-medium text-[#00313C]">Monthly milk · sales · expenses</h3>
            <PythonChartImage title="Monthly milk sales and expenses" base64Png={py?.charts.monthly_milk_sales_expense} />
            <div className="mt-4 flex flex-wrap gap-2">
              {monthKeys.map((month) => (
                <button
                  key={month}
                  type="button"
                  onClick={() => setSelectedMonth(month)}
                  className={`rounded-full px-3 py-1 text-xs font-medium ${
                    selectedMonth === month ? "bg-[#00B2A9] text-white" : "bg-[#F4F7F8] text-[#00313C]"
                  }`}
                >
                  {formatMonthLabel(month)}
                </button>
              ))}
            </div>
          </>
        ) : (
          <>
            <div className="mb-4 flex flex-wrap items-center gap-2">
              <span className="text-xs font-medium uppercase tracking-wide text-[#63666A]">Show</span>
              {ALL_SERIES.map((s) => {
                const on = seriesOn[s.key];
                return (
                  <button
                    key={s.key}
                    type="button"
                    onClick={() => setSeriesOn((prev) => ({ ...prev, [s.key]: !prev[s.key] }))}
                    className={`flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition ${
                      on ? "border-transparent text-white" : "border-[rgb(136_139_141_/_0.35)] bg-white text-[#63666A]"
                    }`}
                    style={on ? { backgroundColor: s.color } : undefined}
                  >
                    {s.label}
                  </button>
                );
              })}
            </div>
            <GroupedBarChart
              title="Monthly milk · sales · expenses"
              months={monthKeys}
              series={visibleSeries.length > 0 ? [...visibleSeries] : [...ALL_SERIES]}
              selectedMonth={selectedMonth}
              onSelectMonth={setSelectedMonth}
              getValue={(month, key) => {
                const row = monthMap.get(month);
                if (!row) {
                  return 0;
                }
                if (key === "milk") {
                  return parseNum(row.milk_litres);
                }
                if (key === "sales") {
                  return parseNum(row.sales_inr);
                }
                return parseNum(row.expenses_inr);
              }}
            />
          </>
        )}
        <p className="mt-3 flex flex-wrap gap-4 text-xs text-[#63666A]">
          <Link href="/milk-management?tab=milk" className="link-contact font-medium">
            Milk management
          </Link>
          <Link href="/finance#milk-sales" className="link-contact font-medium">
            Milk sales
          </Link>
          <Link href="/inventory" className="link-contact font-medium">
            Purchase bills
          </Link>
          <Link href="/finance" className="link-contact font-medium">
            Finance &amp; approvals
          </Link>
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <div className="surface-card rounded-[1.6rem] p-5">
          {usePythonCharts ? (
            <PythonChartImage title="Daily milk last 30 days" base64Png={py?.charts.daily_milk} />
          ) : (
            <LineAreaChart
              title={
                rangeStart && rangeEnd
                  ? `Daily milk (${formatFarmDate(rangeStart)} – ${formatFarmDate(rangeEnd)}, last 30 days)`
                  : "Daily milk — last 30 days (L)"
              }
              points={dailyPoints}
            />
          )}
        </div>
        <div className="grid gap-6 sm:grid-cols-2">
          <div className="surface-card rounded-[1.6rem] p-5">
            <DonutChart title="Herd by species" slices={herdSlices} />
          </div>
          <div className="surface-card rounded-[1.6rem] p-5">
            {usePythonCharts ? (
              <PythonChartImage title="Operating bills by status" base64Png={py?.charts.bills_by_status} />
            ) : (
              <DonutChart title="Operating bills by status" slices={billSlices} />
            )}
          </div>
        </div>
      </div>

      <div className="surface-card rounded-[1.6rem] p-5">
        {usePythonCharts ? (
          <PythonChartImage title="Approved expenses by category" base64Png={py?.charts.expense_by_category} />
        ) : (
          <HorizontalBars title="Approved expenses by category" items={expenseBars} />
        )}
      </div>
    </section>
  );
}
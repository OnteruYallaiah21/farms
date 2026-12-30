"use client";

import { useQuery } from "@tanstack/react-query";
import { CalendarDays, ChevronLeft, ChevronRight, Droplets, Milk } from "lucide-react";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";

import { ColoredIconBadge } from "@/components/colored-icon-badge";
import { PythonChartImage } from "@/components/python-chart-image";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { LineAreaChart, YieldPeriodBarChart } from "@/components/report-charts";
import { LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { ChartVisualsResponse, MilkEntry, MilkYieldReport } from "@/lib/api/types";
import { chartColors } from "@/lib/reports/chart-colors";
import { displayLabel } from "@/lib/labels";

const PERIODS = [
  { id: "day", label: "Day" },
  { id: "week", label: "Week" },
  { id: "month", label: "Month" },
  { id: "year", label: "Year" },
] as const;

type PeriodId = (typeof PERIODS)[number]["id"];

function parseNum(value: string | undefined): number {
  if (!value) {
    return 0;
  }
  const n = Number.parseFloat(value);
  return Number.isFinite(n) ? n : 0;
}

function addToAnchor(period: PeriodId, anchor: string, delta: number): string {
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

function periodCaption(period: PeriodId, data: MilkYieldReport | undefined): string {
  if (!data) {
    return "";
  }
  if (period === "day") {
    return data.anchor_date;
  }
  if (period === "year") {
    return data.anchor_date.slice(0, 4);
  }
  return `${data.range_start} — ${data.range_end}`;
}

export function HomeMilkYieldSection({ farmDate }: { farmDate: string | undefined }) {
  const today = farmDate ?? new Date().toISOString().slice(0, 10);
  const [period, setPeriod] = useState<PeriodId>("day");
  const [anchor, setAnchor] = useState(today);

  useEffect(() => {
    if (farmDate) {
      setAnchor(farmDate);
    }
  }, [farmDate]);

  const yieldQuery = useQuery({
    queryKey: ["reports", "milk-yield", period, anchor],
    enabled: Boolean(anchor),
    queryFn: () =>
      clientRequest<MilkYieldReport>(
        backendPath(`reports/milk-yield?period=${period}&date=${encodeURIComponent(anchor)}`),
      ),
  });

  const listDate = period === "day" ? (yieldQuery.data?.data.anchor_date ?? anchor) : "";
  const entriesQuery = useQuery({
    queryKey: ["milk-entries", listDate, "yield-day"],
    enabled: period === "day" && Boolean(listDate),
    queryFn: () =>
      clientRequest<MilkEntry[]>(
        backendPath(`milk-entries?farm_date=${listDate}&page=1&page_size=100`),
      ),
  });

  const yieldVisuals = useQuery({
    queryKey: ["reports", "milk-yield-visual", period, anchor],
    enabled: Boolean(anchor) && !yieldQuery.isLoading,
    queryFn: () =>
      clientRequest<ChartVisualsResponse>(
        backendPath(
          `reports/milk-yield-visual?period=${period}&date=${encodeURIComponent(anchor)}`,
        ),
      ),
  });

  const data = yieldQuery.data?.data;
  const pyChart = yieldVisuals.data?.data;
  const usePythonYield =
    pyChart?.engine === "python" && Boolean(pyChart.charts?.milk_yield);
  const chartPoints = useMemo(
    () =>
      (data?.buckets ?? []).map((b) => ({
        label: b.label,
        value: parseNum(b.litres),
      })),
    [data],
  );

  const canGoNext = anchor < today;

  return (
    <section className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="flex items-center gap-2 font-serif text-2xl text-[#00313C]">
            <ColoredIconBadge icon={Milk} colors={moduleIconColors.milk} size={18} className="h-10 w-10" rounded="full" />
            Milk information
          </h2>
          <p className="mt-1 text-sm text-[#63666A]">Day-wise date or weekly, monthly, and yearly milk yield on the farm.</p>
        </div>
        <Link href="/milk-management?tab=milk" className="link-contact text-sm font-medium">
          Open milk management
        </Link>
      </div>

      <div className="surface-card rounded-[1.6rem] p-5">
        <div className="flex flex-wrap items-center gap-2">
          {PERIODS.map((p) => (
            <button
              key={p.id}
              type="button"
              onClick={() => setPeriod(p.id)}
              className={`rounded-full px-4 py-2 text-sm font-medium transition ${
                period === p.id ? "bg-[#00B2A9] text-white" : "bg-[#F4F7F8] text-[#00313C] hover:bg-[#E6F9F7]"
              }`}
            >
              {p.label}
            </button>
          ))}
        </div>

        <div className="mt-4 flex flex-wrap items-center gap-3">
          <button
            type="button"
            aria-label="Previous period"
            onClick={() => setAnchor((a) => addToAnchor(period, a, -1))}
            className="inline-flex h-10 w-10 items-center justify-center rounded-full border border-[rgb(136_139_141_/_0.35)] text-[#00313C] hover:bg-[#F4F7F8]"
          >
            <ChevronLeft size={18} />
          </button>
          {period === "day" || period === "week" ? (
            <label className="flex items-center gap-2 text-sm text-[#63666A]">
              <CalendarDays size={16} className="text-[#00B2A9]" aria-hidden="true" />
              <input
                type="date"
                value={anchor}
                max={today}
                onChange={(e) => setAnchor(e.target.value)}
                className="rounded-lg border border-[rgb(136_139_141_/_0.35)] px-3 py-2 text-[#00313C]"
              />
            </label>
          ) : period === "month" ? (
            <label className="flex items-center gap-2 text-sm text-[#63666A]">
              <CalendarDays size={16} className="text-[#00B2A9]" aria-hidden="true" />
              <input
                type="month"
                value={anchor.slice(0, 7)}
                max={today.slice(0, 7)}
                onChange={(e) => setAnchor(`${e.target.value}-01`)}
                className="rounded-lg border border-[rgb(136_139_141_/_0.35)] px-3 py-2 text-[#00313C]"
              />
            </label>
          ) : (
            <label className="flex items-center gap-2 text-sm text-[#63666A]">
              <span>Year</span>
              <input
                type="number"
                min={2000}
                max={today.slice(0, 4)}
                value={anchor.slice(0, 4)}
                onChange={(e) => setAnchor(`${e.target.value}-01-01`)}
                className="w-24 rounded-lg border border-[rgb(136_139_141_/_0.35)] px-3 py-2 text-[#00313C]"
              />
            </label>
          )}
          {period === "week" ? (
            <p className="text-sm text-[#63666A]">Week: {periodCaption(period, data)}</p>
          ) : null}
          <button
            type="button"
            aria-label="Next period"
            disabled={!canGoNext}
            onClick={() => setAnchor((a) => addToAnchor(period, a, 1))}
            className="inline-flex h-10 w-10 items-center justify-center rounded-full border border-[rgb(136_139_141_/_0.35)] text-[#00313C] hover:bg-[#F4F7F8] disabled:opacity-40"
          >
            <ChevronRight size={18} />
          </button>
          <button
            type="button"
            onClick={() => setAnchor(today)}
            className="rounded-full bg-[#F4F7F8] px-3 py-2 text-xs font-medium text-[#00313C] hover:bg-[#E6F9F7]"
          >
            Today
          </button>
        </div>

        {yieldQuery.isLoading ? (
          <div className="mt-6">
            <LoadingPanel message="Loading milk yield…" />
          </div>
        ) : yieldQuery.isError ? (
          <p className="mt-6 text-sm text-[#E85D4C]">Could not load milk yield for this period.</p>
        ) : (
          <>
            <div className="mt-6 grid gap-4 sm:grid-cols-2">
              <div className="flex items-start gap-3 rounded-2xl bg-[#E6F9F7] p-4">
                <span className="inline-flex h-10 w-10 items-center justify-center rounded-full bg-white text-[#00B2A9]">
                  <Droplets size={18} aria-hidden="true" />
                </span>
                <span>
                  <p className="text-xs uppercase tracking-wide text-[#63666A]">Total yield (L)</p>
                  <p className="font-serif text-3xl text-[#00313C]">{data?.total_litres ?? "0"}</p>
                  <p className="text-xs text-[#63666A]">{data?.total_entries ?? 0} milk entries</p>
                </span>
              </div>
              <div className="rounded-2xl border border-[rgb(136_139_141_/_0.2)] p-4">
                {usePythonYield ? (
                  <PythonChartImage title="Milk yield chart" base64Png={pyChart?.charts.milk_yield} />
                ) : period === "day" ? (
                  <LineAreaChart title="Morning vs evening (L)" points={chartPoints} color={chartColors.milk} />
                ) : (
                  <YieldPeriodBarChart
                    title={
                      period === "year" ? "Monthly yield (L)" : "Daily yield in range (L)"
                    }
                    points={chartPoints}
                    color={chartColors.milk}
                    unitSuffix=" L"
                  />
                )}
              </div>
            </div>

            {period === "day" ? (
              <div className="mt-6 overflow-hidden rounded-2xl border border-[rgb(136_139_141_/_0.2)]">
                <div className="flex items-center gap-2 border-b border-[rgb(136_139_141_/_0.2)] px-4 py-3">
                  <Milk size={18} className="text-[#00B2A9]" aria-hidden="true" />
                  <h3 className="font-medium text-[#00313C]">Milk by animal — {listDate}</h3>
                </div>
                {entriesQuery.isLoading ? (
                  <p className="px-4 py-4 text-sm text-[#63666A]">Loading milk records…</p>
                ) : (entriesQuery.data?.data ?? []).length === 0 ? (
                  <p className="px-4 py-4 text-sm text-[#63666A]">No milk recorded for this date.</p>
                ) : (
                  <div className="table-scroll">
                    <table className="min-w-full text-left text-sm">
                      <thead className="bg-[#F4F7F8] text-[#63666A]">
                        <tr>
                          <th className="px-4 py-3 font-medium">Animal</th>
                          <th className="px-4 py-3 font-medium">Session</th>
                          <th className="px-4 py-3 font-medium">Milk</th>
                          <th className="px-4 py-3 font-medium">Fat</th>
                          <th className="px-4 py-3 font-medium">Status</th>
                        </tr>
                      </thead>
                      <tbody>
                        {(entriesQuery.data?.data ?? []).map((entry) => (
                          <tr key={entry.id} className="border-t border-[rgb(136_139_141_/_0.15)]">
                            <td className="px-4 py-3">
                              <Link
                                className="font-medium text-[#00313C] underline-offset-2 hover:underline"
                                href={`/animals/${entry.animal_id}`}
                              >
                                {entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}
                              </Link>
                            </td>
                            <td className="px-4 py-3">{displayLabel(entry.session)}</td>
                            <td className="px-4 py-3">{entry.quantity_litres ? `${entry.quantity_litres} L` : "—"}</td>
                            <td className="px-4 py-3">{entry.fat_percent ? `${entry.fat_percent}%` : "—"}</td>
                            <td className="px-4 py-3">{displayLabel(entry.status)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </div>
            ) : null}
          </>
        )}
      </div>
    </section>
  );
}
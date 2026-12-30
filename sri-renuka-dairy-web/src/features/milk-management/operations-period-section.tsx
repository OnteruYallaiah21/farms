"use client";

import { useQuery } from "@tanstack/react-query";
import { CalendarDays, ChevronLeft, ChevronRight, Droplets, Wheat } from "lucide-react";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import type { LucideIcon } from "lucide-react";

import { YieldPeriodBarChart } from "@/components/report-charts";
import { LoadingPanel } from "@/components/status-panel";
import {
  OPERATION_PERIODS,
  addToOperationAnchor,
  operationPeriodCaption,
  type OperationPeriodId,
} from "@/lib/operations-period";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { FeedEntry, FeedYieldReport, MilkEntry, MilkYieldReport } from "@/lib/api/types";
import { chartColors } from "@/lib/reports/chart-colors";
import { displayLabel } from "@/lib/labels";

function parseNum(value: string | undefined): number {
  if (!value) {
    return 0;
  }
  const n = Number.parseFloat(value);
  return Number.isFinite(n) ? n : 0;
}

type Kind = "milk" | "feed";

export function OperationsPeriodSection({
  kind,
  farmDate,
  heading,
  description,
}: {
  kind: Kind;
  farmDate: string | undefined;
  heading: string;
  description: string;
}) {
  const today = farmDate ?? new Date().toISOString().slice(0, 10);
  const [period, setPeriod] = useState<OperationPeriodId>("day");
  const [anchor, setAnchor] = useState(today);
  const Icon: LucideIcon = kind === "milk" ? Droplets : Wheat;
  const accent = kind === "milk" ? chartColors.milk : chartColors.feed;

  useEffect(() => {
    if (farmDate) {
      setAnchor(farmDate);
    }
  }, [farmDate]);

  const milkYieldQuery = useQuery({
    queryKey: ["reports", "milk-yield", period, anchor],
    enabled: kind === "milk" && Boolean(anchor),
    queryFn: () =>
      clientRequest<MilkYieldReport>(
        backendPath(`reports/milk-yield?period=${period}&date=${encodeURIComponent(anchor)}`),
      ),
  });

  const feedYieldQuery = useQuery({
    queryKey: ["reports", "feed-yield", period, anchor],
    enabled: kind === "feed" && Boolean(anchor),
    queryFn: () =>
      clientRequest<FeedYieldReport>(
        backendPath(`reports/feed-yield?period=${period}&date=${encodeURIComponent(anchor)}`),
      ),
  });

  const yieldQuery = kind === "milk" ? milkYieldQuery : feedYieldQuery;
  const milkData = milkYieldQuery.data?.data;
  const feedData = feedYieldQuery.data?.data;
  const rangeStart = milkData?.range_start ?? feedData?.range_start;
  const rangeEnd = milkData?.range_end ?? feedData?.range_end;
  const anchorDate = milkData?.anchor_date ?? feedData?.anchor_date;
  const listDate = period === "day" ? (anchorDate ?? anchor) : "";

  const milkList = useQuery({
    queryKey: ["milk-entries", listDate, "period-day"],
    enabled: kind === "milk" && period === "day" && Boolean(listDate),
    queryFn: () =>
      clientRequest<MilkEntry[]>(backendPath(`milk-entries?farm_date=${listDate}&page=1&page_size=100`)),
  });

  const feedList = useQuery({
    queryKey: ["feed-entries", listDate, "period-day"],
    enabled: kind === "feed" && period === "day" && Boolean(listDate),
    queryFn: () =>
      clientRequest<FeedEntry[]>(backendPath(`feed-entries?farm_date=${listDate}&page=1&page_size=100`)),
  });

  const chartPoints = useMemo(() => {
    if (kind === "milk") {
      return (milkData?.buckets ?? []).map((b) => ({ label: b.label, value: parseNum(b.litres) }));
    }
    return (feedData?.buckets ?? []).map((b) => ({ label: b.label, value: parseNum(b.kilograms) }));
  }, [kind, milkData, feedData]);

  const totalLabel = kind === "milk" ? milkData?.total_litres ?? "0" : feedData?.total_kg ?? "0";
  const totalUnit = kind === "milk" ? "L" : "kg";
  const totalEntries = milkData?.total_entries ?? feedData?.total_entries ?? 0;
  const canGoNext = anchor < today;

  const chartTitle =
    period === "day"
      ? kind === "milk"
        ? "Morning vs evening (L)"
        : "Morning vs evening (kg)"
      : period === "year"
        ? kind === "milk"
          ? "Monthly yield (L)"
          : "Monthly feed (kg)"
        : kind === "milk"
          ? "Daily yield in range (L)"
          : "Daily feed in range (kg)";

  return (
    <div className="surface-card space-y-4 rounded-[1.6rem] p-5">
      <div>
        <h3 className="text-lg font-medium text-[#00313C]">{heading}</h3>
        <p className="mt-1 text-sm text-[#63666A]">{description}</p>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        {OPERATION_PERIODS.map((p) => (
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

      <div className="flex flex-wrap items-center gap-3">
        <button
          type="button"
          aria-label="Previous period"
          onClick={() => setAnchor((a) => addToOperationAnchor(period, a, -1))}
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
        {period === "week" || period === "month" || period === "year" ? (
          <p className="text-sm text-[#63666A]">
            {operationPeriodCaption(period, rangeStart, rangeEnd, anchorDate)}
          </p>
        ) : null}
        <button
          type="button"
          aria-label="Next period"
          disabled={!canGoNext}
          onClick={() => setAnchor((a) => addToOperationAnchor(period, a, 1))}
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
        <LoadingPanel message={kind === "milk" ? "Loading milk totals…" : "Loading feed totals…"} />
      ) : yieldQuery.isError ? (
        <p className="text-sm text-[#E85D4C]">Could not load {kind} totals for this period.</p>
      ) : (
        <>
          <div className="grid gap-4 lg:grid-cols-2">
            <div className="flex items-start gap-3 rounded-2xl bg-[#E6F9F7] p-4">
              <span
                className="inline-flex h-10 w-10 items-center justify-center rounded-full bg-white"
                style={{ color: accent }}
              >
                <Icon size={18} aria-hidden="true" />
              </span>
              <span>
                <p className="text-xs uppercase tracking-wide text-[#63666A]">
                  Total {kind === "milk" ? "milk" : "feed"} ({totalUnit})
                </p>
                <p className="font-serif text-3xl text-[#00313C]">{totalLabel}</p>
                <p className="text-xs text-[#63666A]">{totalEntries} entries in range</p>
              </span>
            </div>
            <YieldPeriodBarChart
              title={chartTitle}
              points={chartPoints}
              color={accent}
              unitSuffix={kind === "milk" ? " L" : " kg"}
            />
          </div>

          {period === "day" ? (
            <div className="overflow-hidden rounded-2xl border border-[rgb(136_139_141_/_0.2)]">
              <div className="border-b border-[rgb(136_139_141_/_0.2)] px-4 py-3 font-medium text-[#00313C]">
                {kind === "milk" ? "Milk by animal" : "Feed by animal"} — {listDate}
              </div>
              {kind === "milk" ? (
                milkList.isLoading ? (
                  <p className="px-4 py-4 text-sm text-[#63666A]">Loading records…</p>
                ) : (milkList.data?.data ?? []).length === 0 ? (
                  <p className="px-4 py-4 text-sm text-[#63666A]">No milk recorded for this date.</p>
                ) : (
                  <DayMilkTable rows={milkList.data?.data ?? []} />
                )
              ) : feedList.isLoading ? (
                <p className="px-4 py-4 text-sm text-[#63666A]">Loading records…</p>
              ) : (feedList.data?.data ?? []).length === 0 ? (
                <p className="px-4 py-4 text-sm text-[#63666A]">No feed recorded for this date.</p>
              ) : (
                <DayFeedTable rows={feedList.data?.data ?? []} />
              )}
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}

function DayMilkTable({ rows }: { rows: MilkEntry[] }) {
  return (
    <div className="table-scroll">
      <table className="min-w-full text-left text-sm">
        <thead className="bg-[#F4F7F8] text-[#63666A]">
          <tr>
            <th className="px-4 py-3 font-medium">Animal</th>
            <th className="px-4 py-3 font-medium">Session</th>
            <th className="px-4 py-3 font-medium">Milk</th>
            <th className="px-4 py-3 font-medium">Fat</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((entry) => (
            <tr key={entry.id} className="border-t border-[rgb(136_139_141_/_0.15)]">
              <td className="px-4 py-3">
                <Link className="font-medium text-[#00313C] hover:underline" href={`/animals/${entry.animal_id}`}>
                  {entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}
                </Link>
              </td>
              <td className="px-4 py-3">{displayLabel(entry.session)}</td>
              <td className="px-4 py-3">{entry.quantity_litres ? `${entry.quantity_litres} L` : "—"}</td>
              <td className="px-4 py-3">{entry.fat_percent ? `${entry.fat_percent}%` : "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function DayFeedTable({ rows }: { rows: FeedEntry[] }) {
  return (
    <div className="table-scroll">
      <table className="min-w-full text-left text-sm">
        <thead className="bg-[#F4F7F8] text-[#63666A]">
          <tr>
            <th className="px-4 py-3 font-medium">Animal</th>
            <th className="px-4 py-3 font-medium">Session</th>
            <th className="px-4 py-3 font-medium">Feed</th>
            <th className="px-4 py-3 font-medium">Kg</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((entry) => (
            <tr key={entry.id} className="border-t border-[rgb(136_139_141_/_0.15)]">
              <td className="px-4 py-3">
                <Link className="font-medium text-[#00313C] hover:underline" href={`/animals/${entry.animal_id}`}>
                  {entry.animal_name ? `${entry.animal_no} · ${entry.animal_name}` : entry.animal_no}
                </Link>
              </td>
              <td className="px-4 py-3">{displayLabel(entry.session)}</td>
              <td className="px-4 py-3">{entry.feed_name || displayLabel(entry.feed_type)}</td>
              <td className="px-4 py-3">{entry.quantity_kg ? `${entry.quantity_kg} kg` : "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
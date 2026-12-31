"use client";

import {
  Baby,
  CalendarDays,
  Droplets,
  HeartPulse,
  History,
  Milk,
  PawPrint,
  Shield,
  Skull,
  Wheat,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useMemo, useState } from "react";

import { AnimalProfileLink } from "@/components/animal-profile-link";
import { actorLabel } from "@/components/record-meta";
import type { AnimalHistoryEvent } from "@/lib/api/types";
import {
  countHistoryMetrics,
  formatHistoryDayLabel,
  historyEventVisual,
} from "@/lib/animals/history-event-style";
import {
  formatPeriodLabel,
  groupHistoryByPeriod,
  type HistoryPeriod,
} from "@/lib/animals/animal-history-period";
import { farmDateTime } from "@/lib/labels";

const periodTabs: { id: HistoryPeriod; label: string }[] = [
  { id: "day", label: "Daily" },
  { id: "week", label: "Weekly" },
  { id: "month", label: "Monthly" },
  { id: "year", label: "Yearly" },
];

const kindIcons: Record<string, LucideIcon> = {
  REGISTERED: PawPrint,
  MILK: Milk,
  FEED: Wheat,
  HERD: Shield,
  OFFSPRING: Baby,
  CORRECTION: History,
  STATUS: CalendarDays,
};

function eventIcon(event: AnimalHistoryEvent): LucideIcon {
  if (event.kind === "OFFSPRING") {
    return Baby;
  }
  if (event.kind === "HERD") {
    if (event.title.toLowerCase().includes("birth")) {
      return Baby;
    }
    if (event.title.toLowerCase().includes("death")) {
      return Skull;
    }
    if (event.title.toLowerCase().includes("incident")) {
      return HeartPulse;
    }
  }
  return kindIcons[event.kind] ?? Droplets;
}

function MetricTile({
  label,
  value,
  sub,
  border,
  iconBg,
  iconColor,
  icon: Icon,
}: {
  label: string;
  value: string;
  sub: string;
  border: string;
  iconBg: string;
  iconColor: string;
  icon: LucideIcon;
}) {
  return (
    <div
      className="flex items-start gap-3 rounded-[1.2rem] border bg-white p-4"
      style={{ borderColor: `${border}55` }}
    >
      <span
        className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-full"
        style={{ backgroundColor: iconBg, color: iconColor }}
      >
        <Icon size={18} aria-hidden="true" />
      </span>
      <div>
        <p className="text-xs font-semibold uppercase tracking-wide" style={{ color: iconColor }}>
          {label}
        </p>
        <p className="font-serif text-2xl text-[#00313C]">{value}</p>
        <p className="text-sm text-[#63666A]">{sub}</p>
      </div>
    </div>
  );
}

function PeriodMetrics({
  rollup,
  metrics,
}: {
  rollup: { milkLitres: number; milkRecords: number; feedKg: number; feedRecords: number };
  metrics: ReturnType<typeof countHistoryMetrics>;
}) {
  const tiles = [
    {
      key: "milk",
      show: rollup.milkRecords > 0 || metrics.milk > 0,
      label: "Milk",
      value: `${rollup.milkLitres} L`,
      sub: `${rollup.milkRecords} record${rollup.milkRecords === 1 ? "" : "s"}`,
      border: "#00B2A9",
      iconBg: "#E6F9F7",
      iconColor: "#00B2A9",
      icon: Milk,
    },
    {
      key: "feed",
      show: rollup.feedRecords > 0 || metrics.feed > 0,
      label: "Feed",
      value: `${rollup.feedKg} kg`,
      sub: `${rollup.feedRecords} record${rollup.feedRecords === 1 ? "" : "s"}`,
      border: "#F5A623",
      iconBg: "#FFF4E5",
      iconColor: "#C77800",
      icon: Wheat,
    },
    {
      key: "herd",
      show: metrics.herd > 0,
      label: "Herd events",
      value: String(metrics.herd),
      sub: "Birth · death · incident",
      border: "#9B59B6",
      iconBg: "#F6EEFB",
      iconColor: "#9B59B6",
      icon: Shield,
    },
    {
      key: "other",
      show: metrics.other > 0,
      label: "Other",
      value: String(metrics.other),
      sub: "Registration · status · corrections",
      border: "#2D7FF9",
      iconBg: "#E8F1FF",
      iconColor: "#2D7FF9",
      icon: History,
    },
  ].filter((tile) => tile.show);

  if (tiles.length === 0) {
    return null;
  }

  return (
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      {tiles.map(({ key: tileKey, show: _show, ...tile }) => (
        <MetricTile key={tileKey} {...tile} />
      ))}
    </div>
  );
}

function EventRow({ event, index }: { event: AnimalHistoryEvent; index: number }) {
  const Icon = eventIcon(event);
  const visual = historyEventVisual(event);
  return (
    <li
      className="surface-card flex gap-3 rounded-[1.6rem] border-l-4 p-4"
      style={{ borderLeftColor: visual.border }}
    >
      <span
        className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-full"
        style={{ backgroundColor: visual.iconBg, color: visual.iconColor }}
      >
        <Icon size={16} aria-hidden="true" />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-2">
          <span
            className="rounded-full px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide"
            style={{ backgroundColor: visual.chipBg, color: visual.chipText }}
          >
            {visual.label}
          </span>
          <span className="font-medium text-[#00313C]">{event.title}</span>
        </span>
        {event.related_animal ? (
          <span className="mt-1 block text-sm text-[#63666A]">
            {event.kind === "OFFSPRING" ? "Calf " : "Born to "}
            <AnimalProfileLink
              animalId={event.related_animal.id}
              animalNo={event.related_animal.animal_no}
              name={event.related_animal.name}
            />
          </span>
        ) : event.detail ? (
          <span className="mt-1 block text-sm text-[#63666A]">{event.detail}</span>
        ) : null}
        {event.actor ? (
          <span className="mt-1 block text-sm text-[#63666A]">
            {event.kind === "HERD" ? "Reported by" : "Registered by"}: {actorLabel(event.actor)}
          </span>
        ) : null}
        <span className="mt-1 block text-xs text-[#63666A]">
          {event.farm_date && event.farm_date !== event.occurred_at.slice(0, 10) ? `${event.farm_date} · ` : ""}
          {farmDateTime(event.occurred_at)}
        </span>
      </span>
    </li>
  );
}

function HistoryLegend() {
  const items = [
    { label: "Milk", color: "#00B2A9" },
    { label: "Feed", color: "#F5A623" },
    { label: "Birth", color: "#00B388" },
    { label: "Incident", color: "#9B59B6" },
    { label: "Death", color: "#9B3D2F" },
    { label: "Other", color: "#2D7FF9" },
  ];
  return (
    <div className="flex flex-wrap gap-2 text-xs">
      {items.map((item) => (
        <span
          key={item.label}
          className="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 font-medium text-[#00313C]"
          style={{ backgroundColor: `${item.color}18` }}
        >
          <span className="h-2 w-2 rounded-full" style={{ backgroundColor: item.color }} aria-hidden="true" />
          {item.label}
        </span>
      ))}
    </div>
  );
}

export function AnimalHistoryTimeline({ events }: { events: AnimalHistoryEvent[] }) {
  const [period, setPeriod] = useState<HistoryPeriod>("day");
  const groups = useMemo(() => groupHistoryByPeriod(events, period), [events, period]);

  if (groups.length === 0) {
    return <p className="text-sm text-[#63666A]">No dated activity yet besides registration.</p>;
  }

  return (
    <div className="space-y-4">
      <nav aria-label="History period" className="tab-bar flex-nowrap overflow-x-auto" role="tablist">
        {periodTabs.map((tab) => {
          const active = period === tab.id;
          return (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={active}
              className={`tab shrink-0 ${active ? "tab-active" : ""}`}
              onClick={() => setPeriod(tab.id)}
            >
              {tab.label}
            </button>
          );
        })}
      </nav>
      <p className="text-sm text-[#63666A]">
        {period === "day"
          ? "Each day shows every milk and feed entry plus other events. Colours separate milk, feed, and herd metrics."
          : "Each period summarises milk (litres) and feed (kg) in separate colours. Other events stay listed below."}
      </p>
      <HistoryLegend />

      <div className="space-y-6">
        {groups.map((group) => {
          const label =
            period === "day" ? formatHistoryDayLabel(group.key) : formatPeriodLabel(group.key, period);
          const showDetailMilkFeed = period === "day";
          const listEvents = showDetailMilkFeed ? group.allEvents : group.otherEvents;
          const metrics = countHistoryMetrics(group.allEvents);

          return (
            <section key={group.key} className="space-y-3">
              <h3 className="sticky top-0 z-10 flex flex-wrap items-center gap-2 bg-[#F4F7F8]/95 py-2 font-serif text-lg text-[#00313C] backdrop-blur-sm">
                <CalendarDays size={18} className="text-[#00B2A9]" aria-hidden="true" />
                {label}
                {period === "day" ? (
                  <span className="text-sm font-sans font-normal text-[#63666A]">({group.key})</span>
                ) : null}
              </h3>
              <PeriodMetrics rollup={group.rollup} metrics={metrics} />
              {listEvents.length === 0 && group.rollup.milkRecords + group.rollup.feedRecords > 0 ? (
                <p className="text-sm text-[#63666A]">Milk and feed only for this period — see coloured totals above.</p>
              ) : null}
              <ol className="space-y-3">
                {listEvents.map((event, index) => (
                  <EventRow key={`${event.kind}-${event.occurred_at}-${index}`} event={event} index={index} />
                ))}
              </ol>
            </section>
          );
        })}
      </div>
    </div>
  );
}
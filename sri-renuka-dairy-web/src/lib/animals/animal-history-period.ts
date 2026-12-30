import type { AnimalHistoryEvent } from "@/lib/api/types";

export type HistoryPeriod = "day" | "week" | "month" | "year";

export type MilkFeedRollup = {
  milkLitres: number;
  milkRecords: number;
  feedKg: number;
  feedRecords: number;
};

export type HistoryPeriodGroup = {
  key: string;
  sortKey: string;
  rollup: MilkFeedRollup;
  milkFeedEvents: AnimalHistoryEvent[];
  otherEvents: AnimalHistoryEvent[];
  allEvents: AnimalHistoryEvent[];
};

const milkLitresPattern = /milk\s+([\d.]+)\s+L/i;
const feedKgPattern = /([\d.]+)\s+kg\s*$/i;

export function parseMilkLitres(detail: string): number {
  const match = milkLitresPattern.exec(detail);
  if (!match) {
    return 0;
  }
  const value = Number.parseFloat(match[1]);
  return Number.isFinite(value) ? value : 0;
}

export function parseFeedKg(detail: string): number {
  const match = feedKgPattern.exec(detail.trim());
  if (!match) {
    return 0;
  }
  const value = Number.parseFloat(match[1]);
  return Number.isFinite(value) ? value : 0;
}

export function rollupMilkFeed(events: AnimalHistoryEvent[]): MilkFeedRollup {
  let milkLitres = 0;
  let milkRecords = 0;
  let feedKg = 0;
  let feedRecords = 0;
  for (const event of events) {
    if (event.kind === "MILK") {
      milkRecords += 1;
      milkLitres += parseMilkLitres(event.detail);
    }
    if (event.kind === "FEED") {
      feedRecords += 1;
      feedKg += parseFeedKg(event.detail);
    }
  }
  return {
    milkLitres: round1(milkLitres),
    milkRecords,
    feedKg: round1(feedKg),
    feedRecords,
  };
}

function round1(n: number): number {
  return Math.round(n * 10) / 10;
}

export function eventFarmDate(event: AnimalHistoryEvent): string {
  if (event.farm_date) {
    return event.farm_date;
  }
  return event.occurred_at.slice(0, 10);
}

function parseYmd(ymd: string): Date {
  const [y, m, d] = ymd.split("-").map(Number);
  return new Date(y, m - 1, d);
}

/** ISO week: Monday-based, key `YYYY-Www` */
export function weekPeriodKey(ymd: string): { key: string; sortKey: string } {
  const date = parseYmd(ymd);
  const utc = new Date(Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()));
  const day = utc.getUTCDay() || 7;
  utc.setUTCDate(utc.getUTCDate() + 4 - day);
  const yearStart = new Date(Date.UTC(utc.getUTCFullYear(), 0, 1));
  const week = Math.ceil(((utc.getTime() - yearStart.getTime()) / 86400000 + 1) / 7);
  const year = utc.getUTCFullYear();
  const key = `${year}-W${String(week).padStart(2, "0")}`;
  return { key, sortKey: key };
}

export function periodBucket(ymd: string, period: HistoryPeriod): { key: string; sortKey: string } {
  if (period === "day") {
    return { key: ymd, sortKey: ymd };
  }
  const date = parseYmd(ymd);
  if (period === "year") {
    const key = String(date.getFullYear());
    return { key, sortKey: key };
  }
  if (period === "month") {
    const key = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}`;
    return { key, sortKey: key };
  }
  return weekPeriodKey(ymd);
}

export function formatPeriodLabel(key: string, period: HistoryPeriod): string {
  if (period === "day") {
    return key;
  }
  if (period === "year") {
    return key;
  }
  if (period === "month") {
    const [y, m] = key.split("-");
    const month = new Date(Number(y), Number(m) - 1, 1).toLocaleString(undefined, { month: "long", year: "numeric" });
    return month;
  }
  return key.replace("-W", " · Week ");
}

export function groupHistoryByPeriod(events: AnimalHistoryEvent[], period: HistoryPeriod): HistoryPeriodGroup[] {
  const buckets = new Map<string, HistoryPeriodGroup>();

  for (const event of events) {
    const farmDate = eventFarmDate(event);
    const { key, sortKey } = periodBucket(farmDate, period);
    let group = buckets.get(key);
    if (!group) {
      group = {
        key,
        sortKey,
        rollup: { milkLitres: 0, milkRecords: 0, feedKg: 0, feedRecords: 0 },
        milkFeedEvents: [],
        otherEvents: [],
        allEvents: [],
      };
      buckets.set(key, group);
    }
    group.allEvents.push(event);
    if (event.kind === "MILK" || event.kind === "FEED") {
      group.milkFeedEvents.push(event);
    } else {
      group.otherEvents.push(event);
    }
  }

  for (const group of buckets.values()) {
    group.rollup = rollupMilkFeed(group.milkFeedEvents);
    group.allEvents.sort((a, b) => b.occurred_at.localeCompare(a.occurred_at));
    group.otherEvents.sort((a, b) => b.occurred_at.localeCompare(a.occurred_at));
    group.milkFeedEvents.sort((a, b) => b.occurred_at.localeCompare(a.occurred_at));
  }

  return [...buckets.values()].sort((a, b) => b.sortKey.localeCompare(a.sortKey));
}
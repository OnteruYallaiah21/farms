"use client";

import { Milk, TriangleAlert, Wheat } from "lucide-react";
import { useRouter, useSearchParams } from "next/navigation";
import { useCallback } from "react";

import { DailyFeedPanel } from "@/features/activities/daily-feed-panel";
import { DailyMilkPanel } from "@/features/activities/daily-milk-panel";
import { HerdReportPanel } from "@/features/activities/herd-report-panel";

const tabs = [
  { id: "milk", label: "Milk · AM & PM", icon: Milk },
  { id: "feed", label: "Feed · per buffalo", icon: Wheat },
  { id: "reports", label: "Incident reports", icon: TriangleAlert },
] as const;

type DailyWorkTab = (typeof tabs)[number]["id"];

function parseWorkTab(raw: string | null): DailyWorkTab {
  if (raw === "feed" || raw === "reports") {
    return raw;
  }
  return "milk";
}

export function DailyWorkTabs({ canSubmit = true }: { canSubmit?: boolean }) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const tab = parseWorkTab(searchParams.get("tab"));

  const setTab = useCallback(
    (next: DailyWorkTab) => {
      const params = new URLSearchParams(searchParams.toString());
      params.set("tab", next);
      router.replace(`/activities?${params.toString()}`, { scroll: false });
    },
    [router, searchParams],
  );

  return (
    <div className="space-y-4">
      <nav aria-label="Milk and feed" className="tab-bar flex-nowrap overflow-x-auto" role="tablist">
        {tabs.map((item) => {
          const Icon = item.icon;
          const active = tab === item.id;
          return (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={active}
              className={`tab shrink-0 ${active ? "tab-active" : ""}`}
              onClick={() => setTab(item.id)}
            >
              <Icon size={16} aria-hidden="true" />
              {item.label}
            </button>
          );
        })}
      </nav>
      {tab === "milk" ? <DailyMilkPanel canSubmit={canSubmit} /> : null}
      {tab === "feed" ? <DailyFeedPanel canSubmit={canSubmit} /> : null}
      {tab === "reports" ? <HerdReportPanel canSubmit={canSubmit} /> : null}
    </div>
  );
}

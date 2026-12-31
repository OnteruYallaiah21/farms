"use client";

import { useQuery } from "@tanstack/react-query";
import { Milk, Wheat } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useCallback } from "react";

import { ColoredIconBadge, PageTitleWithIcon } from "@/components/colored-icon-badge";
import { EmptyPanel, LoadingPanel } from "@/components/status-panel";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { DailyFeedPanel } from "@/features/activities/daily-feed-panel";
import { DailyMilkPanel } from "@/features/activities/daily-milk-panel";
import { OperationsPeriodSection } from "@/features/milk-management/operations-period-section";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { ReportOverview, User } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";

const tabs = [
  { id: "milk", label: "Milk management", icon: Milk },
  { id: "feed", label: "Feed management", icon: Wheat },
] as const;

type MilkFeedTab = (typeof tabs)[number]["id"];

function parseTab(raw: string | null): MilkFeedTab {
  return raw === "feed" ? "feed" : "milk";
}

export function MilkManagementView() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const tab = parseTab(searchParams.get("tab"));

  const setTab = useCallback(
    (next: MilkFeedTab) => {
      const params = new URLSearchParams(searchParams.toString());
      params.set("tab", next);
      router.replace(`/milk-management?${params.toString()}`, { scroll: false });
    },
    [router, searchParams],
  );

  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const overview = useQuery({
    queryKey: ["reports", "overview", "milk-mgmt"],
    queryFn: () => clientRequest<ReportOverview>(backendPath("reports/overview")),
  });
  const farmDate = overview.data?.data.farm_date;
  const role = me.data?.data.role;

  if (me.isLoading) {
    return <LoadingPanel message="Loading milk and feed…" />;
  }

  const canSubmit = isSupervisor(role);

  return (
    <div className="space-y-6">
      <PageTitleWithIcon
        icon={Milk}
        colors={moduleIconColors.milk}
        title="Milk & feed management"
        description={
          isAdmin(role)
            ? "Barre milk production and fodder or care notes — use the tabs below."
            : canSubmit
              ? "Enter milk litres and fat, record fodder (kg), and feed or water observations."
              : "Farm milk and feed records."
        }
      />
      {canSubmit ? (
        <p className="-mt-2 text-sm text-[#63666A]">
          Purchase bills:{" "}
          <Link className="link-contact font-medium" href="/inventory">
            Inventory and purchases
          </Link>
        </p>
      ) : null}

      <nav aria-label="Milk and feed" className="tab-bar flex-nowrap overflow-x-auto" role="tablist">
        {tabs.map((item) => {
          const Icon = item.icon;
          const active = tab === item.id;
          const colors = item.id === "milk" ? moduleIconColors.milk : moduleIconColors.feed;
          return (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={active}
              className={`tab shrink-0 ${active ? "tab-active" : ""}`}
              onClick={() => setTab(item.id)}
            >
              <ColoredIconBadge icon={Icon} colors={colors} size={14} className="h-7 w-7" rounded="full" />
              {item.label}
            </button>
          );
        })}
      </nav>

      {tab === "milk" ? (
        <section aria-labelledby="milk-mgmt-heading" className="space-y-6">
          {isAdmin(role) ? (
            <OperationsPeriodSection
              kind="milk"
              farmDate={farmDate}
              heading="Milk totals · day, week, month, year"
              description="Farm-wide barre milk litres for the selected period. Day view lists each animal; week/month/year roll up by day or month."
            />
          ) : null}
          <div className="space-y-4">
            <h2 id="milk-mgmt-heading" className="text-lg font-medium text-[#00313C]">
              Enter milk · బర్రె పాలు
            </h2>
            <DailyMilkPanel canSubmit={canSubmit} />
          </div>
        </section>
      ) : (
        <section aria-labelledby="feed-mgmt-heading" className="space-y-8">
          <h2 id="feed-mgmt-heading" className="sr-only">
            Feed management
          </h2>
          {isAdmin(role) ? (
            <OperationsPeriodSection
              kind="feed"
              farmDate={farmDate}
              heading="Feed totals · day, week, month, year"
              description="Animal-wise fodder kilograms for the selected period. Day view lists each feeding row; week/month/year roll up by day or month."
            />
          ) : null}
          <div className="space-y-4">
            <h3 className="text-lg font-medium text-[#00313C]">Fodder fed (kg) · దాణా ఇచ్చినది</h3>
            <DailyFeedPanel canSubmit={canSubmit} />
          </div>
          <div className="space-y-4">
            <h3 className="text-lg font-medium text-[#00313C]">Care observations · ఆహారం / నీరు</h3>
            <p className="text-sm text-[#63666A]">
              Feed &amp; water observation · ఆహార స్థితి — separate from milk litres and fodder kg (temperature, weight,
              ate / drank, behaviour). Barre milk stays on the <strong className="font-medium text-[#00313C]">Milk management</strong>{" "}
              tab.
            </p>
            <EmptyPanel
              title="Coming soon"
              message="Supervisors will record morning and evening care notes here (temp, weight, ate/water, behaviour, abnormal flags). Fodder kg is already available above on this Feed management tab."
            />
          </div>
        </section>
      )}
    </div>
  );
}
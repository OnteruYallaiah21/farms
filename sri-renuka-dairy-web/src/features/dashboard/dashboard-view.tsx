"use client";

import { useQuery } from "@tanstack/react-query";
import {
  Baby,
  Beef,
  CalendarDays,
  Droplets,
  Milk,
  PawPrint,
  UserRound,
  Users,
  Venus,
} from "lucide-react";
import Link from "next/link";

import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { ApprovalsPanel } from "@/features/activities/approvals-panel";
import { Animal360SearchSection } from "@/features/dashboard/animal-360-search-section";
import { HomeAnalyticsSection } from "@/features/dashboard/home-analytics-section";
import { backendPath, clientRequest } from "@/lib/api/client";
import { HomeMilkYieldSection } from "@/features/dashboard/home-milk-yield-section";
import { SupervisorWorkflowHome } from "@/features/dashboard/supervisor-workflow-home";
import type { ReportOverview, User } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";
import { displayLabel, visiblePersonName } from "@/lib/labels";
import { ColoredIconBadge } from "@/components/colored-icon-badge";
import type { IconColorPair } from "@/lib/navigation/nav-icon-colors";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { roleWorkSummary } from "@/lib/navigation/role-workspace";

export function DashboardView() {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const role = me.data?.data.role;
  const admin = isAdmin(role);
  const supervisor = isSupervisor(role);
  const overview = useQuery({
    queryKey: ["reports"],
    enabled: admin,
    queryFn: () => clientRequest<ReportOverview>(backendPath("reports/overview")),
  });

  if (me.isLoading || (admin && overview.isLoading)) {
    return <LoadingPanel message="Loading home…" />;
  }
  if (me.isError || (admin && overview.isError)) {
    return (
      <ErrorPanel
        title="Home unavailable"
        message={me.error?.message ?? overview.error?.message ?? "Could not load home"}
      />
    );
  }

  const user = me.data?.data;
  const metrics = overview.data?.data;
  const arrivals = metrics?.recent_arrivals ?? [];

  return (
    <div className="space-y-6">
      <div className="space-y-4">
        <div>
          <h1 className="page-title">Home</h1>
          <p className="mt-2 text-sm text-[#63666A]">
            Signed in as {visiblePersonName(user?.display_name, user?.username)}. {roleWorkSummary(role)}
          </p>
        </div>
      </div>

      {supervisor ? <SupervisorWorkflowHome /> : null}
      {admin ? <HomeAnalyticsSection overview={metrics} /> : null}
      {admin ? <DashboardOverviewSections admin={admin} metrics={metrics} arrivals={arrivals} /> : null}
    </div>
  );
}

export function DashboardOverviewSections({
  admin,
  metrics,
  arrivals,
}: {
  admin: boolean;
  metrics: ReportOverview | undefined;
  arrivals: ReportOverview["recent_arrivals"];
}) {
  return (
    <>
      <section className="space-y-3">
        <h2 className="flex items-center gap-2 font-serif text-2xl text-[#00313C]">
          <ColoredIconBadge icon={PawPrint} colors={moduleIconColors.animals} size={16} className="h-9 w-9" rounded="full" />
          Animals
        </h2>
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <MetricTile href="/animals" icon={Users} label="Total animals" value={metrics?.animals_total ?? 0} iconColors={moduleIconColors.animals} />
          <MetricTile href="/animals?species=BUFFALO" icon={Beef} label="Buffaloes" value={metrics?.buffalo_animals ?? 0} iconColors={moduleIconColors.buffalo} />
          <MetricTile href="/animals?species=CATTLE" icon={PawPrint} label="Cattle" value={metrics?.cattle_animals ?? 0} iconColors={moduleIconColors.cattle} />
          <MetricTile
            href="/animals?sex=FEMALE&milk_eligibility=ELIGIBLE&status=ACTIVE"
            icon={Milk}
            label="Milking"
            value={metrics?.milking_animals ?? 0}
            iconColors={moduleIconColors.milk}
          />
          <MetricTile href="/animals?herd=non_milking" icon={Droplets} label="Non-milking" value={metrics?.non_milking_animals ?? 0} iconColors={moduleIconColors.feed} />
          <MetricTile href="/animals?sex=FEMALE" icon={Venus} label="Female" value={metrics?.female_animals ?? 0} iconColors={moduleIconColors.health} />
          <MetricTile href="/animals?sex=MALE" icon={UserRound} label="Male" value={metrics?.male_animals ?? 0} iconColors={moduleIconColors.cattle} />
          <MetricTile href="/animals?life_stage=CALF" icon={Baby} label="Calves" value={metrics?.calf_animals ?? metrics?.by_life_stage?.CALF ?? 0} iconColors={moduleIconColors.animals} />
          <MetricTile href="/animals?life_stage=GROWING" icon={PawPrint} label="Growing" value={metrics?.growing_animals ?? metrics?.by_life_stage?.GROWING ?? 0} iconColors={moduleIconColors.feed} />
          <MetricTile href="/animals?life_stage=ADULT" icon={Beef} label="Adults" value={metrics?.adult_animals ?? metrics?.by_life_stage?.ADULT ?? 0} iconColors={moduleIconColors.buffalo} />
          <MetricTile href="/animals?status=ACTIVE" icon={PawPrint} label="Active" value={metrics?.active_animals ?? 0} iconColors={moduleIconColors.animals} />
          <MetricTile
            href={`/animals?arrival_date=${metrics?.farm_date ?? ""}`}
            icon={CalendarDays}
            label="Arrived today"
            value={metrics?.arrived_today ?? 0}
          />
        </div>
      </section>

      <HomeMilkYieldSection farmDate={metrics?.farm_date} />

      <Animal360SearchSection arrivals={arrivals} />

      {admin ? (
        <section className="space-y-3">
          <h2 className="font-serif text-2xl text-[#00313C]">Pending approvals</h2>
          <p className="text-sm text-[#63666A]">Supervisor bills stay together here. Approve, ask for more info, or reject, and open View to see the bill.</p>
          <ApprovalsPanel />
        </section>
      ) : null}
    </>
  );
}

function MetricTile({
  href,
  icon: Icon,
  label,
  value,
  iconColors = moduleIconColors.animals,
}: {
  href: string;
  icon: typeof PawPrint;
  label: string;
  value: number | string;
  iconColors?: IconColorPair;
}) {
  return (
    <Link href={href} className="surface-card rounded-[1.6rem] p-5 transition hover:border-[#00B2A9]">
      <span
        className="inline-flex h-10 w-10 items-center justify-center rounded-full"
        style={{ backgroundColor: iconColors.bg, color: iconColors.fg }}
      >
        <Icon size={18} aria-hidden="true" />
      </span>
      <p className="mt-3 text-xs uppercase tracking-wide text-[#63666A]">{label}</p>
      <p className="mt-2 font-serif text-3xl text-[#00B388]">{value}</p>
    </Link>
  );
}

"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";

import { LoadingPanel } from "@/components/status-panel";
import { DailyFeedPanel } from "@/features/activities/daily-feed-panel";
import { DailyCarePanel } from "@/features/daily-activity/daily-care-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { isAdmin } from "@/lib/auth/permissions";

export function DailyActivityView() {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const role = me.data?.data.role;

  if (me.isLoading) {
    return <LoadingPanel message="Loading daily activity…" />;
  }

  const canSubmit = role === "OPERATOR" || role === "WORKER";

  const description = isAdmin(role)
    ? "Fodder fed (kg) and care observations only. Barre milk is on its own screen."
    : canSubmit
      ? "Record fodder given and how well each animal ate and drank. Milk is entered separately."
      : "Fodder and field observations for each animal.";

  return (
    <div className="space-y-8">
      <div>
        <h1 className="page-title">Daily activity</h1>
        <p className="mt-2 max-w-3xl text-sm leading-6 text-[#63666A]">{description}</p>
        <p className="mt-2 text-sm text-[#63666A]">
          Barre milk:{" "}
          <Link className="link-contact font-medium" href="/milk-entry">
            Open milk entry · పాలు ఎంట్రీ
          </Link>
        </p>
        {canSubmit ? (
          <p className="mt-2 text-sm text-[#63666A]">
            Operating bills:{" "}
            <Link className="link-contact font-medium" href="/inventory">
              Inventory and purchases
            </Link>
          </p>
        ) : null}
      </div>

      <section className="space-y-4" aria-labelledby="daily-feed-heading">
        <h2 id="daily-feed-heading" className="text-lg font-medium text-[#00313C]">
          1. Fodder fed (kg) · దాణా ఇచ్చినది
        </h2>
        <DailyFeedPanel canSubmit={canSubmit} />
      </section>

      <section className="space-y-4" aria-labelledby="daily-care-heading">
        <h2 id="daily-care-heading" className="text-lg font-medium text-[#00313C]">
          2. Care observations · ఆహారం / నీరు
        </h2>
        <DailyCarePanel canSubmit={canSubmit} />
      </section>

    </div>
  );
}
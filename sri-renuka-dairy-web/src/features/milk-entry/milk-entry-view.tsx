"use client";

import { useQuery } from "@tanstack/react-query";

import { LoadingPanel } from "@/components/status-panel";
import { DailyMilkPanel } from "@/features/activities/daily-milk-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";

export function MilkEntryView() {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const role = me.data?.data.role;

  if (me.isLoading) {
    return <LoadingPanel message="Loading milk entry…" />;
  }

  const canSubmit = isSupervisor(role);

  const description = isAdmin(role)
    ? "Barre-wise morning and evening milk only. Fodder and care notes stay under Daily activity."
    : isSupervisor(role)
      ? "Start milking, enter litres and fat, and submit. Each record locks after submit."
      : "Milk production entry for the farm.";

  return (
    <div className="space-y-6">
      <div>
        <h1 className="page-title">Barre milk · బర్రె పాలు</h1>
        <p className="mt-2 max-w-3xl text-sm leading-6 text-[#63666A]">{description}</p>
      </div>
      <DailyMilkPanel canSubmit={canSubmit} />
    </div>
  );
}
"use client";

import { useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { DailyWorkTabs } from "@/features/activities/daily-work-tabs";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";

/** Milk, feed, and field reports on Daily activity — not animal registration or finance. */
export function ActivitiesView() {
  const router = useRouter();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });

  const role = me.data?.data.role;
  const supervisor = isSupervisor(role);

  useEffect(() => {
    if (supervisor) {
      router.replace("/supervisor/reports");
    }
  }, [supervisor, router]);

  if (me.isLoading) {
    return <LoadingPanel message="Loading session tools…" />;
  }
  if (me.isError) {
    return <ErrorPanel title="Session tools unavailable" message={me.error.message} />;
  }

  const readOnlySessions = isAdmin(role);

  if (supervisor) {
    return <LoadingPanel message="Opening incident reports…" />;
  }

  if (readOnlySessions) {
    return (
      <div className="space-y-3">
        <p className="text-sm text-[#63666A]">
          Review session entries below. Registration and approvals live under Animals and Finance.
        </p>
        <DailyWorkTabs canSubmit={false} />
      </div>
    );
  }

  return (
    <ErrorPanel
      title="Sign in required"
      message="Milk and feed sessions are available to the farm admin and supervisor."
    />
  );
}
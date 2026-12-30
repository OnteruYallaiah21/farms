"use client";

import { DailyFeedPanel } from "@/features/activities/daily-feed-panel";
import { SupervisorEntryShell } from "@/features/supervisor/supervisor-entry-shell";

export function SupervisorFeedEntryView() {
  return (
    <SupervisorEntryShell
      title="Feeding"
      description="Enter feed below, or tap Edit on a row — today's feed opens in a popup to update kg and notes."
    >
      <DailyFeedPanel canSubmit formOnly allowTodayEdit />
    </SupervisorEntryShell>
  );
}
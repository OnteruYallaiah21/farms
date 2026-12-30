"use client";

import { DailyFeedPanel } from "@/features/activities/daily-feed-panel";
import { SupervisorEntryShell } from "@/features/supervisor/supervisor-entry-shell";

export function SupervisorFeedEntryView() {
  return (
    <SupervisorEntryShell
      title="Feeding"
      description="Enter feed below or tap Edit on today's list. Only today's feed rows are editable; older days stay locked."
    >
      <DailyFeedPanel canSubmit formOnly allowTodayEdit />
    </SupervisorEntryShell>
  );
}
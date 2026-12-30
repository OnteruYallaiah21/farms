"use client";

import { DailyMilkPanel } from "@/features/activities/daily-milk-panel";
import { SupervisorEntryShell } from "@/features/supervisor/supervisor-entry-shell";

export function SupervisorMilkEntryView() {
  return (
    <SupervisorEntryShell
      title="Milk collection"
      description="Enter milk below or tap Edit on a row in today's list. Only today's reports are shown; older days stay locked."
    >
      <DailyMilkPanel canSubmit formOnly allowTodayEdit />
    </SupervisorEntryShell>
  );
}
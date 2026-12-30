"use client";

import { DailyMilkPanel } from "@/features/activities/daily-milk-panel";
import { SupervisorEntryShell } from "@/features/supervisor/supervisor-entry-shell";

export function SupervisorMilkEntryView() {
  return (
    <SupervisorEntryShell
      title="Milk collection"
      description="Enter milk below, or tap Edit on a row — today's milk opens in a popup so you can fix litres, fat, or temperature."
    >
      <DailyMilkPanel canSubmit formOnly allowTodayEdit />
    </SupervisorEntryShell>
  );
}
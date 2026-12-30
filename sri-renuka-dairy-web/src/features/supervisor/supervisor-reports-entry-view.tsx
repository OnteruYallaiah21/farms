"use client";

import { HerdReportPanel } from "@/features/activities/herd-report-panel";
import { SupervisorEntryShell } from "@/features/supervisor/supervisor-entry-shell";

export function SupervisorReportsEntryView() {
  return (
    <SupervisorEntryShell
      title="Incident reports"
      description="One form: choose health issue, birth, or death, then complete the fields shown. Photo required on every report."
    >
      <HerdReportPanel canSubmit standalone />
    </SupervisorEntryShell>
  );
}
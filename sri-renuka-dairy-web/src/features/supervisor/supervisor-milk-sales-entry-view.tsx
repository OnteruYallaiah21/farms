"use client";

import { MilkSalesPanel } from "@/features/supervisor/milk-sales-panel";
import { SupervisorEntryShell } from "@/features/supervisor/supervisor-entry-shell";

export function SupervisorMilkSalesEntryView() {
  return (
    <SupervisorEntryShell
      title="Milk selling"
      description="Record who bought milk today, litres, rate per litre, and how they paid. Customer phone and name are saved for next time."
    >
      <MilkSalesPanel />
    </SupervisorEntryShell>
  );
}
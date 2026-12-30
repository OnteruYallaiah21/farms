import { Suspense } from "react";

import { LoadingPanel } from "@/components/status-panel";
import { MilkManagementView } from "@/features/milk-management/milk-management-view";

export const instant = false;

export default function MilkManagementPage() {
  return (
    <Suspense fallback={<LoadingPanel message="Loading milk and feed…" />}>
      <MilkManagementView />
    </Suspense>
  );
}
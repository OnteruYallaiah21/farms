import { Suspense } from "react";

import { LoadingPanel } from "@/components/status-panel";
import { ActivitiesView } from "@/features/activities/activities-view";

export const instant = false;

export default function ActivitiesPage() {
  return (
    <Suspense fallback={<LoadingPanel message="Loading daily work…" />}>
      <ActivitiesView />
    </Suspense>
  );
}
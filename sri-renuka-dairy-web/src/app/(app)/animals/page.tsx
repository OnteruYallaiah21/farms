import { Suspense } from "react";

import { LoadingPanel } from "@/components/status-panel";
import { HerdView } from "@/features/animals/herd-view";

export const instant = false;

export default function AnimalsPage() {
  return (
    <Suspense fallback={<LoadingPanel message="Loading animals…" />}>
      <HerdView />
    </Suspense>
  );
}

import { Suspense } from "react";

import { LoadingPanel } from "@/components/status-panel";
import { Animal360View } from "@/features/animals/animal-360-view";

export const instant = false;

export default function Animal360Page() {
  return (
    <Suspense fallback={<LoadingPanel message="Loading Animal 360…" />}>
      <Animal360View />
    </Suspense>
  );
}

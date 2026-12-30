import { SpecModuleShell } from "@/components/spec-module-shell";
import { TestDataReferenceView } from "@/features/settings/test-data-reference-view";

export default function TestDataPage() {
  return (
    <SpecModuleShell
      title="Test data and view formats"
      description="Demo seed accounts, sample animal records, and standard UI patterns for local QA. Data file: database/seeds/demo_farm.sql."
      showOtherModules
    >
      <TestDataReferenceView />
    </SpecModuleShell>
  );
}
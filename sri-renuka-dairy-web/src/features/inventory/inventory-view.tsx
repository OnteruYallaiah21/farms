"use client";

import { Package } from "lucide-react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";

import { PageTitleWithIcon } from "@/components/colored-icon-badge";
import { CollapsibleSection } from "@/components/collapsible-section";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { EmptyPanel } from "@/components/status-panel";
import { BillsPanel } from "@/features/activities/bills-panel";
import { backendPath, clientRequest } from "@/lib/api/client";
import type { User } from "@/lib/api/types";
import { isAdmin, isSupervisor } from "@/lib/auth/permissions";

function inventoryTitle(role: string | undefined): string {
  return isSupervisor(role) ? "Purchase form" : "Inventory and purchases";
}

function inventoryDescription(role: string | undefined): string {
  if (isSupervisor(role)) {
    return "Submit purchases with a receipt photo. Edit bills that are submitted or returned—not approved. All your purchases stay visible below.";
  }
  return "Stock and supply purchases in one screen. Submit operating bills with receipt photos here.";
}

export function InventoryView() {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => clientRequest<User>(backendPath("auth/me")),
  });
  const canSubmitBills = isAdmin(me.data?.data.role) || isSupervisor(me.data?.data.role);

  const supervisor = isSupervisor(me.data?.data.role);

  return (
    <div className="space-y-8">
      {supervisor ? (
        <p className="text-sm text-[#63666A]">
          <Link href="/dashboard" className="link-contact font-medium">
            ← Back to Home
          </Link>
        </p>
      ) : null}
      <PageTitleWithIcon
        icon={Package}
        colors={moduleIconColors.inventory}
        title={inventoryTitle(me.data?.data.role)}
        description={inventoryDescription(me.data?.data.role)}
      />

      <CollapsibleSection title="Operating bills and receipts" icon={Package} defaultOpen>
        {canSubmitBills ? (
          <BillsPanel purchaseFormMode={supervisor} />
        ) : (
          <EmptyPanel title="Sign in required" message="Bills can be submitted by the farm admin or supervisor." />
        )}
      </CollapsibleSection>

      <CollapsibleSection title="Stock levels" icon={Package} defaultOpen={false}>
        <EmptyPanel
          title="Inventory tracking"
          message="Item categories, quantities on hand, and movement history will appear here as stock features are enabled."
        />
      </CollapsibleSection>
    </div>
  );
}
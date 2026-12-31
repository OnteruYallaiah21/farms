"use client";

import { Milk, Users, Wallet } from "lucide-react";

import { PageTitleWithIcon } from "@/components/colored-icon-badge";
import { CollapsibleSection } from "@/components/collapsible-section";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";
import { EmptyPanel } from "@/components/status-panel";
import { ApprovalsPanel } from "@/features/activities/approvals-panel";
import { FinancePanel } from "@/features/activities/finance-panel";

export function FinanceModuleView() {
  return (
    <div className="space-y-8">
      <PageTitleWithIcon
        icon={Wallet}
        colors={moduleIconColors.finance}
        title="Expenses and finance"
        description="One place for farm payments, bill approvals, milk sales, and customer balances."
      />

      <CollapsibleSection title="Farm payments and ledger entries" icon={Wallet} defaultOpen>
        <FinancePanel />
      </CollapsibleSection>

      <CollapsibleSection title="Bill approvals" icon={Wallet} defaultOpen>
        <p className="mb-3 text-sm text-[#63666A]">
          Supervisor operating bills with receipts are submitted under Inventory and purchases. Approve, ask for more info, or reject them here.
        </p>
        <ApprovalsPanel />
      </CollapsibleSection>

      <div id="milk-sales" className="scroll-mt-6">
        <CollapsibleSection title="Milk sales" icon={Milk} defaultOpen={false}>
          <EmptyPanel
            title="Sales channels"
            message="Collection centre, retail, and home delivery — quantity, rate, payment status, and delivery tracking will be recorded in this section."
          />
        </CollapsibleSection>
      </div>

      <div id="customers" className="scroll-mt-6">
        <CollapsibleSection title="Customers and delivery" icon={Users} defaultOpen={false}>
          <EmptyPanel
            title="Customer profiles"
            message="Profiles, delivery routes, ledgers, and outstanding balances will live here with milk sales."
          />
        </CollapsibleSection>
      </div>
    </div>
  );
}
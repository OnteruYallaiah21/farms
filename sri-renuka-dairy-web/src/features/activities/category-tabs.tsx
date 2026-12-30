"use client";

import {
  ClipboardCheck,
  Milk,
  PawPrint,
  Receipt,
  TriangleAlert,
  Wallet,
  Wheat,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";

export const activityCategories = [
  { id: "details", label: "Animal details", icon: PawPrint },
  { id: "milk", label: "Milk", icon: Milk },
  { id: "feed", label: "Feed", icon: Wheat },
  { id: "reports", label: "Reports", icon: TriangleAlert },
  { id: "finance", label: "Financial entries", icon: Wallet },
  { id: "bills", label: "Supervisor bills", icon: Receipt },
  { id: "approvals", label: "Pending approvals", icon: ClipboardCheck },
] as const satisfies ReadonlyArray<{
  id: string;
  label: string;
  icon: LucideIcon;
}>;

export type ActivityCategory = (typeof activityCategories)[number]["id"];

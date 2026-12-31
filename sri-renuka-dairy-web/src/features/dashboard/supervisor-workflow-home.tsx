"use client";

import { IndianRupee, Milk, Receipt, TriangleAlert, Wheat } from "lucide-react";
import Link from "next/link";

import { ColoredIconBadge } from "@/components/colored-icon-badge";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";

/** Supervisor Home — workflow tiles only (no sidebar links to purchase list). */
const supervisorTiles = [
  {
    href: "/supervisor/feed",
    title: "Feeding",
    description: "Enter fodder (kg) per buffalo for today’s sessions.",
    icon: Wheat,
    colors: moduleIconColors.feed,
  },
  {
    href: "/supervisor/milk",
    title: "Milk collection",
    description: "Record milk litres and fat per session (morning, mid-day, lunch, other).",
    icon: Milk,
    colors: moduleIconColors.milk,
  },
  {
    href: "/supervisor/milk-sales",
    title: "Milk selling",
    description: "Sell to a customer: litres, ₹/litre, payment, and customer contact.",
    icon: IndianRupee,
    colors: moduleIconColors.finance,
  },
  {
    href: "/supervisor/reports",
    title: "Incident reports",
    description: "Report health issues, births, and deaths with a photo.",
    icon: TriangleAlert,
    colors: moduleIconColors.health,
  },
  {
    href: "/inventory",
    title: "Purchase form",
    description: "Submit an operating bill with receipt photo for admin approval.",
    icon: Receipt,
    colors: moduleIconColors.inventory,
  },
] as const;

export function SupervisorWorkflowHome() {
  return (
    <section className="space-y-4" aria-labelledby="supervisor-workflows-heading">
      <div>
        <h2 id="supervisor-workflows-heading" className="sr-only">
          Supervisor tasks
        </h2>
        <p className="max-w-2xl text-sm leading-6 text-[#63666A]">
          Choose a task below. Animal 360, farm charts, and admin financial data are not shown for this role.
        </p>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        {supervisorTiles.map((item) => (
          <Link
            key={item.href}
            href={item.href}
            className="surface-card flex min-h-[11rem] flex-col rounded-[1.6rem] p-5 transition hover:border-[#00B2A9]"
          >
            <ColoredIconBadge icon={item.icon} colors={item.colors} size={18} className="h-10 w-10" rounded="full" />
            <p className="mt-3 font-medium text-[#00313C]">{item.title}</p>
            <p className="mt-2 flex-1 text-sm leading-6 text-[#63666A]">{item.description}</p>
            <span className="link-contact mt-3 text-sm font-medium">Open →</span>
          </Link>
        ))}
      </div>
    </section>
  );
}
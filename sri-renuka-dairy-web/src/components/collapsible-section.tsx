"use client";

import { ChevronDown } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useId, useState, type ReactNode } from "react";

export function CollapsibleSection({
  title,
  icon: Icon,
  children,
  open,
  defaultOpen = false,
  onOpenChange,
}: {
  title: string;
  icon?: LucideIcon;
  children: ReactNode;
  open?: boolean;
  defaultOpen?: boolean;
  onOpenChange?: (open: boolean) => void;
}) {
  const panelId = useId();
  const [internalOpen, setInternalOpen] = useState(defaultOpen);
  const isOpen = open ?? internalOpen;

  function toggle() {
    const next = !isOpen;
    if (open === undefined) {
      setInternalOpen(next);
    }
    onOpenChange?.(next);
  }

  return (
    <section className="surface-card min-w-0 overflow-hidden rounded-2xl">
      <button
        type="button"
        className="btn-ghost flex w-full items-center justify-between gap-3 px-4 py-4 text-left sm:px-6 sm:py-5"
        aria-expanded={isOpen}
        aria-controls={panelId}
        onClick={toggle}
      >
        <span className="inline-flex min-w-0 items-center gap-3">
          {Icon ? (
            <span className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#F4F7F8] text-[#00B2A9]">
              <Icon size={18} aria-hidden="true" />
            </span>
          ) : null}
          <span className="min-w-0 break-words font-serif text-lg text-[#00313C] sm:text-2xl">{title}</span>
        </span>
        <ChevronDown
          size={20}
          className={`shrink-0 text-[#888B8D] transition-transform ${isOpen ? "rotate-180" : ""}`}
        />
      </button>
      <div id={panelId} hidden={!isOpen} className="min-w-0 border-t border-[rgb(136_139_141_/_0.3)] px-4 py-4 sm:px-6 sm:py-6">
        {children}
      </div>
    </section>
  );
}

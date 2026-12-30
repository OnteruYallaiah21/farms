"use client";

import { X } from "lucide-react";
import { useEffect, useId } from "react";

export function ModalDialog({
  open,
  title,
  onClose,
  children,
  size = "compact",
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: React.ReactNode;
  /** compact = narrow popup for quick edits (default) */
  size?: "compact" | "wide";
}) {
  const titleId = useId();

  useEffect(() => {
    if (!open) {
      return;
    }
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        onClose();
      }
    };
    document.addEventListener("keydown", onKey);
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = previousOverflow;
    };
  }, [open, onClose]);

  if (!open) {
    return null;
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center p-4 sm:items-center"
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
    >
      <button type="button" className="absolute inset-0 bg-[#00313C]/55" aria-label="Close dialog" onClick={onClose} />
      <div
        className={`relative z-10 flex w-full flex-col overflow-hidden rounded-xl border border-[rgb(136_139_141_/_0.35)] bg-white shadow-2xl ${
          size === "wide" ? "max-h-[min(92vh,42rem)] max-w-lg" : "max-h-[min(88vh,32rem)] max-w-[min(100%,22.5rem)] sm:max-w-md"
        }`}
      >
        <header className="flex shrink-0 items-center justify-between gap-2 border-b border-[rgb(136_139_141_/_0.25)] px-3.5 py-2.5">
          <h2 id={titleId} className="font-serif text-base leading-snug text-[#00313C]">
            {title}
          </h2>
          <button
            type="button"
            className="rounded-lg p-1 text-[#63666A] hover:bg-[#F4F7F8]"
            onClick={onClose}
            aria-label="Close"
          >
            <X size={20} aria-hidden />
          </button>
        </header>
        <div className="overflow-y-auto px-3.5 py-3 text-sm">{children}</div>
      </div>
    </div>
  );
}
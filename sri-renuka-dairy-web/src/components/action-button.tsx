import type { ButtonHTMLAttributes, ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

import { Spinner } from "@/components/spinner";

type ActionButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  icon?: LucideIcon;
  loading?: boolean;
  loadingLabel?: string;
  children: ReactNode;
};

export function ActionButton({
  icon: Icon,
  loading = false,
  loadingLabel,
  children,
  className = "",
  disabled,
  ...props
}: ActionButtonProps) {
  return (
    <button
      {...props}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={`inline-flex items-center justify-center gap-2 ${className}`.trim()}
    >
      {loading ? <Spinner /> : Icon ? <Icon size={16} aria-hidden="true" /> : null}
      <span>{loading ? (loadingLabel ?? children) : children}</span>
    </button>
  );
}

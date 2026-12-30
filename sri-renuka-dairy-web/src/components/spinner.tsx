import { LoaderCircle } from "lucide-react";

export function Spinner({
  size = 16,
  className = "",
}: {
  size?: number;
  className?: string;
}) {
  return (
    <LoaderCircle
      aria-hidden="true"
      size={size}
      className={`animate-spin ${className}`.trim()}
    />
  );
}

"use client";

export function PythonChartImage({
  title,
  base64Png,
  className = "",
}: {
  title: string;
  base64Png: string | undefined;
  className?: string;
}) {
  if (!base64Png) {
    return null;
  }
  const src = base64Png.startsWith("data:") ? base64Png : `data:image/png;base64,${base64Png}`;
  return (
    <figure className={className}>
      <img src={src} alt={title} className="h-auto w-full rounded-xl border border-[rgb(136_139_141_/_0.2)]" />
      <figcaption className="sr-only">{title}</figcaption>
    </figure>
  );
}
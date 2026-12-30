import Image from "next/image";

import { RENUKA_LOGO } from "@/features/marketing/brand-assets";

type BrandMarkProps = {
  size?: "sm" | "lg" | "hero";
  preload?: boolean;
};

const sizeClass = {
  sm: "h-12 w-12 sm:h-16 sm:w-16",
  lg: "h-24 w-24 sm:h-28 sm:w-28",
  hero: "h-28 w-28 sm:h-40 sm:w-40 md:h-48 md:w-48 lg:h-64 lg:w-64 xl:h-72 xl:w-72",
} as const;

const imageSizes = {
  sm: "(max-width: 640px) 48px, 64px",
  lg: "112px",
  hero: "(max-width: 640px) 112px, (max-width: 1024px) 192px, 288px",
} as const;

export function BrandMark({ size = "lg", preload = false }: BrandMarkProps) {
  return (
    <div className={`relative shrink-0 overflow-hidden rounded-full ${sizeClass[size]}`}>
      <Image
        src={RENUKA_LOGO}
        alt="Sri Renuka Dairy — Farm to Family"
        fill
        sizes={imageSizes[size]}
        preload={preload}
        className="object-cover"
      />
    </div>
  );
}
import Image from "next/image";

type BrandMarkProps = {
  size?: "sm" | "lg" | "hero";
  preload?: boolean;
};

const plateClass = {
  sm: "h-12 w-12 p-1 sm:h-16 sm:w-16 sm:p-1.5",
  lg: "h-24 w-24 p-2 sm:h-28 sm:w-28",
  hero: "h-36 w-36 p-3 sm:h-56 sm:w-56 sm:p-4 lg:h-72 lg:w-72 lg:p-5",
} as const;

const imageSizes = {
  sm: "(max-width: 640px) 40px, 52px",
  lg: "96px",
  hero: "(max-width: 640px) 144px, 260px",
} as const;

export function BrandMark({ size = "lg", preload = false }: BrandMarkProps) {
  return (
    <div
      className={`relative shrink-0 overflow-hidden rounded-full shadow-[0_14px_30px_rgba(0,49,60,0.18)] ${plateClass[size]}`}
      style={{ background: "var(--brand-gradient)" }}
    >
      <div className="relative h-full w-full overflow-hidden rounded-full bg-[#ffffff]">
        <Image
          src="/image.png"
          alt="Farm to Family"
          fill
          sizes={imageSizes[size]}
          preload={preload}
          className="object-contain p-[8%]"
        />
      </div>
    </div>
  );
}

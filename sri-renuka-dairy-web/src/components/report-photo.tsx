"use client";

import { useState } from "react";

import { Spinner } from "@/components/spinner";

export function ReportPhoto({ src, alt }: { src: string; alt: string }) {
  const [loaded, setLoaded] = useState(false);

  return (
    <div className="photo-frame mt-3">
      {loaded ? null : (
        <div className="absolute inset-0 flex items-center justify-center text-[#00B2A9]">
          <Spinner size={20} />
        </div>
      )}
      <img
        src={src}
        alt={alt}
        className={`max-h-56 w-full object-contain ${loaded ? "is-loaded" : ""}`}
        onLoad={() => setLoaded(true)}
      />
    </div>
  );
}

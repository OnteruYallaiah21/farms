"use client";

import Image from "next/image";
import { useSyncExternalStore } from "react";

import { RENUKA_HERO, RENUKA_HERO_VIDEO } from "@/features/marketing/brand-assets";

function subscribeReducedMotion(onStoreChange: () => void) {
  const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
  mq.addEventListener("change", onStoreChange);
  return () => mq.removeEventListener("change", onStoreChange);
}

function getReducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function getReducedMotionServer() {
  return false;
}

/** Hero background video with still poster and light scrims for glass copy. */
export function HeroRenukaBackdrop() {
  const prefersReducedMotion = useSyncExternalStore(
    subscribeReducedMotion,
    getReducedMotion,
    getReducedMotionServer,
  );

  return (
    <div className="home-hero__backdrop pointer-events-none absolute inset-0" aria-hidden>
      {prefersReducedMotion ? (
        <Image
          src={RENUKA_HERO}
          alt=""
          fill
          sizes="100vw"
          className="object-contain object-center"
          priority
        />
      ) : (
        <video
          className="absolute inset-0 h-full w-full object-contain object-center"
          autoPlay
          muted
          loop
          playsInline
          poster={RENUKA_HERO}
          preload="auto"
        >
          <source src={RENUKA_HERO_VIDEO} type="video/mp4" />
        </video>
      )}
      <div className="home-hero__scrim home-hero__scrim--fade-bottom" />
    </div>
  );
}
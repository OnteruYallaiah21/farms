import { HomeLanding } from "@/features/marketing/home-landing";
import { hasSession } from "@/lib/auth/session";

export const instant = false;

export default async function HomePage() {
  const signedIn = await hasSession();
  const primaryHref = signedIn ? "/dashboard" : "/login";
  const primaryLabel = signedIn ? "Open dashboard" : "Sign in";

  return (
    <HomeLanding signedIn={signedIn} primaryHref={primaryHref} primaryLabel={primaryLabel} />
  );
}
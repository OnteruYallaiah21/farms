import { redirect } from "next/navigation";

import { hasSession } from "@/lib/auth/session";

export const instant = false;

export default async function FarmsPage() {
  redirect((await hasSession()) ? "/dashboard" : "/");
}

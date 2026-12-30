import { redirect } from "next/navigation";

export default function DailyActivityPage() {
  redirect("/milk-management?tab=feed");
}
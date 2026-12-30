import { redirect } from "next/navigation";

export default function MilkEntryPage() {
  redirect("/milk-management?tab=milk");
}
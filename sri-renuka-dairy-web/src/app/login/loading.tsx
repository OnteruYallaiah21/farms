import { LoadingPanel } from "@/components/status-panel";

export default function Loading() {
  return (
    <div className="flex flex-1 items-center justify-center bg-[#F4F7F8] px-6 py-10">
      <div className="w-full max-w-lg">
        <LoadingPanel message="Opening sign in…" />
      </div>
    </div>
  );
}

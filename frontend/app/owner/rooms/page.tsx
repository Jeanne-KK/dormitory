import type { Metadata } from "next";
import { RoomGrid } from "@/components/owner/room-grid";

export const metadata: Metadata = { title: "ผังห้อง" };

export default function OwnerRoomsPage() {
  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">ผังห้อง</h1>
        <p className="mt-1 text-base text-muted">กดช่องห้องเพื่อดูสรุปและไปรายละเอียด</p>
      </header>
      <RoomGrid />
    </div>
  );
}
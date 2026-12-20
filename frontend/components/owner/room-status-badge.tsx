import type { RoomStatus } from "@/lib/owner-data";
import {
  IconMaintenance,
  IconOccupied,
  IconOverdue,
  IconReserved,
  IconVacant,
} from "@/components/icons";

const config: Record<
  RoomStatus,
  { label: string; className: string; Icon: typeof IconVacant }
> = {
  vacant: {
    label: "ว่าง",
    className: "bg-background text-room-vacant border border-line",
    Icon: IconVacant,
  },
  occupied: {
    label: "มีผู้เช่า",
    className: "bg-ok-bg text-room-occupied",
    Icon: IconOccupied,
  },
  overdue: {
    label: "ค้างชำระ",
    className: "bg-red-50 text-danger",
    Icon: IconOverdue,
  },
  maintenance: {
    label: "ซ่อมบำรุง",
    className: "bg-warning-bg text-room-maintenance",
    Icon: IconMaintenance,
  },
  reserved: {
    label: "จอง",
    className: "bg-sky-50 text-room-reserved",
    Icon: IconReserved,
  },
};

export function RoomStatusBadge({ status }: { status: RoomStatus }) {
  const { label, className, Icon } = config[status];
  return (
    <span
      className={`inline-flex min-h-[1.75rem] items-center gap-1.5 rounded-full px-2.5 py-0.5 text-sm font-medium ${className}`}
    >
      <Icon className="h-4 w-4 shrink-0" />
      {label}
    </span>
  );
}
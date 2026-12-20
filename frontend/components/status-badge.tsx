import type { TenantBillStatus } from "@/lib/billing-map";

type BadgeStatus = TenantBillStatus;

const labels: Record<BadgeStatus, string> = {
  unpaid: "ค้างชำระ",
  pending_review: "รอตรวจสลิป",
  paid: "ชำระแล้ว",
  overdue: "เกินกำหนด",
};

const styles: Record<BadgeStatus, string> = {
  unpaid: "bg-red-50 text-danger",
  pending_review: "bg-warning-bg text-warning",
  paid: "bg-ok-bg text-accent-strong",
  overdue: "bg-red-50 text-danger",
};

export function StatusBadge({ status }: { status: BadgeStatus }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium ${styles[status]}`}
    >
      {labels[status]}
    </span>
  );
}

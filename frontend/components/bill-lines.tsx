import { formatBaht } from "@/lib/format";

export function BillLines({
  items,
}: {
  items: { label: string; detail?: string; amount: number }[];
}) {
  const total = items.reduce((sum, item) => sum + item.amount, 0);

  return (
    <div className="overflow-hidden rounded-2xl border border-line bg-surface">
      {items.map((item) => (
        <div
          key={item.label}
          className="flex items-start justify-between gap-4 border-b border-line px-4 py-3"
        >
          <div>
            <p className="font-medium">{item.label}</p>
            {item.detail ? <p className="text-sm text-muted">{item.detail}</p> : null}
          </div>
          <p className="shrink-0 tabular-nums">{formatBaht(item.amount)}</p>
        </div>
      ))}
      <div className="flex items-center justify-between gap-4 px-4 py-3">
        <p className="font-semibold">รวม</p>
        <p className="text-lg font-semibold tabular-nums">{formatBaht(total)}</p>
      </div>
    </div>
  );
}

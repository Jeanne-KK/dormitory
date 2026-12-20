"use client";

import { useMemo, useState } from "react";
import { useOwner } from "@/components/owner/owner-provider";
import { getRoom, maskNationalId } from "@/lib/owner-data";
import { formatBaht, formatThaiDate } from "@/lib/format";
import { OwnerDrawer } from "@/components/owner/owner-drawer";
import type { Tenant } from "@/lib/owner-data";

export default function OwnerTenantsPage() {
  const { tenants, rooms, bills } = useOwner();
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState<Tenant | null>(null);

  const rows = useMemo(() => {
    return tenants
      .map((tenant) => {
        const room = getRoom(tenant.roomId, rooms);
        const due = bills
          .filter(
            (b) =>
              b.roomId === tenant.roomId &&
              (b.status === "overdue" || b.status === "issued" || b.status === "pending_slip"),
          )
          .reduce((sum, b) => sum + b.rent + b.water + b.electric + b.common, 0);
        const daysLeft = Math.ceil(
          (new Date(`${tenant.contractEnd}T12:00:00`).getTime() - new Date("2026-11-15T12:00:00").getTime()) /
            86_400_000,
        );
        const contractStatus = daysLeft < 0 ? "หมดแล้ว" : daysLeft <= 30 ? "ใกล้หมด" : "ปกติ";
        return { tenant, room, due, contractStatus };
      })
      .filter(({ tenant, room }) => {
        if (!query.trim()) return true;
        const hay = `${tenant.name} ${room?.number ?? ""}`.toLowerCase();
        return hay.includes(query.toLowerCase());
      });
  }, [bills, query, rooms, tenants]);

  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="text-2xl font-semibold">รายชื่อผู้เช่า</h1>
        <p className="text-base text-muted">กดแถวเพื่อดูโปรไฟล์และเอกสาร</p>
      </header>

      <input
        type="search"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        placeholder="ค้นหาชื่อหรือเลขห้อง"
        className="min-h-11 rounded-2xl border border-line bg-surface px-3 text-base"
      />

      {rows.length === 0 ? (
        <p className="text-muted">ยังไม่มีผู้เช่าตามที่ค้นหา</p>
      ) : (
        <div className="overflow-x-auto rounded-2xl border border-line bg-surface">
          <table className="w-full min-w-[40rem] text-left text-base">
            <thead>
              <tr className="border-b border-line text-muted">
                <th className="px-3 py-3">ชื่อ</th>
                <th className="px-3 py-3">ห้อง</th>
                <th className="px-3 py-3">เบอร์</th>
                <th className="px-3 py-3">สัญญา</th>
                <th className="px-3 py-3">หมดสัญญา</th>
                <th className="px-3 py-3 text-right">ค้างชำระ</th>
              </tr>
            </thead>
            <tbody>
              {rows.map(({ tenant, room, due, contractStatus }) => (
                <tr
                  key={tenant.id}
                  className="cursor-pointer border-b border-line/70 hover:bg-background"
                  onClick={() => setSelected(tenant)}
                >
                  <td className="wrap-anywhere px-3 py-3 font-medium">{tenant.name}</td>
                  <td className="px-3 py-3">{room ? `อาคาร ${room.building} · ${room.number}` : "—"}</td>
                  <td className="px-3 py-3">{tenant.phone}</td>
                  <td className="px-3 py-3">{contractStatus}</td>
                  <td className="px-3 py-3">{formatThaiDate(tenant.contractEnd)}</td>
                  <td className="px-3 py-3 text-right tabular-nums">{formatBaht(due)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <OwnerDrawer open={Boolean(selected)} title={selected?.name ?? ""} onClose={() => setSelected(null)}>
        {selected ? (
            <dl className="grid gap-3 text-base">
              <div>
                <dt className="text-muted">ผู้ติดต่อฉุกเฉิน</dt>
                <dd className="font-medium">
                  {selected.emergencyName} · {selected.emergencyPhone}
                </dd>
              </div>
              <div>
                <dt className="text-muted">บัตรประชาชน</dt>
                <dd>{maskNationalId(selected.nationalId)}</dd>
              </div>
              <div>
                <dt className="text-muted">เอกสาร</dt>
                <dd>
                  <ul className="mt-1 list-disc pl-5">
                    {selected.documents.map((file) => (
                      <li key={file} className="wrap-anywhere">
                        {file}
                      </li>
                    ))}
                  </ul>
                </dd>
              </div>
            </dl>
        ) : null}
      </OwnerDrawer>
    </div>
  );
}
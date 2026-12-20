"use client";

import { averageUtilityUse } from "@/lib/owner-data";
import { computeRoomBill } from "@/lib/owner-billing";

type MeterRowProps = {
  roomId: string;
  roomNumber: string;
  waterPrev: number;
  electricPrev: number;
  water: string;
  electric: string;
  rates: { waterPerUnit: number; electricPerUnit: number; commonFee: number };
  onChange: (field: "water" | "electric", value: string) => void;
  waterInputRef?: (element: HTMLInputElement | null) => void;
  electricInputRef?: (element: HTMLInputElement | null) => void;
  onEnterWater?: () => void;
  onEnterElectric?: () => void;
};

function parseNum(value: string) {
  if (value.trim() === "") return null;
  const n = Number(value);
  return Number.isFinite(n) ? n : null;
}

export function MeterRow({
  roomId,
  roomNumber,
  waterPrev,
  electricPrev,
  water,
  electric,
  rates,
  onChange,
  waterInputRef,
  electricInputRef,
  onEnterWater,
  onEnterElectric,
}: MeterRowProps) {
  const waterVal = parseNum(water);
  const electricVal = parseNum(electric);
  let warn = false;
  let unitsText = "—";

  if (waterVal !== null && electricVal !== null) {
    const bill = computeRoomBill({
      rent: 0,
      waterPrev,
      waterCurrent: waterVal,
      electricPrev,
      electricCurrent: electricVal,
      rates,
    });
    unitsText = `น้ำ ${bill.waterUnits} · ไฟ ${bill.electricUnits}`;
    const avgWater = averageUtilityUse(roomId, "water");
    const avgElectric = averageUtilityUse(roomId, "electric");
    if (waterVal < waterPrev || electricVal < electricPrev) warn = true;
    if (bill.waterUnits > avgWater * 2 || bill.electricUnits > avgElectric * 2) warn = true;
  } else if (waterVal !== null && waterVal < waterPrev) warn = true;
  else if (electricVal !== null && electricVal < electricPrev) warn = true;

  return (
    <tr className={warn ? "bg-warning-bg" : undefined}>
      <td className="whitespace-nowrap px-3 py-3 font-medium">ห้อง {roomNumber}</td>
      <td className="px-3 py-3 tabular-nums text-muted">{waterPrev}</td>
      <td className="px-3 py-3 tabular-nums text-muted">{electricPrev}</td>
      <td className="px-3 py-3">
        <input
          ref={(el) => waterInputRef?.(el)}
          inputMode="numeric"
          enterKeyHint="next"
          value={water}
          onChange={(e) => onChange("water", e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              onEnterWater?.();
            }
          }}
          className="min-h-11 w-24 rounded-xl border border-line bg-surface px-2 text-base tabular-nums"
          aria-label={`ค่ามิเตอร์น้ำใหม่ห้อง ${roomNumber}`}
        />
      </td>
      <td className="px-3 py-3">
        <input
          ref={(el) => electricInputRef?.(el)}
          inputMode="numeric"
          enterKeyHint="next"
          value={electric}
          onChange={(e) => onChange("electric", e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              onEnterElectric?.();
            }
          }}
          className="min-h-11 w-28 rounded-xl border border-line bg-surface px-2 text-base tabular-nums"
          aria-label={`ค่ามิเตอร์ไฟใหม่ห้อง ${roomNumber}`}
        />
      </td>
      <td className="px-3 py-3 text-sm text-muted">{unitsText}</td>
    </tr>
  );
}
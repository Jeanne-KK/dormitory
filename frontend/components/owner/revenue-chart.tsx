"use client";

import type { MonthlyRevenue } from "@/lib/owner-data";

export function RevenueChart({ data }: { data: MonthlyRevenue[] }) {
  const max = Math.max(...data.map((d) => d.amount), 1);
  const width = 320;
  const height = 180;
  const padX = 24;
  const padY = 20;
  const chartW = width - padX * 2;
  const chartH = height - padY * 2;
  const step = chartW / Math.max(data.length - 1, 1);

  const points = data.map((item, index) => {
    const x = padX + index * step;
    const y = padY + chartH - (item.amount / max) * chartH;
    return { x, y, item };
  });

  const line = points.map((p, i) => `${i === 0 ? "M" : "L"} ${p.x} ${p.y}`).join(" ");

  return (
    <svg viewBox={`0 0 ${width} ${height}`} className="h-auto w-full" role="img" aria-label="กราฟรายรับ 6 เดือน">
      <rect x="0" y="0" width={width} height={height} fill="#fffcf8" rx="16" />
      <path d={`${line}`} fill="none" stroke="#3f6b58" strokeWidth="2.5" strokeLinejoin="round" />
      {points.map((p) => (
        <g key={p.item.month}>
          <circle cx={p.x} cy={p.y} r="4" fill="#b5501f" />
          <text x={p.x} y={height - 4} textAnchor="middle" fontSize="11" fill="#6b645c">
            {p.item.label}
          </text>
        </g>
      ))}
    </svg>
  );
}
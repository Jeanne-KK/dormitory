"use client";

import { useOwner } from "@/components/owner/owner-provider";

export function BuildingSwitcher() {
  const { buildingFilter, setBuildingFilter, buildings, loadStatus } = useOwner();

  if (loadStatus !== "ready" || buildings.length === 0) {
    return null;
  }

  const options: { value: string; label: string }[] = [
    { value: "all", label: "ทุกตึก" },
    ...buildings.map((b) => ({ value: b.code, label: b.label })),
  ];

  return (
    <nav aria-label="เลือกตึก">
      <ul className="flex flex-wrap gap-2">
        {options.map((option) => {
          const active = buildingFilter === option.value;
          return (
            <li key={option.value}>
              <button
                type="button"
                onClick={() => setBuildingFilter(option.value)}
                className={`min-h-11 rounded-2xl px-4 text-base ${
                  active
                    ? "bg-owner-primary font-semibold text-white"
                    : "border border-line bg-surface text-foreground"
                }`}
              >
                {option.label}
              </button>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

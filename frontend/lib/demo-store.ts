"use client";

import { useSyncExternalStore } from "react";

const SLIPS_KEY = "domi.slips";
const MOVE_OUT_KEY = "domi.moveOut";
const CHANGE_EVENT = "domi-demo";

export type SlipRecord = {
  billId: string;
  fileName: string;
  submittedAt: string;
};

export type MoveOutRecord = {
  date: string;
  reason: string;
  note: string;
  submittedAt: string;
};

function subscribe(onStoreChange: () => void) {
  window.addEventListener(CHANGE_EVENT, onStoreChange);
  window.addEventListener("storage", onStoreChange);
  return () => {
    window.removeEventListener(CHANGE_EVENT, onStoreChange);
    window.removeEventListener("storage", onStoreChange);
  };
}

function readKey(key: string) {
  try {
    return sessionStorage.getItem(key) ?? "";
  } catch {
    return "";
  }
}

function writeKey(key: string, value: string) {
  sessionStorage.setItem(key, value);
  window.dispatchEvent(new Event(CHANGE_EVENT));
}

function parseSlips(raw: string): Record<string, SlipRecord> {
  if (!raw) return {};
  try {
    const value: unknown = JSON.parse(raw);
    if (!value || typeof value !== "object") return {};
    const slips: Record<string, SlipRecord> = {};
    for (const [billId, item] of Object.entries(value)) {
      if (!item || typeof item !== "object") continue;
      const record = item as Partial<SlipRecord>;
      if (
        record.billId === billId &&
        typeof record.fileName === "string" &&
        typeof record.submittedAt === "string"
      ) {
        slips[billId] = {
          billId,
          fileName: record.fileName,
          submittedAt: record.submittedAt,
        };
      }
    }
    return slips;
  } catch {
    return {};
  }
}

function parseMoveOut(raw: string): MoveOutRecord | null {
  if (!raw) return null;
  try {
    const value: unknown = JSON.parse(raw);
    if (!value || typeof value !== "object") return null;
    const record = value as Partial<MoveOutRecord>;
    if (
      typeof record.date === "string" &&
      typeof record.reason === "string" &&
      typeof record.note === "string" &&
      typeof record.submittedAt === "string"
    ) {
      return {
        date: record.date,
        reason: record.reason,
        note: record.note,
        submittedAt: record.submittedAt,
      };
    }
    return null;
  } catch {
    return null;
  }
}

export function useSlips() {
  const raw = useSyncExternalStore(subscribe, () => readKey(SLIPS_KEY), () => "");
  return parseSlips(raw);
}

export function useMoveOut() {
  const raw = useSyncExternalStore(
    subscribe,
    () => readKey(MOVE_OUT_KEY),
    () => "",
  );
  return parseMoveOut(raw);
}

export function submitSlip(record: SlipRecord) {
  const slips = parseSlips(readKey(SLIPS_KEY));
  slips[record.billId] = record;
  writeKey(SLIPS_KEY, JSON.stringify(slips));
}

export function submitMoveOut(record: MoveOutRecord) {
  writeKey(MOVE_OUT_KEY, JSON.stringify(record));
}

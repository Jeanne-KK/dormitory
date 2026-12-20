"use client";

import { useState, type FormEvent } from "react";
import { useOwner } from "@/components/owner/owner-provider";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

export default function OwnerSettingsPage() {
  const { user } = useAuth();
  const canUpdateDorm = hasPermission(user, Permission.DormUpdate);
  const { dorm, rates, dormSettings, loadStatus, loadError, reload, saveSettings, saving } =
    useOwner();
  const [form, setForm] = useState<{
    name: string;
    shortName: string;
    waterPerUnit: string;
    electricPerUnit: string;
    commonFee: string;
    lateFeePerDay: string;
    promptPayId: string;
    promptPayName: string;
    noticeDays: string;
    contractTerms: string;
  } | null>(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  if (loadStatus === "loading") {
    return (
      <p className="text-base text-muted" role="status">
        กำลังโหลดการตั้งค่า…
      </p>
    );
  }

  if (loadStatus === "error") {
    return (
      <div className="rounded-2xl border border-line bg-surface p-4">
        <p className="text-base text-muted">{loadError}</p>
        {canUpdateDorm ? <button
          type="button"
          onClick={() => {
            void reload();
          }}
          className="mt-3 min-h-11 rounded-2xl bg-owner-primary px-5 font-semibold text-white"
        >
          ลองใหม่
        </button> : null}
      </div>
    );
  }

  if (!dorm) {
    return (
      <div className="rounded-2xl border border-line bg-surface p-4">
        <h1 className="text-lg font-semibold">ยังไม่มีหอพักในระบบ</h1>
        <p className="mt-2 text-base text-muted">สร้างหอพักก่อนจึงจะตั้งค่าได้</p>
      </div>
    );
  }

  const values = form ?? {
    name: dorm.name,
    shortName: dorm.shortName,
    waterPerUnit: String(rates.waterPerUnit),
    electricPerUnit: String(rates.electricPerUnit),
    commonFee: String(rates.commonFee),
    lateFeePerDay: String(dormSettings.lateFeePerDay),
    promptPayId: dormSettings.promptPayId,
    promptPayName: dormSettings.promptPayName,
    noticeDays: String(dormSettings.noticeDays),
    contractTerms: dormSettings.contractTerms,
  };

  function set<K extends keyof typeof values>(key: K, value: string) {
    setForm({ ...values, [key]: value });
    setMessage("");
    setError("");
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setMessage("");
    const money = (value: string) => Number(value);
    const waterPerUnit = money(values.waterPerUnit);
    const electricPerUnit = money(values.electricPerUnit);
    const commonFee = money(values.commonFee);
    const lateFeePerDay = money(values.lateFeePerDay);
    const noticeDays = Number(values.noticeDays);
    if (
      !Number.isFinite(waterPerUnit) ||
      waterPerUnit < 0 ||
      !Number.isFinite(electricPerUnit) ||
      electricPerUnit < 0 ||
      !Number.isFinite(commonFee) ||
      commonFee < 0 ||
      !Number.isFinite(lateFeePerDay) ||
      lateFeePerDay < 0
    ) {
      setError("ค่าตัวเลขไม่ถูกต้อง (ต้องเป็นจำนวนไม่ติดลบ)");
      return;
    }
    if (!Number.isInteger(noticeDays) || noticeDays < 1 || noticeDays > 365) {
      setError("จำนวนวันแจ้งล่วงหน้าต้องเป็นเลข 1-365");
      return;
    }
    try {
      await saveSettings({
        name: values.name.trim(),
        shortName: values.shortName.trim(),
        waterPerUnit,
        electricPerUnit,
        commonFee,
        lateFeePerDay,
        promptPayId: values.promptPayId.trim(),
        promptPayName: values.promptPayName.trim(),
        noticeDays,
        contractTerms: values.contractTerms,
      });
      setForm(null);
      setMessage("บันทึกการตั้งค่าแล้ว");
    } catch (err) {
      setError(err instanceof Error ? err.message : "บันทึกไม่สำเร็จ");
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold">ตั้งค่า</h1>
        <p className="text-base text-muted">การตั้งค่าของ {dorm.name}</p>
      </header>

      <form className="flex flex-col gap-6" onSubmit={submit}>
        <fieldset className="rounded-2xl border border-line bg-surface p-4">
          <legend className="px-1 text-lg font-semibold">ข้อมูลหอ</legend>
          <label className="mt-3 flex flex-col gap-1.5 text-base">
            ชื่อหอ
            <input
              value={values.name}
              onChange={(e) => set("name", e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
              required
            />
          </label>
          <label className="mt-3 flex flex-col gap-1.5 text-base">
            ชื่อย่อ
            <input
              value={values.shortName}
              onChange={(e) => set("shortName", e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
              required
            />
          </label>
        </fieldset>

        <fieldset className="rounded-2xl border border-line bg-surface p-4">
          <legend className="px-1 text-lg font-semibold">อัตราค่าน้ำ-ไฟและส่วนกลาง</legend>
          <div className="mt-3 grid gap-3 sm:grid-cols-3">
            <Field
              label="ค่าน้ำต่อหน่วย (บาท)"
              value={values.waterPerUnit}
              onChange={(v) => set("waterPerUnit", v)}
            />
            <Field
              label="ค่าไฟต่อหน่วย (บาท)"
              value={values.electricPerUnit}
              onChange={(v) => set("electricPerUnit", v)}
            />
            <Field
              label="ค่าส่วนกลาง (บาท/เดือน)"
              value={values.commonFee}
              onChange={(v) => set("commonFee", v)}
            />
          </div>
        </fieldset>

        <fieldset className="rounded-2xl border border-line bg-surface p-4">
          <legend className="px-1 text-lg font-semibold">ค่าปรับและพร้อมเพย์</legend>
          <div className="mt-3 grid gap-3 sm:grid-cols-2">
            <Field
              label="ค่าปรับล่าช้าต่อวัน (บาท)"
              value={values.lateFeePerDay}
              onChange={(v) => set("lateFeePerDay", v)}
            />
            <label className="flex flex-col gap-1.5 text-base">
              พร้อมเพย์
              <input
                value={values.promptPayId}
                onChange={(e) => set("promptPayId", e.target.value)}
                className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
                placeholder="เบอร์โทรหรือเลขบัตร 10-13 หลัก"
              />
            </label>
          </div>
          <label className="mt-3 flex flex-col gap-1.5 text-base">
            ชื่อบัญชีรับเงิน
            <input
              value={values.promptPayName}
              onChange={(e) => set("promptPayName", e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
            />
          </label>
        </fieldset>

        <fieldset className="rounded-2xl border border-line bg-surface p-4">
          <legend className="px-1 text-lg font-semibold">สัญญาเช่า</legend>
          <label className="mt-3 flex flex-col gap-1.5 text-base">
            แจ้งย้ายออกล่วงหน้า (วัน)
            <input
              type="number"
              min={1}
              max={365}
              value={values.noticeDays}
              onChange={(e) => set("noticeDays", e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
            />
          </label>
          <label className="mt-3 flex flex-col gap-1.5 text-base">
            เงื่อนไขสัญญา
            <textarea
              value={values.contractTerms}
              onChange={(e) => set("contractTerms", e.target.value)}
              rows={6}
              className="rounded-2xl border border-line bg-background px-3 py-2"
              placeholder="เงื่อนไขที่แสดงในหน้าสัญญาของผู้เช่า"
            />
          </label>
        </fieldset>

        {message ? (
          <p className="text-sm text-room-occupied" role="status">
            {message}
          </p>
        ) : null}
        {error ? (
          <p className="text-sm text-danger" role="alert">
            {error}
          </p>
        ) : null}

        <button
          type="submit"
          disabled={saving}
          className="min-h-11 self-start rounded-2xl bg-owner-primary px-5 font-semibold text-white disabled:opacity-60"
        >
          {saving ? "กำลังบันทึก…" : "บันทึก"}
        </button>
      </form>
    </div>
  );
}

function Field({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <label className="flex flex-col gap-1.5 text-base">
      {label}
      <input
        type="number"
        min={0}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
      />
    </label>
  );
}

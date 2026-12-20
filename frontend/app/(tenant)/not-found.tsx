import Link from "next/link";

export default function NotFound() {
  return (
    <div className="flex min-h-dvh flex-col items-center justify-center bg-background px-4 py-8 text-center">
      <h1 className="text-2xl font-semibold tracking-tight">ไม่พบหน้านี้</h1>
      <p className="mt-2 max-w-md text-base leading-6 text-muted">
        ลิงก์อาจหมดอายุ หรือรายการนี้ไม่มีในระบบ
      </p>
      <div className="mt-6 flex flex-wrap items-center justify-center gap-3">
        <Link
          href="/"
          className="inline-flex h-12 min-h-11 items-center justify-center rounded-2xl bg-accent px-5 text-base font-semibold text-white"
        >
          พอร์ทัลผู้เช่า
        </Link>
        <Link
          href="/owner"
          className="inline-flex h-12 min-h-11 items-center justify-center rounded-2xl border border-line bg-surface px-5 text-base font-semibold"
        >
          พอร์ทัลเจ้าของหอ
        </Link>
      </div>
    </div>
  );
}
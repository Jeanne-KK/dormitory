"use client";

import Link from "next/link";

export function AuthPageFrame({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children: React.ReactNode;
}) {
  return (
    <div className="flex min-h-dvh items-center justify-center bg-background px-4 py-8">
      <div className="w-full max-w-md rounded-3xl border border-line bg-surface px-5 py-8 shadow-sm">
        <p className="text-lg font-semibold tracking-tight">โดมิ</p>
        <h1 className="mt-4 text-2xl font-semibold tracking-tight">{title}</h1>
        <p className="mt-1 text-sm text-muted">{description}</p>
        <div className="mt-6">{children}</div>
      </div>
    </div>
  );
}

export function Field({
  label,
  error,
  children,
}: {
  label: string;
  error?: string;
  children: React.ReactNode;
}) {
  return (
    <label className="flex flex-col gap-1.5 text-sm">
      {label}
      {children}
      {error ? <span className="text-sm text-danger">{error}</span> : null}
    </label>
  );
}

export const inputClassName =
  "min-h-11 rounded-2xl border border-line bg-background px-3 text-base text-foreground";

export function AuthAltLink({ href, prompt, action }: { href: string; prompt: string; action: string }) {
  return (
    <p className="mt-6 text-center text-sm text-muted">
      {prompt}{" "}
      <Link href={href} className="font-medium text-accent">
        {action}
      </Link>
    </p>
  );
}

export function FormError({ message }: { message?: string }) {
  if (!message) return null;
  return (
    <p role="alert" className="rounded-2xl bg-warning-bg px-3 py-2 text-sm text-danger">
      {message}
    </p>
  );
}

export function SubmitButton({ pending, label }: { pending: boolean; label: string }) {
  return (
    <button
      type="submit"
      disabled={pending}
      className="min-h-11 rounded-2xl bg-accent px-5 font-semibold text-white disabled:opacity-60"
    >
      {pending ? "กำลังดำเนินการ…" : label}
    </button>
  );
}

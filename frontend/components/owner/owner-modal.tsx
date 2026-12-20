"use client";

import { useEffect, useId, useRef } from "react";
import { IconClose } from "@/components/icons";

type OwnerModalProps = {
  open: boolean;
  title: string;
  onClose: () => void;
  children: React.ReactNode;
  footer?: React.ReactNode;
  size?: "md" | "lg" | "full";
};

export function OwnerModal({ open, title, onClose, children, footer, size = "md" }: OwnerModalProps) {
  const titleId = useId();
  const panelRef = useRef<HTMLDivElement>(null);
  const lastFocus = useRef<HTMLElement | null>(null);

  useEffect(() => {
    if (!open) return;
    lastFocus.current = document.activeElement as HTMLElement | null;
    const panel = panelRef.current;
    const focusable = panel?.querySelector<HTMLElement>(
      'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
    );
    focusable?.focus();

    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
      if (event.key !== "Tab" || !panel) return;
      const items = panel.querySelectorAll<HTMLElement>(
        'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
      );
      if (items.length === 0) return;
      const first = items[0]!;
      const last = items[items.length - 1]!;
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    };

    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      lastFocus.current?.focus();
    };
  }, [onClose, open]);

  if (!open) return null;

  const widthClass =
    size === "full"
      ? "fixed inset-0 z-50 flex flex-col bg-surface"
      : size === "lg"
        ? "fixed inset-x-0 bottom-0 z-50 max-h-[92dvh] rounded-t-3xl bg-surface md:inset-auto md:left-1/2 md:top-1/2 md:w-full md:max-w-lg md:-translate-x-1/2 md:-translate-y-1/2 md:rounded-3xl"
        : "fixed inset-x-4 top-1/2 z-50 max-h-[85dvh] w-auto -translate-y-1/2 rounded-3xl bg-surface md:left-1/2 md:w-full md:max-w-md md:-translate-x-1/2";

  return (
  <div className="fixed inset-0 z-50 flex">
      <button
        type="button"
        className="absolute inset-0 bg-foreground/40"
        aria-label="ปิด"
        onClick={onClose}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={widthClass}
      >
        <div className="flex items-center justify-between border-b border-line px-4 py-3 md:px-5">
          <h2 id={titleId} className="text-lg font-semibold wrap-anywhere">
            {title}
          </h2>
          <button
            type="button"
            className="flex h-11 w-11 items-center justify-center rounded-xl hover:bg-background"
            onClick={onClose}
            aria-label="ปิดหน้าต่าง"
          >
            <IconClose className="h-5 w-5" />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto px-4 py-4 md:px-5">{children}</div>
        {footer ? <div className="border-t border-line px-4 py-3 md:px-5">{footer}</div> : null}
      </div>
    </div>
  );
}
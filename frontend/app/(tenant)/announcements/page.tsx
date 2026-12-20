import type { Metadata } from "next";
import Link from "next/link";
import { PageHeader } from "@/components/page-header";
import { formatThaiDate } from "@/lib/format";
import { announcements } from "@/lib/mock-data";

export const metadata: Metadata = {
  title: "ประกาศ",
};

export default function AnnouncementsPage() {
  return (
    <>
      <PageHeader title="ประกาศ" backHref="/dorm" backLabel="หอพัก" />
      <ul className="flex flex-col gap-3">
        {announcements.map((item) => (
          <li key={item.id}>
            <Link
              href={`/announcements/${item.id}`}
              className="block rounded-2xl border border-line bg-surface px-4 py-4 transition-colors hover:bg-white"
            >
              <div className="flex items-start justify-between gap-3">
                <p className="font-medium">{item.title}</p>
                {item.pinned ? (
                  <span className="shrink-0 text-xs font-medium text-accent">ปักหมุด</span>
                ) : null}
              </div>
              <p className="mt-1 text-sm text-muted">{formatThaiDate(item.date)}</p>
              <p className="mt-2 text-sm leading-6">{item.body[0]}</p>
            </Link>
          </li>
        ))}
      </ul>
    </>
  );
}

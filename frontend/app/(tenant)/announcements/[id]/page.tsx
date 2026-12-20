import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { PageHeader } from "@/components/page-header";
import { formatThaiDate } from "@/lib/format";
import { announcements, getAnnouncement } from "@/lib/mock-data";

export function generateStaticParams() {
  return announcements.map((item) => ({ id: item.id }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ id: string }>;
}): Promise<Metadata> {
  const { id } = await params;
  const announcement = getAnnouncement(id);
  return { title: announcement ? announcement.title : "ประกาศ" };
}

export default function AnnouncementPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  return (
    <Suspense fallback={<p className="text-sm text-muted">กำลังโหลดประกาศ...</p>}>
      <AnnouncementDetail params={params} />
    </Suspense>
  );
}

async function AnnouncementDetail({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const announcement = getAnnouncement(id);
  if (!announcement) notFound();

  return (
    <>
      <PageHeader
        title={announcement.title}
        description={formatThaiDate(announcement.date)}
        backHref="/announcements"
        backLabel="ประกาศ"
      />
      {announcement.pinned ? <p className="mb-3 text-sm font-medium text-accent">ปักหมุด</p> : null}
      <div className="flex flex-col gap-4">
        {announcement.body.map((paragraph) => (
          <p key={paragraph} className="leading-7">
            {paragraph}
          </p>
        ))}
      </div>
    </>
  );
}

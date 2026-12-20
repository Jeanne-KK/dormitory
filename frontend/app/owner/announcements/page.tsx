"use client";

import { useState } from "react";
import { useOwner } from "@/components/owner/owner-provider";
import { formatThaiDate } from "@/lib/format";

export default function OwnerAnnouncementsPage() {
  const { announcements, addAnnouncement } = useOwner();
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [pinned, setPinned] = useState(false);

  const submit = (event: React.FormEvent) => {
    event.preventDefault();
    if (!title.trim() || !body.trim()) return;
    addAnnouncement({ title: title.trim(), body: body.trim(), pinned });
    setTitle("");
    setBody("");
    setPinned(false);
  };

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold">ประกาศ</h1>
        <p className="text-base text-muted">สร้างประกาศใหม่หรือปักหมุดข่าวสำคัญ</p>
      </header>

      <form onSubmit={submit} className="rounded-2xl border border-line bg-surface p-4">
        <h2 className="mb-3 text-lg font-semibold">สร้างประกาศ</h2>
        <label className="mb-3 flex flex-col gap-1.5 text-base">
          หัวข้อ
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            className="min-h-11 rounded-2xl border border-line px-3"
            required
          />
        </label>
        <label className="mb-3 flex flex-col gap-1.5 text-base">
          เนื้อหา
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            rows={4}
            className="rounded-2xl border border-line px-3 py-2 text-base"
            required
          />
        </label>
        <label className="mb-4 flex min-h-11 items-center gap-3 text-base">
          <input type="checkbox" checked={pinned} onChange={(e) => setPinned(e.target.checked)} className="h-5 w-5" />
          ปักหมุดประกาศนี้
        </label>
        <button type="submit" className="min-h-11 rounded-2xl bg-owner-primary px-5 font-semibold text-white">
          บันทึกประกาศ (ตัวอย่าง)
        </button>
      </form>

      <section>
        <h2 className="mb-3 text-lg font-semibold">รายการประกาศ</h2>
        {announcements.length === 0 ? (
          <p className="text-muted">ยังไม่มีประกาศ</p>
        ) : (
          <ul className="flex flex-col gap-3">
            {announcements.map((item) => (
              <li key={item.id} className="rounded-2xl border border-line bg-surface p-4">
                <div className="flex flex-wrap items-center gap-2">
                  <h3 className="text-lg font-semibold wrap-anywhere">{item.title}</h3>
                  {item.pinned ? (
                    <span className="rounded-full bg-ok-bg px-2 py-0.5 text-sm text-room-occupied">ปักหมุด</span>
                  ) : null}
                </div>
                <p className="text-sm text-muted">{formatThaiDate(item.date)}</p>
                <p className="mt-2 text-base wrap-anywhere">{item.body}</p>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}

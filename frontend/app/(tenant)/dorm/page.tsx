import type { Metadata } from "next";
import { LinkRow } from "@/components/link-row";
import { PageHeader } from "@/components/page-header";

export const metadata: Metadata = {
  title: "หอพัก",
};

export default function DormPage() {
  return (
    <>
      <PageHeader title="หอพัก" description="ประกาศ กฎ และสัญญาเช่า" />
      <div className="flex flex-col gap-3">
        <LinkRow href="/announcements" title="ประกาศ" description="ข่าวสารและการปิดระบบจากหอ" />
        <LinkRow href="/rules" title="กฎหอ" description="ส่วนกลาง ความสะอาด และค่าปรับ" />
        <LinkRow href="/contract" title="สัญญาเช่า" description="ห้อง ค่าเช่า มัดจำ และวันสิ้นสุด" />
      </div>
    </>
  );
}

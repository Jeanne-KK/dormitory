import type { Metadata } from "next";
import { PageHeader } from "@/components/page-header";
import { ruleGroups } from "@/lib/mock-data";

export const metadata: Metadata = {
  title: "กฎหอ",
};

export default function RulesPage() {
  return (
    <>
      <PageHeader title="กฎหอ" description="ใช้พื้นที่ส่วนกลางและอยู่ร่วมกัน" backHref="/dorm" backLabel="หอพัก" />
      <div className="flex flex-col gap-4">
        {ruleGroups.map((group) => (
          <section key={group.title} className="rounded-2xl border border-line bg-surface px-4 py-4">
            <h2 className="font-semibold">{group.title}</h2>
            <ul className="mt-3 flex flex-col gap-2">
              {group.items.map((item) => (
                <li key={item} className="flex gap-2 text-sm leading-6">
                  <span aria-hidden="true" className="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-accent" />
                  <span>{item}</span>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </>
  );
}

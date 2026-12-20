import type { Metadata } from "next";
import { BillList } from "@/components/bill-list";
import { PageHeader } from "@/components/page-header";

export const metadata: Metadata = {
  title: "บิลและประวัติ",
};

export default function BillsPage() {
  return (
    <>
      <PageHeader
        title="บิลและประวัติ"
        description="บิลที่ยังต้องจ่าย และรายการที่ชำระแล้ว"
      />
      <BillList />
    </>
  );
}

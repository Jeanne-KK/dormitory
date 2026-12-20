import type { Metadata } from "next";
import { MoveOutForm } from "@/components/move-out-form";
import { PageHeader } from "@/components/page-header";
import { contract } from "@/lib/mock-data";

export const metadata: Metadata = {
  title: "แจ้งย้ายออก",
};

export default function MoveOutPage() {
  return (
    <>
      <PageHeader
        title="แจ้งย้ายออก"
        description={`แจ้งล่วงหน้า ${contract.noticeDays} วันก่อนวันที่ย้าย`}
        backHref="/me"
        backLabel="ฉัน"
      />
      <MoveOutForm />
    </>
  );
}

import type { Metadata } from "next";
import { SimpleAuthShell } from "@/components/simple-auth-shell";
import { AdminPlaceholder } from "./admin-placeholder";

export const metadata: Metadata = {
  title: "ผู้ดูแลระบบ",
};

export default function AdminPage() {
  return (
    <SimpleAuthShell>
      <AdminPlaceholder />
    </SimpleAuthShell>
  );
}

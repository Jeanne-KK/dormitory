import type { Metadata } from "next";
import { SimpleAuthShell } from "@/components/simple-auth-shell";
import { RolesAdmin } from "./roles-admin";

export const metadata: Metadata = { title: "จัดการบทบาทและสิทธิ์" };

export default function AdminRolesPage() {
  return (
    <SimpleAuthShell>
      <RolesAdmin />
    </SimpleAuthShell>
  );
}

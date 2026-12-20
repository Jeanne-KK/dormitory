import type { Metadata } from "next";
import { SimpleAuthShell } from "@/components/simple-auth-shell";
import { UsersAdmin } from "./users-admin";

export const metadata: Metadata = { title: "จัดการบทบาทผู้ใช้" };

export default function AdminUsersPage() {
  return (
    <SimpleAuthShell>
      <UsersAdmin />
    </SimpleAuthShell>
  );
}

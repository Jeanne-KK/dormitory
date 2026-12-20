import type { Metadata } from "next";
import { RoleAwareShell } from "@/components/simple-auth-shell";
import { MePage } from "./me-page";

export const metadata: Metadata = {
  title: "ฉัน",
};

export default function MeRoute() {
  return (
    <RoleAwareShell>
      <MePage />
    </RoleAwareShell>
  );
}

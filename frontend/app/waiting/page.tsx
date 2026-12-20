import type { Metadata } from "next";
import { SimpleAuthShell } from "@/components/simple-auth-shell";
import { WaitingPanel } from "./waiting-panel";

export const metadata: Metadata = {
  title: "รอการผูกห้อง",
};

export default function WaitingPage() {
  return (
    <SimpleAuthShell>
      <WaitingPanel />
    </SimpleAuthShell>
  );
}

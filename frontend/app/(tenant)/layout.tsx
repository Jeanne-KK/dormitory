import { AppShell } from "@/components/app-shell";
import { TenantProvider } from "@/components/tenant/tenant-provider";

export default function TenantLayout({ children }: { children: React.ReactNode }) {
  return (
    <AppShell>
      <TenantProvider>{children}</TenantProvider>
    </AppShell>
  );
}
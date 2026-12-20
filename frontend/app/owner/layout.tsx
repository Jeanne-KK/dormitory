import type { Metadata } from "next";
import { Anuphan } from "next/font/google";
import { OwnerProvider } from "@/components/owner/owner-provider";
import { OwnerShell } from "@/components/owner/owner-shell";

const anuphan = Anuphan({
  subsets: ["latin", "thai"],
  weight: ["400", "500", "600", "700"],
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "เจ้าของหอ · โดมิ",
    template: "%s · เจ้าของหอ",
  },
  description: "พอร์ทัลเจ้าของหอพักโดมิ จัดการห้องและบิล",
};

export default function OwnerLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className={anuphan.className}>
      <OwnerProvider>
        <OwnerShell>{children}</OwnerShell>
      </OwnerProvider>
    </div>
  );
}
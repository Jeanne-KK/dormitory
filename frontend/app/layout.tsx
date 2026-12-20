import type { Metadata, Viewport } from "next";
import { Sarabun } from "next/font/google";
import { Providers } from "@/components/providers";
import "./globals.css";

const sarabun = Sarabun({
  subsets: ["latin", "thai"],
  weight: ["400", "500", "600", "700"],
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "โดมิ",
    template: "%s · โดมิ",
  },
  description: "พอร์ทัลผู้เช่าหอพักโดมิ สำหรับดูบิล ชำระเงิน และข่าวสารจากหอ",
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#f3efe7",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="th" className="h-full">
      <body className={`${sarabun.className} min-h-full antialiased`}>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}

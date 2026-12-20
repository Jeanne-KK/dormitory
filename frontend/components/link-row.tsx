import Link from "next/link";
import { IconChevron } from "@/components/icons";

export function LinkRow({
  href,
  title,
  description,
}: {
  href: string;
  title: string;
  description?: string;
}) {
  return (
    <Link
      href={href}
      className="flex min-h-16 items-center justify-between gap-3 rounded-2xl border border-line bg-surface px-4 py-3 transition-colors hover:bg-white"
    >
      <span>
        <span className="block font-medium">{title}</span>
        {description ? (
          <span className="mt-0.5 block text-sm leading-5 text-muted">{description}</span>
        ) : null}
      </span>
      <IconChevron className="h-5 w-5 shrink-0 text-muted" />
    </Link>
  );
}

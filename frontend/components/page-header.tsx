import Link from "next/link";

export function PageHeader({
  title,
  description,
  backHref,
  backLabel = "กลับ",
}: {
  title: string;
  description?: string;
  backHref?: string;
  backLabel?: string;
}) {
  return (
    <header className="mb-5">
      {backHref ? (
        <Link
          href={backHref}
          className="mb-3 inline-flex min-h-11 items-center gap-1 text-sm font-medium text-accent"
        >
          <span aria-hidden="true">←</span>
          {backLabel}
        </Link>
      ) : null}
      <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
      {description ? <p className="mt-1 text-sm leading-6 text-muted">{description}</p> : null}
    </header>
  );
}

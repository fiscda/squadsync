import Link from "next/link";

/** The Squad Sync mark: two overlapping circles, the squad in sync. */
function Mark() {
  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden="true"
      className="size-6 shrink-0 rounded-md bg-accent text-on-accent"
    >
      <circle
        cx="9.5"
        cy="12"
        r="4.25"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.9"
      />
      <circle
        cx="14.5"
        cy="12"
        r="4.25"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.9"
      />
    </svg>
  );
}

export function Logo() {
  return (
    <Link
      href="/"
      className="flex items-center gap-2 rounded-md text-[0.9375rem] font-semibold tracking-tight"
    >
      <Mark />
      <span className="whitespace-nowrap max-sm:sr-only">Squad Sync</span>
    </Link>
  );
}

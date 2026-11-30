import { ChevronRight } from "lucide-react";
import Link from "next/link";
import type { CsoportSummary } from "@/lib/backend";

/** The Felhasználó's Csoports as one list of rows. */
export function CsoportList({ csoportok }: { csoportok: CsoportSummary[] }) {
  return (
    <ul className="flex flex-col divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface">
      {csoportok.map((csoport) => (
        <li key={csoport.id}>
          <Link
            href={`/csoportok/${csoport.id}`}
            className="group flex items-center gap-3 px-4 py-3 transition-colors hover:bg-subtle"
          >
            <span
              aria-hidden="true"
              className="grid size-9 shrink-0 place-items-center rounded-lg bg-accent-soft text-sm font-semibold text-accent-ink"
            >
              {(csoport.name.trim()[0] ?? "?").toLocaleUpperCase("hu-HU")}
            </span>
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="truncate font-medium">{csoport.name}</span>
              <span className="tabular text-sm text-muted">
                {csoport.admin ? "Admin · " : ""}
                {csoport.tagCount} tag
              </span>
            </span>
            <ChevronRight
              aria-hidden="true"
              className="size-4 shrink-0 text-muted transition-transform group-hover:translate-x-0.5"
            />
          </Link>
        </li>
      ))}
    </ul>
  );
}

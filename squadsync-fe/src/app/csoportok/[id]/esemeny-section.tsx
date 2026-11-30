import { ChevronRight, Plus } from "lucide-react";
import Link from "next/link";
import { allapotLabel, formatIdopont } from "@/app/esemenyek/format";
import type { Allapot } from "@/lib/backend";
import { getEsemenyek } from "@/lib/esemeny";
import {
  badgeClass,
  buttonClass,
  hintClass,
  sectionTitleClass,
  type Tone,
} from "@/lib/ui";

const allapotTone: Record<Allapot, Tone> = {
  egyeztetes: "accent",
  veglegesitve: "success",
  elmaradt: "danger",
  lezajlott: "neutral",
};

/** The Csoport's Események, newest first, and the way to propose one. */
export async function EsemenySection({ csoportId }: { csoportId: string }) {
  const esemenyek = (await getEsemenyek(csoportId)) ?? [];

  return (
    <section className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-4">
        <h2 className={sectionTitleClass}>Események</h2>
        <Link
          href={`/csoportok/${csoportId}/uj-esemeny`}
          className={buttonClass}
        >
          <Plus aria-hidden="true" />
          Új esemény
        </Link>
      </div>
      {esemenyek.length === 0 ? (
        <p className={hintClass}>Még nincs esemény.</p>
      ) : (
        <ul className="flex flex-col divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface">
          {esemenyek.map((esemeny) => (
            <li key={esemeny.id}>
              <Link
                href={`/esemenyek/${esemeny.id}`}
                className="group flex items-center gap-3 px-4 py-3 transition-colors hover:bg-subtle"
              >
                <span className="flex min-w-0 flex-1 flex-col gap-1">
                  <span className="truncate font-medium">{esemeny.title}</span>
                  <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted">
                    <span className={badgeClass(allapotTone[esemeny.allapot])}>
                      {allapotLabel[esemeny.allapot]}
                    </span>
                    <span className="tabular">
                      {esemeny.idopontCount} időpont
                      {esemeny.firstStart
                        ? ` · első: ${formatIdopont(esemeny.firstStart, null)}`
                        : ""}
                    </span>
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
      )}
    </section>
  );
}

import Link from "next/link";
import { requireFelhasznalo } from "@/lib/felhasznalo";
import { getHeatmap } from "@/lib/raeres";
import { addDays, budapestToday, RAERES_WINDOW_DAYS } from "@/lib/raeres-days";
import { linkClass } from "@/lib/ui";
import { HeatmapMonths } from "./heatmap-months";

/**
 * How many of the Csoport's Tags are free on each day of the whole window,
 * shown month by month. Only counts, never who: Ráérés is shared as numbers.
 */
export async function RaeresHeatmap({ csoportId }: { csoportId: string }) {
  // Reads the session first: only after that may the page ask for today's date.
  await requireFelhasznalo();
  const today = budapestToday();
  const lastDay = addDays(today, RAERES_WINDOW_DAYS);
  const days = (await getHeatmap(csoportId, today, lastDay)) ?? [];

  return (
    <section className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold tracking-tight">Ráérés</h2>
        <Link href="/raeres" className={`${linkClass} text-sm`}>
          Ráérésem kitöltése
        </Link>
      </div>
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 text-sm text-muted">
        <p>Hány tag ér rá az adott napon.</p>
        <p className="flex items-center gap-1.5 text-xs">
          <span>senki</span>
          {[
            "bg-heat-0",
            "bg-heat-1",
            "bg-heat-2",
            "bg-heat-3",
            "bg-heat-4",
          ].map((shade) => (
            <span
              key={shade}
              aria-hidden="true"
              className={`size-3.5 rounded-[3px] ring-1 ring-line ring-inset ${shade}`}
            />
          ))}
          <span>mindenki</span>
        </p>
      </div>
      <HeatmapMonths
        today={today}
        lastDay={lastDay}
        counts={Object.fromEntries(
          days.map((d) => [d.day, [d.szabad, d.osszes]]),
        )}
      />
    </section>
  );
}

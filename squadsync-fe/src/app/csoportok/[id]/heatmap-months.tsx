"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";
import {
  daysInMonth,
  firstOfMonth,
  formatDay,
  formatMonth,
  nextMonth,
  weekdayMondayFirst,
} from "@/lib/raeres-days";
import { secondaryButtonClass } from "@/lib/ui";

const weekdayHeads = ["H", "K", "Sze", "Cs", "P", "Szo", "V"];

// A day is shaded by the share of the Csoport's Tags who are szabad.
function shade(szabad: number, osszes: number): string {
  if (osszes === 0 || szabad === 0) {
    return "bg-heat-0";
  }
  const share = szabad / osszes;
  if (share >= 1) {
    return "bg-heat-4 text-heat-ink-hi";
  }
  if (share > 0.75) {
    return "bg-heat-3 text-heat-ink-hi";
  }
  if (share > 0.5) {
    return "bg-heat-2";
  }
  if (share > 0.25) {
    return "bg-heat-1";
  }
  return "bg-heat-1/50";
}

/**
 * The Csoport's heatmap, one month at a time from the current month to the
 * end of the window. The counts arrive for the whole window at once, so
 * paging needs no further requests.
 */
export function HeatmapMonths({
  today,
  lastDay,
  counts,
}: {
  today: string;
  lastDay: string;
  /** Each day's [szabad Tags, all Tags]. */
  counts: Record<string, [number, number]>;
}) {
  const months: string[] = [];
  for (let m = firstOfMonth(today); m <= lastDay; m = nextMonth(m)) {
    months.push(m);
  }
  const [index, setIndex] = useState(0);
  const month = months[index];

  const cells: (string | null)[] = Array.from(
    { length: weekdayMondayFirst(month) },
    () => null,
  );
  for (let d = 1; d <= daysInMonth(month); d++) {
    cells.push(`${month.slice(0, 8)}${String(d).padStart(2, "0")}`);
  }

  return (
    <div className="flex w-full max-w-md flex-col gap-3">
      <div className="flex items-center justify-between gap-2">
        <button
          type="button"
          disabled={index === 0}
          onClick={() => setIndex(index - 1)}
          className={secondaryButtonClass}
        >
          <ChevronLeft aria-hidden="true" />
          Előző
        </button>
        <h3 className="text-sm font-semibold capitalize">
          {formatMonth(month)}
        </h3>
        <button
          type="button"
          disabled={index === months.length - 1}
          onClick={() => setIndex(index + 1)}
          className={`${secondaryButtonClass} disabled:opacity-40`}
        >
          Továbbiak
          <ChevronRight aria-hidden="true" />
        </button>
      </div>
      <div className="grid grid-cols-7 gap-1 text-center text-xs">
        {weekdayHeads.map((head) => (
          <span key={head} className="text-muted">
            {head}
          </span>
        ))}
        {cells.map((day, i) => {
          const key = day ?? `${month}-blank-${i}`;
          const entry = day === null ? undefined : counts[day];
          // Past days and days beyond the window aren't shown.
          if (day === null || day < today || day > lastDay || !entry) {
            return <span key={key} />;
          }
          const [szabad, osszes] = entry;
          const text = `${formatDay(day)}: ${szabad}/${osszes} tag szabad`;
          return (
            <span
              key={key}
              title={text}
              role="img"
              aria-label={text}
              className={`flex aspect-square flex-col items-center justify-center rounded-md leading-none ${shade(szabad, osszes)} ${
                day === today
                  ? "ring-2 ring-foreground ring-offset-2 ring-offset-background"
                  : ""
              }`}
            >
              <span className="tabular text-[11px] font-medium opacity-90">
                {Number(day.slice(8))}
              </span>
              <span className="tabular text-sm font-semibold">{szabad}</span>
            </span>
          );
        })}
      </div>
    </div>
  );
}

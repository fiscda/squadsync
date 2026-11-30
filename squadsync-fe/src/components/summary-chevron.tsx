import { ChevronRight } from "lucide-react";

/** The marker of a <summary>; turns when its `group` <details> opens. */
export function SummaryChevron() {
  return (
    <ChevronRight
      aria-hidden="true"
      className="size-4 shrink-0 transition-transform duration-150 group-open:rotate-90"
    />
  );
}

import { Check } from "lucide-react";
import { Suspense } from "react";
import { cardClass, hintClass, sectionTitleClass, toggleClass } from "@/lib/ui";
import { setKiegeszitoAction } from "./actions";
import type { KiegeszitoPanelProps } from "./panel-props";
import { kiegeszitoRegistry } from "./registry";

/**
 * The Kiegészítők of an Esemény: the Szervező's on/off toggles, then the
 * panel of each one that is on (see registry.tsx).
 */
export function KiegeszitokSection(props: KiegeszitoPanelProps) {
  const { esemeny, isSzervezo } = props;
  const enabled = esemeny.kiegeszitok.filter((k) => k.enabled);
  const toggles = isSzervezo
    ? esemeny.kiegeszitok.filter((k) => k.switchable)
    : [];
  if (enabled.length === 0 && toggles.length === 0) {
    return null;
  }
  return (
    <section className="flex flex-col gap-4">
      <h2 className={sectionTitleClass}>Kiegészítők</h2>
      {toggles.length > 0 ? (
        <div className="flex flex-col gap-2">
          <p className={hintClass}>
            Szervezőként kapcsold be, amire szükség van. Kikapcsoláskor semmi
            nem vész el, csak elrejtődik.
          </p>
          <ul className="flex flex-wrap gap-2">
            {toggles.map((k) => {
              const { icon: Icon, label } = kiegeszitoRegistry[k.kind];
              return (
                <li key={k.kind}>
                  <form
                    action={setKiegeszitoAction.bind(
                      null,
                      esemeny.id,
                      k.kind,
                      !k.enabled,
                    )}
                  >
                    <button
                      type="submit"
                      aria-pressed={k.enabled}
                      className={toggleClass(k.enabled)}
                    >
                      <Icon aria-hidden="true" />
                      {label}
                      <span className="sr-only">
                        : {k.enabled ? "be" : "ki"}
                      </span>
                      {k.enabled ? <Check aria-hidden="true" /> : null}
                    </button>
                  </form>
                </li>
              );
            })}
          </ul>
        </div>
      ) : null}
      {enabled.map((k) => {
        const { Panel, icon: Icon, label } = kiegeszitoRegistry[k.kind];
        if (Panel === null) {
          return null;
        }
        return (
          <section
            key={k.kind}
            className={`${cardClass} flex flex-col gap-4 sm:p-5`}
            aria-label={label}
          >
            <h3 className="flex items-center gap-2.5 text-base font-semibold">
              <span
                aria-hidden="true"
                className="grid size-8 place-items-center rounded-lg bg-accent-soft text-accent-ink [&_svg]:size-4"
              >
                <Icon />
              </span>
              {label}
            </h3>
            <Suspense fallback={<p className={hintClass}>Betöltés…</p>}>
              <Panel {...props} />
            </Suspense>
          </section>
        );
      })}
    </section>
  );
}

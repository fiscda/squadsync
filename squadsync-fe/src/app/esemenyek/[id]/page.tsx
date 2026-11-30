import {
  Ban,
  CalendarCheck,
  Check,
  ChevronLeft,
  CircleCheck,
  CircleQuestionMark,
  ExternalLink,
  MapPin,
  TriangleAlert,
  X,
} from "lucide-react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import {
  type Allapot,
  type EsemenyDetail,
  type Idopont,
  resztvevoKey,
  type Valasz,
} from "@/lib/backend";
import { getSzervezoEsemenyek } from "@/lib/csoport";
import { getEsemeny } from "@/lib/esemeny";
import { requireFelhasznalo } from "@/lib/felhasznalo";
import {
  alertClass,
  backLinkClass,
  badgeClass,
  cardClass,
  hintClass,
  linkClass,
  pageTitleClass,
  secondaryButtonClass,
  sectionTitleClass,
  type Tone,
} from "@/lib/ui";
import { CurrentCsoport } from "../../_shell/current-csoport";
import {
  type AllapotHiba,
  confirmIdopontAction,
  reopenEgyeztetesAction,
  setVisszajelzesAction,
} from "../actions";
import {
  allapotLabel,
  formatEgeszNapos,
  formatIdopont,
  formatMoment,
  toLocalInputs,
  valaszLabel,
} from "../format";
import { MAX_IDOPONTOK } from "../limits";
import { AddIdopont } from "./add-idopont";
import { CancelEsemeny } from "./cancel-esemeny";
import { CopyEsemeny } from "./copy-esemeny";
import { EditEsemeny } from "./edit-esemeny";
import { HandOverSzervezo } from "./hand-over-szervezo";
import { HataridoForm } from "./hatarido-form";
import { kiegeszitoHibaText } from "./kiegeszitok/registry";
import { KiegeszitokSection } from "./kiegeszitok/section";
import { IdopontRaeresLine } from "./raeres-line";
import { RemoveIdopont } from "./remove-idopont";
import { VendegekSection, vendegHibaText } from "./vendegek/section";

export default function EsemenyPage({
  params,
  searchParams,
}: PageProps<"/esemenyek/[id]">) {
  return (
    <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 px-4 py-6 sm:px-8 sm:py-10">
      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        {Promise.all([params, searchParams]).then(([{ id }, { hiba }]) => (
          <Esemeny esemenyId={id} hiba={hiba} />
        ))}
      </Suspense>
    </main>
  );
}

/** Why the Szervező's last change was refused (see changeAllapot). */
const hibaText: Record<AllapotHiba, string> = {
  szervezo: "Ezt csak az esemény szervezője teheti meg.",
  allapot:
    "Ez most nem lehetséges, mert az esemény állapota közben megváltozott. Az oldal már a mostani állapotot mutatja.",
  nincs_jog:
    "Ezt az időpontot csak az törölheti, aki hozzáadta, vagy az esemény szervezője.",
  not_egyeztetes: "Időpontot csak egyeztetés alatt lehet törölni.",
  idopont_has_answers:
    "Erre az időpontra már válaszoltak, ezért csak az esemény szervezője törölheti.",
  last_idopont: "Az utolsó időpontot nem lehet törölni.",
  nem_jelolheto:
    "A szervezést csak olyan tagnak lehet átadni, aki válaszolt az eseményre. Az átadás nem történt meg.",
  masolas: "Az esemény másolása most nem sikerült. Próbáld újra később.",
};

function isAllapotHiba(value: unknown): value is AllapotHiba {
  return typeof value === "string" && Object.hasOwn(hibaText, value);
}

// Reads the session and the route params, so it streams in behind Suspense.
async function Esemeny({
  esemenyId,
  hiba,
}: {
  esemenyId: string;
  hiba: string | string[] | undefined;
}) {
  const esemeny = await getEsemeny(esemenyId);
  if (!esemeny) {
    // Not a Tag, or no such Esemény: the same answer either way.
    notFound();
  }
  const felhasznalo = await requireFelhasznalo();
  const { helyszin } = esemeny;
  const isSzervezo = esemeny.szervezoId === felhasznalo.id;
  const hasResztvevok =
    esemeny.allapot === "veglegesitve" || esemeny.allapot === "lezajlott";
  // Who the Szervező could hand the role to (Tags with a Visszajelzés on it).
  const utodok = isSzervezo
    ? ((await getSzervezoEsemenyek(esemeny.csoportId, felhasznalo.id)).find(
        (e) => e.id === esemeny.id,
      )?.utodok ?? [])
    : [];
  // A Vendég sees this Esemény only: nothing of its Csoport, and nothing
  // that only Tags may do.
  const isVendeg = esemeny.viewerIsVendeg;
  const notice = isAllapotHiba(hiba)
    ? hibaText[hiba]
    : (vendegHibaText(hiba) ?? kiegeszitoHibaText(hiba));
  const hasHelyszin = helyszin.name !== "" || helyszin.url !== "";

  return (
    <div className="grid grid-cols-1 gap-8 lg:grid-cols-[minmax(0,1fr)_20rem] lg:grid-rows-[auto_auto_1fr] lg:gap-x-10">
      {isVendeg ? null : <CurrentCsoport csoportId={esemeny.csoportId} />}
      <header className="flex min-w-0 flex-col gap-4">
        {isVendeg ? (
          <p className="text-sm text-muted">
            Vendégként vagy meghívva erre az eseményre.
          </p>
        ) : (
          <Link
            href={`/csoportok/${esemeny.csoportId}`}
            className={backLinkClass}
          >
            <ChevronLeft aria-hidden="true" />
            {esemeny.csoportName}
          </Link>
        )}
        <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
          <div className="flex min-w-0 flex-col gap-2">
            <h1 className={pageTitleClass}>{esemeny.title}</h1>
            <p className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted">
              <span className={badgeClass(allapotTone[esemeny.allapot])}>
                {allapotLabel[esemeny.allapot]}
              </span>
              <span>Szervező: {esemeny.szervezoName}</span>
              {helyszin.name !== "" ? (
                <span className="inline-flex items-center gap-1 [&_svg]:size-3.5">
                  <MapPin aria-hidden="true" />
                  {helyszin.name}
                </span>
              ) : null}
              {esemeny.hatarido !== null && esemeny.allapot === "egyeztetes" ? (
                <span>
                  Szavazási határidő:{" "}
                  <time dateTime={esemeny.hatarido}>
                    {formatMoment(esemeny.hatarido)}
                  </time>
                </span>
              ) : null}
            </p>
          </div>
          {isSzervezo && esemeny.allapot !== "elmaradt" ? (
            // Closed it's a button beside the title; open, its form takes
            // the whole row.
            <div className="has-[form]:basis-full">
              <EditEsemeny
                esemenyId={esemeny.id}
                title={esemeny.title}
                description={esemeny.description}
                helyszinName={helyszin.name}
                helyszinUrl={helyszin.url}
              />
            </div>
          ) : null}
        </div>

        {notice !== null ? (
          <p role="alert" className={alertClass("warning")}>
            <TriangleAlert aria-hidden="true" />
            <span>{notice}</span>
          </p>
        ) : null}

        {esemeny.allapot === "elmaradt" ? (
          <p className={`${alertClass("danger")} font-medium`}>
            <Ban aria-hidden="true" />
            <span>Ez az esemény elmaradt. Már nem lehet rá válaszolni.</span>
          </p>
        ) : null}
      </header>

      <div className="flex min-w-0 flex-col gap-8">
        {esemeny.description !== "" ? (
          <p className="max-w-[70ch] whitespace-pre-line">
            {esemeny.description}
          </p>
        ) : null}

        <section className="flex flex-col gap-3">
          <div className="flex flex-col gap-1">
            <h2 className={sectionTitleClass}>Időpontok</h2>
            <p className={hintClass}>
              Budapesti idő szerint. A helyezést a tagok igen, majd talán, majd
              kevesebb nem válaszai döntik el; a vendégeké nem számít bele.
            </p>
          </div>
          <ul className="flex flex-col gap-3">
            {esemeny.idopontok.map((idopont) => (
              <IdopontCard
                key={idopont.id}
                esemenyId={esemeny.id}
                idopont={idopont}
                canConfirm={isSzervezo && esemeny.allapot === "egyeztetes"}
                dimmed={hasResztvevok && !idopont.confirmed}
                showRaeres={!isVendeg}
              />
            ))}
          </ul>
          {!isVendeg &&
          esemeny.allapot === "egyeztetes" &&
          esemeny.idopontok.length < MAX_IDOPONTOK ? (
            <AddIdopont esemenyId={esemeny.id} />
          ) : null}
        </section>
      </div>

      <aside className="flex min-w-0 flex-col gap-4 lg:col-start-2 lg:row-span-3 lg:row-start-1">
        {hasResztvevok ? <Resztvevok esemeny={esemeny} /> : null}

        {hasHelyszin ? (
          <section className={`${cardClass} flex flex-col gap-2`}>
            <h2 className="flex items-center gap-2 text-sm font-semibold [&_svg]:size-4 [&_svg]:text-muted">
              <MapPin aria-hidden="true" />
              Helyszín
            </h2>
            {helyszin.name !== "" ? <p>{helyszin.name}</p> : null}
            {helyszin.url !== "" ? (
              <a
                href={helyszin.url}
                target="_blank"
                rel="noopener noreferrer"
                className={`${linkClass} inline-flex items-center gap-1 self-start text-sm [&_svg]:size-3.5`}
              >
                Megnyitás térképen
                <ExternalLink aria-hidden="true" />
              </a>
            ) : null}
          </section>
        ) : null}

        {isSzervezo ? (
          <SzervezoControls esemeny={esemeny} utodok={utodok} />
        ) : null}
      </aside>

      <div className="flex min-w-0 flex-col gap-8">
        <KiegeszitokSection
          esemeny={esemeny}
          felhasznaloId={felhasznalo.id}
          isSzervezo={isSzervezo}
        />

        {isVendeg ? null : (
          <VendegekSection esemeny={esemeny} felhasznaloId={felhasznalo.id} />
        )}

        {isVendeg ? null : (
          <section className="flex flex-col items-start gap-2 border-t border-line pt-6">
            <CopyEsemeny esemenyId={esemeny.id} />
            <p className={`${hintClass} max-w-[60ch]`}>
              Új esemény jön létre ugyanezzel a címmel, helyszínnel és
              bekapcsolt kiegészítőkkel, az időpontok egy héttel későbbre téve.
              Te leszel a szervezője.
            </p>
          </section>
        )}
      </div>
    </div>
  );
}

const allapotTone: Record<Allapot, Tone> = {
  egyeztetes: "accent",
  veglegesitve: "success",
  elmaradt: "danger",
  lezajlott: "neutral",
};

/**
 * Reopening, cancelling and handing the role over; confirming is on each
 * Időpont.
 */
function SzervezoControls({
  esemeny,
  utodok,
}: {
  esemeny: EsemenyDetail;
  utodok: { felhasznaloId: string; name: string }[];
}) {
  const canReopen = esemeny.allapot === "veglegesitve";
  const canCancel =
    esemeny.allapot === "egyeztetes" || esemeny.allapot === "veglegesitve";
  if (!canReopen && !canCancel) {
    return null;
  }
  return (
    <section className={`${cardClass} flex flex-col gap-3`}>
      <h2 className="text-sm font-semibold">Szervezőként</h2>
      {esemeny.allapot === "egyeztetes" ? (
        <p className={hintClass}>
          Válaszd ki a végleges időpontot a „Véglegesítés” gombbal. Bármelyiket
          választhatod, nem csak az elsőt.
        </p>
      ) : null}
      {esemeny.allapot === "egyeztetes" ? (
        <HataridoForm
          key={esemeny.hatarido ?? ""}
          esemenyId={esemeny.id}
          {...(esemeny.hatarido === null
            ? { date: "", time: "" }
            : toLocalInputs(esemeny.hatarido))}
        />
      ) : null}
      <div className="flex flex-wrap items-start gap-2">
        {canReopen ? (
          <form action={reopenEgyeztetesAction.bind(null, esemeny.id)}>
            <button type="submit" className={secondaryButtonClass}>
              Egyeztetés újranyitása
            </button>
          </form>
        ) : null}
        {canCancel ? <CancelEsemeny esemenyId={esemeny.id} /> : null}
      </div>
      {canCancel ? (
        <HandOverSzervezo esemenyId={esemeny.id} utodok={utodok} />
      ) : null}
    </section>
  );
}

function Resztvevok({ esemeny }: { esemeny: EsemenyDetail }) {
  return (
    <section className={`${cardClass} flex flex-col gap-3`}>
      <h2 className="flex items-baseline justify-between gap-2 text-sm font-semibold">
        Résztvevők
        <span className="tabular text-muted">{esemeny.resztvevok.length}</span>
      </h2>
      {esemeny.resztvevok.length === 0 ? (
        <p className={hintClass}>
          Még senki nem mondott igent a végleges időpontra.
        </p>
      ) : (
        <ul className="flex flex-wrap gap-1.5">
          {esemeny.resztvevok.map((r) => (
            <li
              key={resztvevoKey(r)}
              className="inline-flex items-center gap-1.5 rounded-full bg-subtle py-0.5 pr-2.5 pl-0.5 text-sm"
            >
              <span
                aria-hidden="true"
                className="grid size-6 place-items-center rounded-full bg-success-soft text-xs font-semibold text-success-ink"
              >
                {(r.name.trim()[0] ?? "?").toLocaleUpperCase("hu-HU")}
              </span>
              {r.name}
              {r.isVendeg ? <span className="text-muted">(vendég)</span> : null}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

const valaszok: Valasz[] = ["igen", "talan", "nem"];

/** A Tags' count with the Vendégek' on top, e.g. "3 (+1 vendég)". */
function withVendegek(tagok: number, vendegek: number): string {
  return vendegek > 0 ? `${tagok} (+${vendegek} vendég)` : String(tagok);
}

const valaszStyle: Record<
  Valasz,
  { Icon: typeof Check; pressed: string; dot: string }
> = {
  igen: {
    Icon: Check,
    pressed: "bg-success-solid text-white shadow-xs",
    dot: "bg-success-solid",
  },
  talan: {
    Icon: CircleQuestionMark,
    pressed: "bg-warning-solid text-white shadow-xs",
    dot: "bg-warning-solid",
  },
  nem: {
    Icon: X,
    pressed: "bg-danger-solid text-white shadow-xs",
    dot: "bg-danger-solid",
  },
};

function IdopontCard({
  esemenyId,
  idopont,
  canConfirm,
  dimmed,
  showRaeres,
}: {
  esemenyId: string;
  idopont: Idopont;
  canConfirm: boolean;
  dimmed: boolean;
  /** Ráérés is for Tags only: a Vendég sees nobody's. */
  showRaeres: boolean;
}) {
  const frame = idopont.confirmed
    ? "border-success-line ring-1 ring-success-line"
    : "border-line";
  const counts: Record<Valasz, string> = {
    igen: withVendegek(idopont.igen, idopont.vendegIgen),
    talan: withVendegek(idopont.talan, idopont.vendegTalan),
    nem: withVendegek(idopont.nem, idopont.vendegNem),
  };
  return (
    <li
      className={`flex flex-col rounded-xl border bg-surface ${frame} ${dimmed ? "opacity-60" : ""}`}
    >
      <div className="flex items-start gap-4 p-4">
        <span
          className={`tabular grid size-10 shrink-0 place-items-center rounded-lg text-base font-semibold ${
            idopont.helyezes === 1 && !dimmed
              ? "bg-accent-soft text-accent-ink"
              : "bg-subtle text-muted"
          }`}
          title="Helyezés"
        >
          <span className="sr-only">Helyezés: </span>
          {idopont.helyezes === null ? "–" : `${idopont.helyezes}.`}
        </span>
        <div className="flex min-w-0 flex-1 flex-col gap-2">
          <div className="flex flex-col gap-1">
            {idopont.confirmed ? (
              <span className={`${badgeClass("success")} self-start`}>
                <CircleCheck aria-hidden="true" />
                Végleges időpont
              </span>
            ) : null}
            <p className="font-semibold">
              {idopont.egeszNapos && idopont.end !== null
                ? `${formatEgeszNapos(idopont.start, idopont.end)} (egész napos)`
                : formatIdopont(idopont.start, idopont.end)}
            </p>
          </div>
          <p className="tabular flex flex-wrap gap-x-4 gap-y-1 text-sm">
            {valaszok.map((valasz) => (
              <span key={valasz} className="inline-flex items-center gap-1.5">
                <span
                  aria-hidden="true"
                  className={`size-2 rounded-full ${valaszStyle[valasz].dot}`}
                />
                <span className="text-muted">{valaszLabel[valasz]}:</span>
                <span className="font-medium">{counts[valasz]}</span>
              </span>
            ))}
          </p>
          {showRaeres ? (
            <IdopontRaeresLine
              esemenyId={esemenyId}
              idopontId={idopont.id}
              answerable={idopont.answerable}
            />
          ) : null}
          {idopont.visszajelzesek.length > 0 ? (
            <ul className="flex flex-col gap-0.5 text-sm">
              {valaszok.map((valasz) => {
                const names = idopont.visszajelzesek
                  .filter((v) => v.valasz === valasz)
                  .map((v) =>
                    v.isTag
                      ? v.name
                      : v.isVendeg
                        ? `${v.name} (vendég)`
                        : `${v.name} (nem tag)`,
                  );
                return names.length > 0 ? (
                  <li key={valasz}>
                    <span className="text-muted">{valaszLabel[valasz]}:</span>{" "}
                    {names.join(", ")}
                  </li>
                ) : null;
              })}
            </ul>
          ) : null}
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-b-xl border-t border-line bg-subtle/60 px-4 py-3">
        <span className="mr-auto text-sm text-muted">
          {idopont.sajat === null
            ? "Még nem válaszoltál."
            : `A válaszod: ${valaszLabel[idopont.sajat]}`}
        </span>
        {idopont.answerable ? (
          <fieldset className="inline-flex rounded-lg border border-line bg-background p-0.5">
            <legend className="sr-only">A válaszod erre az időpontra</legend>
            {valaszok.map((valasz) => {
              const { Icon, pressed } = valaszStyle[valasz];
              const on = idopont.sajat === valasz;
              return (
                <form
                  key={valasz}
                  action={setVisszajelzesAction.bind(
                    null,
                    esemenyId,
                    idopont.id,
                    valasz,
                  )}
                >
                  <button
                    type="submit"
                    aria-pressed={on}
                    className={`inline-flex h-8 items-center gap-1.5 rounded-md px-3 text-sm font-medium transition-colors [&_svg]:size-3.5 ${
                      on
                        ? pressed
                        : "text-muted hover:bg-subtle hover:text-foreground"
                    }`}
                  >
                    <Icon aria-hidden="true" />
                    {valaszLabel[valasz]}
                  </button>
                </form>
              );
            })}
          </fieldset>
        ) : null}
        {canConfirm || idopont.removable ? (
          <div className="flex flex-wrap items-center gap-2">
            {canConfirm ? (
              <form
                action={confirmIdopontAction.bind(null, esemenyId, idopont.id)}
              >
                <button type="submit" className={secondaryButtonClass}>
                  <CalendarCheck aria-hidden="true" />
                  Véglegesítés
                </button>
              </form>
            ) : null}
            {idopont.removable ? (
              <RemoveIdopont
                esemenyId={esemenyId}
                idopontId={idopont.id}
                hasAnswers={idopont.visszajelzesek.length > 0}
              />
            ) : null}
          </div>
        ) : null}
      </div>
    </li>
  );
}

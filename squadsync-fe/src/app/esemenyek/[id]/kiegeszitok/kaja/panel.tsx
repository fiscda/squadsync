import { ArrowDown, ArrowUp, Trophy } from "lucide-react";
import { SummaryChevron } from "@/components/summary-chevron";
import type { Resztvevo } from "@/lib/backend";
import { type Etkezes, getKaja, type Javaslat } from "@/lib/kiegeszito/kaja";
import {
  dangerSecondaryButtonClass,
  inputSmClass as inputClass,
  secondaryButtonClass,
  summaryClass,
} from "@/lib/ui";
import {
  type KiegeszitoPanelProps,
  sajatVendegResztvevok,
} from "../panel-props";
import {
  addEtkezesAction,
  addJavaslatAction,
  deleteEtkezesAction,
  deleteJavaslatAction,
  moveEtkezesAction,
  renameEtkezesAction,
  setNyertesAction,
  setSzavazatAction,
} from "./actions";

const dangerClass = dangerSecondaryButtonClass;

/**
 * Kaja: the Étkezések, the Javaslatok for each ranked by Helyezés, the
 * Szavazás on them and the winner the Szervező picks.
 */
export async function KajaPanel({
  esemeny,
  felhasznaloId,
}: KiegeszitoPanelProps) {
  const kaja = await getKaja(esemeny.id);
  if (kaja === null) {
    return null;
  }
  const { etkezesek, canSetup, canClaim } = kaja;
  const vendegek = sajatVendegResztvevok(esemeny, felhasznaloId);

  return (
    <div className="flex flex-col gap-6">
      {etkezesek.length === 0 ? (
        <p className="text-sm text-muted">
          {canSetup
            ? "Még nincs étkezés. Add hozzá az elsőt, például „Szombat vacsora”."
            : "Még nincs étkezés. A szervező adhatja hozzá őket."}
        </p>
      ) : (
        <>
          {canClaim ? null : (
            <p className="text-sm text-muted">
              {esemeny.allapot === "veglegesitve"
                ? "Javasolni és szavazni a résztvevők tudnak."
                : "Javasolni és szavazni a véglegesítés után lehet."}
            </p>
          )}
          <ul className="flex flex-col gap-6">
            {etkezesek.map((etkezes, index) => (
              <EtkezesItem
                key={etkezes.id}
                esemenyId={esemeny.id}
                etkezes={etkezes}
                first={index === 0}
                last={index === etkezesek.length - 1}
                canSetup={canSetup}
                canClaim={canClaim}
                vendegek={vendegek}
              />
            ))}
          </ul>
        </>
      )}

      {canSetup ? (
        <form
          action={addEtkezesAction.bind(null, esemeny.id)}
          className="flex flex-wrap items-end gap-2"
        >
          <label className="flex flex-col gap-1 text-sm">
            Új étkezés
            <input
              name="name"
              required
              maxLength={100}
              placeholder="pl. Szombat vacsora"
              className={inputClass}
            />
          </label>
          <button type="submit" className={secondaryButtonClass}>
            Hozzáadás
          </button>
        </form>
      ) : null}
    </div>
  );
}

function EtkezesItem({
  esemenyId,
  etkezes,
  first,
  last,
  canSetup,
  canClaim,
  vendegek,
}: {
  esemenyId: string;
  etkezes: Etkezes;
  first: boolean;
  last: boolean;
  canSetup: boolean;
  canClaim: boolean;
  /** The viewer's name-only Vendégek who are Résztvevők. */
  vendegek: Resztvevo[];
}) {
  const nyertes = etkezes.javaslatok.find(
    (j) => j.id === etkezes.nyertesJavaslatId,
  );
  return (
    <li className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-base font-semibold">{etkezes.name}</h3>
        {canSetup ? (
          <div className="flex gap-1">
            <form
              action={moveEtkezesAction.bind(null, esemenyId, etkezes.id, -1)}
            >
              <button
                type="submit"
                disabled={first}
                aria-label={`${etkezes.name} feljebb`}
                className={`${secondaryButtonClass} w-9 px-0`}
              >
                <ArrowUp aria-hidden="true" />
              </button>
            </form>
            <form
              action={moveEtkezesAction.bind(null, esemenyId, etkezes.id, 1)}
            >
              <button
                type="submit"
                disabled={last}
                aria-label={`${etkezes.name} lejjebb`}
                className={`${secondaryButtonClass} w-9 px-0`}
              >
                <ArrowDown aria-hidden="true" />
              </button>
            </form>
          </div>
        ) : null}
      </div>

      {nyertes ? (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-success-soft p-3 text-success-ink">
          <p className="flex items-center gap-2 font-semibold">
            <Trophy aria-hidden="true" className="size-4" />
            Ez lesz: {nyertes.name}
          </p>
          {canSetup ? (
            <form
              action={setNyertesAction.bind(null, esemenyId, etkezes.id, "")}
            >
              <button type="submit" className={secondaryButtonClass}>
                Döntés törlése
              </button>
            </form>
          ) : null}
        </div>
      ) : null}

      {etkezes.javaslatok.length === 0 ? (
        <p className="text-sm text-muted">Még nincs javaslat.</p>
      ) : (
        <ul className="flex flex-col gap-3">
          {etkezes.javaslatok.map((javaslat) => (
            <JavaslatItem
              key={javaslat.id}
              esemenyId={esemenyId}
              etkezesId={etkezes.id}
              javaslat={javaslat}
              winner={javaslat.id === etkezes.nyertesJavaslatId}
              canSetup={canSetup}
              canClaim={canClaim}
              vendegek={vendegek}
            />
          ))}
        </ul>
      )}

      {canClaim ? (
        <form
          action={addJavaslatAction.bind(null, esemenyId, etkezes.id)}
          className="flex flex-wrap items-end gap-2"
        >
          <label className="flex flex-col gap-1 text-sm">
            Új javaslat
            <input
              name="name"
              required
              maxLength={100}
              placeholder="pl. gulyás"
              className={inputClass}
            />
          </label>
          <label className="flex flex-col gap-1 text-sm">
            Megjegyzés (nem kötelező)
            <input name="note" maxLength={300} className={inputClass} />
          </label>
          <button type="submit" className={secondaryButtonClass}>
            Javaslom
          </button>
        </form>
      ) : null}

      {canSetup ? (
        <details className="group text-sm">
          <summary className={`${summaryClass}`}>
            <SummaryChevron />
            Étkezés szerkesztése
          </summary>
          <div className="mt-2 flex flex-wrap items-end gap-2">
            <form
              action={renameEtkezesAction.bind(null, esemenyId, etkezes.id)}
              className="flex flex-wrap items-end gap-2"
            >
              <input
                name="name"
                required
                maxLength={100}
                defaultValue={etkezes.name}
                aria-label="Név"
                className={inputClass}
              />
              <button type="submit" className={secondaryButtonClass}>
                Átnevezés
              </button>
            </form>
            <form
              action={deleteEtkezesAction.bind(null, esemenyId, etkezes.id)}
              className="flex flex-wrap items-center gap-2"
            >
              <button type="submit" className={dangerClass}>
                Étkezés törlése
              </button>
              <span className="text-muted">
                A javaslatai és szavazatai is törlődnek.
              </span>
            </form>
          </div>
        </details>
      ) : null}
    </li>
  );
}

function JavaslatItem({
  esemenyId,
  etkezesId,
  javaslat,
  winner,
  canSetup,
  canClaim,
  vendegek,
}: {
  esemenyId: string;
  etkezesId: string;
  javaslat: Javaslat;
  winner: boolean;
  canSetup: boolean;
  canClaim: boolean;
  vendegek: Resztvevo[];
}) {
  const darab = javaslat.tamogatok.length;
  return (
    <li
      className={`flex flex-col gap-2 rounded-xl border p-3 ${
        winner ? "border-success-solid" : "border-line"
      }`}
    >
      <div className="flex items-start justify-between gap-4">
        <div className="flex flex-col">
          <span className="font-medium">
            {javaslat.helyezes > 0 ? `${javaslat.helyezes}. ` : ""}
            {javaslat.name}
            {winner ? (
              <Trophy
                aria-label="nyertes"
                className="ml-1.5 inline size-3.5 align-[-2px] text-success"
              />
            ) : null}
          </span>
          {javaslat.note !== "" ? (
            <span className="text-sm text-muted">{javaslat.note}</span>
          ) : null}
          <span className="text-xs text-muted">
            Javasolta: {javaslat.addedByName}
          </span>
        </div>
        <span className="shrink-0 text-sm text-muted">{darab} támogató</span>
      </div>

      {darab > 0 ? (
        <p className="text-sm">
          {javaslat.tamogatok.map((t) => t.name).join(", ")}
        </p>
      ) : null}

      <div className="flex flex-wrap items-center gap-2">
        {canClaim ? (
          <form
            action={setSzavazatAction.bind(
              null,
              esemenyId,
              javaslat.id,
              !javaslat.sajat,
              "",
            )}
          >
            <button type="submit" className={secondaryButtonClass}>
              {javaslat.sajat ? "Visszavonom" : "Támogatom"}
            </button>
          </form>
        ) : null}
        {canSetup && !winner ? (
          <form
            action={setNyertesAction.bind(
              null,
              esemenyId,
              etkezesId,
              javaslat.id,
            )}
          >
            <button type="submit" className={secondaryButtonClass}>
              Ez lesz
            </button>
          </form>
        ) : null}
        {javaslat.canDelete ? (
          <form
            action={deleteJavaslatAction.bind(null, esemenyId, javaslat.id)}
          >
            <button type="submit" className={dangerClass}>
              Törlés
            </button>
          </form>
        ) : null}
      </div>

      {canClaim
        ? vendegek.map((v) => {
            const backs = javaslat.tamogatok.some(
              (t) => t.vendegId === v.vendegId,
            );
            return (
              <div
                key={v.vendegId}
                className="flex flex-wrap items-center gap-2 text-sm"
              >
                <span className="text-muted">{v.name} nevében:</span>
                <form
                  action={setSzavazatAction.bind(
                    null,
                    esemenyId,
                    javaslat.id,
                    !backs,
                    v.vendegId,
                  )}
                >
                  <button type="submit" className={secondaryButtonClass}>
                    {backs ? "Visszavonom" : "Támogatom"}
                  </button>
                </form>
              </div>
            );
          })
        : null}
    </li>
  );
}

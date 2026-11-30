import { ChevronLeft } from "lucide-react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import type { CsoportDetail, EsemenyRef } from "@/lib/backend";
import {
  getCsoport,
  getCsoportMeghivok,
  getSzervezoEsemenyek,
} from "@/lib/csoport";
import { emlekeztetoLabel } from "@/lib/emlekezteto";
import { requireFelhasznalo } from "@/lib/felhasznalo";
import {
  backLinkClass,
  badgeClass,
  buttonClass,
  cardClass,
  formatDate,
  linkClass,
  pageClass,
  pageTitleClass,
  secondaryButtonClass,
} from "@/lib/ui";
import {
  createMeghivoAction,
  revokeMeghivoAction,
  setMutedAction,
  unlinkCsatornaAction,
} from "../actions";
import { CopyLink } from "./copy-link";
import { LeaveControl, RenameForm, TagControls } from "./csoport-admin";
import { EmlekeztetoForm } from "./emlekezteto-form";
import { EsemenySection } from "./esemeny-section";
import { RaeresHeatmap } from "./raeres-heatmap";

export default function CsoportPage({ params }: PageProps<"/csoportok/[id]">) {
  return (
    <main className={pageClass}>
      <Link href="/csoportok" className={backLinkClass}>
        <ChevronLeft aria-hidden="true" />
        Csoportjaim
      </Link>
      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        {params.then(({ id }) => (
          <Csoport csoportId={id} />
        ))}
      </Suspense>
    </main>
  );
}

// Reads the session and the route params, so it streams in behind Suspense.
async function Csoport({ csoportId }: { csoportId: string }) {
  const csoport = await getCsoport(csoportId);
  if (!csoport) {
    // Not a Tag, or no such Csoport: the same answer either way.
    notFound();
  }
  const felhasznalo = await requireFelhasznalo();
  // What stops each Tag from leaving or being removed: the active Események
  // they organise. An Admin sees it for every Tag, anyone else for themself.
  const szervezoEsemenyek = new Map(
    await Promise.all(
      csoport.tags
        .filter((t) => csoport.admin || t.felhasznaloId === felhasznalo.id)
        .map(
          async (t) =>
            [
              t.felhasznaloId,
              await getSzervezoEsemenyek(csoport.id, t.felhasznaloId),
            ] as const,
        ),
    ),
  );

  return (
    <>
      <div className="flex flex-col gap-1">
        <h1 className={pageTitleClass}>{csoport.name}</h1>
        <p className="text-sm text-muted">
          Létrehozva: {formatDate(csoport.createdAt)}
        </p>
      </div>

      <EsemenySection csoportId={csoport.id} />

      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        <RaeresHeatmap csoportId={csoport.id} />
      </Suspense>

      <section className="flex flex-col gap-3">
        <h2 className="text-lg font-semibold tracking-tight">
          Tagok ({csoport.tags.length})
        </h2>
        <ul className="flex flex-col divide-y divide-line rounded-xl border border-line bg-surface">
          {csoport.tags.map((tag) => (
            <li
              key={tag.felhasznaloId}
              className="flex flex-col gap-3 px-4 py-3"
            >
              <div className="flex items-center justify-between gap-4">
                <span className="flex min-w-0 items-center gap-3">
                  <span
                    aria-hidden="true"
                    className="grid size-8 shrink-0 place-items-center rounded-full bg-subtle text-xs font-semibold text-muted"
                  >
                    {(tag.name.trim()[0] ?? "?").toLocaleUpperCase("hu-HU")}
                  </span>
                  <span className="truncate font-medium">{tag.name}</span>
                  {tag.admin ? (
                    <span className={badgeClass("accent")}>Admin</span>
                  ) : null}
                </span>
                <span className="text-sm text-muted">
                  {tag.admin ? "" : `Tag ${formatDate(tag.createdAt)} óta`}
                </span>
              </div>
              {csoport.admin && (
                <TagControls
                  csoportId={csoport.id}
                  tagId={tag.felhasznaloId}
                  tagName={tag.name}
                  admin={tag.admin}
                  self={tag.felhasznaloId === felhasznalo.id}
                  szervezoEsemenyek={
                    szervezoEsemenyek.get(tag.felhasznaloId) ?? []
                  }
                />
              )}
            </li>
          ))}
        </ul>
      </section>

      {csoport.admin && (
        <RenameForm csoportId={csoport.id} name={csoport.name} />
      )}

      <CsatornaSection csoport={csoport} />

      <MeghivoSection csoportId={csoport.id} />

      <EmlekeztetoSection csoport={csoport} />

      <BeallitasokSection
        csoport={csoport}
        blocking={szervezoEsemenyek.get(felhasznalo.id) ?? []}
      />
    </>
  );
}

function BeallitasokSection({
  csoport,
  blocking,
}: {
  csoport: CsoportDetail;
  blocking: EsemenyRef[];
}) {
  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold tracking-tight">
        Saját beállításaim
      </h2>
      <div
        className={`${cardClass} flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between`}
      >
        <p className="text-sm text-muted">
          {csoport.muted
            ? "Elnémítottad: ebből a csoportból nem kapsz DM-et. A csatornaüzenetek ettől még megjelennek."
            : "Ha elnémítod, ebből a csoportból nem kapsz DM-et. A csatornaüzenetek ettől még megjelennek."}
        </p>
        <form action={setMutedAction.bind(null, csoport.id, !csoport.muted)}>
          <button
            type="submit"
            aria-pressed={csoport.muted}
            className={secondaryButtonClass}
          >
            {csoport.muted ? "Némítás feloldása" : "Értesítések némítása"}
          </button>
        </form>
      </div>
      <LeaveControl csoportId={csoport.id} blocking={blocking} />
    </section>
  );
}

function EmlekeztetoSection({ csoport }: { csoport: CsoportDetail }) {
  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold tracking-tight">Emlékeztetők</h2>
      <p className="text-sm text-muted">
        A véglegesített események előtt DM-ben emlékeztetjük azokat, akik igent
        vagy talánt mondtak a végleges időpontra.
        {csoport.emlekeztetoPercek.length === 0
          ? " Most nincs beállítva emlékeztető."
          : ` Most: ${csoport.emlekeztetoPercek.map(emlekeztetoLabel).join(", ")}.`}
      </p>
      {csoport.admin && (
        <EmlekeztetoForm
          key={csoport.emlekeztetoPercek.join(",")}
          csoportId={csoport.id}
          percek={csoport.emlekeztetoPercek}
        />
      )}
    </section>
  );
}

function CsatornaSection({ csoport }: { csoport: CsoportDetail }) {
  const { csatorna } = csoport;
  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold tracking-tight">Discord-csatorna</h2>
      {csatorna ? (
        <div
          className={`${cardClass} flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between`}
        >
          <div className="flex flex-col gap-1">
            <span className="font-medium">
              {csatorna.channelName
                ? `#${csatorna.channelName}`
                : `Csatorna azonosító: ${csatorna.channelId}`}
            </span>
            <span className="text-xs text-muted">
              Összekapcsolva: {formatDate(csatorna.linkedAt)}
            </span>
          </div>
          {csoport.admin && (
            <form action={unlinkCsatornaAction.bind(null, csoport.id)}>
              <button type="submit" className={secondaryButtonClass}>
                Leválasztás
              </button>
            </form>
          )}
        </div>
      ) : (
        <p className="text-muted">
          Nincs Discord-csatorna összekapcsolva, ezért minden értesítés
          üzenetben (DM) megy.
        </p>
      )}
      {csoport.admin && (
        <p className="text-sm text-muted">
          Csatornát a Discordban kapcsolhatsz: írd be a{" "}
          <code className="font-mono">/csatorna</code> parancsot abban a
          csatornában, ahová a bejelentéseket szeretnéd, és válaszd ki ezt a
          csoportot. Újra futtatva lecseréli a csatornát.
        </p>
      )}
    </section>
  );
}

async function MeghivoSection({ csoportId }: { csoportId: string }) {
  const meghivok = (await getCsoportMeghivok(csoportId)) ?? [];
  // The public address of the web app, so the copied link works anywhere.
  const publicUrl = process.env.BETTER_AUTH_URL;
  if (!publicUrl) {
    throw new Error("BETTER_AUTH_URL is not set (see .env.example)");
  }
  const baseUrl = publicUrl.replace(/\/$/, "");

  return (
    <section className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold tracking-tight">Meghívó linkek</h2>
      <p className="text-sm text-muted">
        Aki megnyitja a linket és belép, tagja lesz a csoportnak. A link nem jár
        le, amíg vissza nem vonod.
      </p>
      {meghivok.length === 0 ? (
        <p className="text-muted">Még nincs érvényes meghívó link.</p>
      ) : (
        <ul className="flex flex-col gap-3">
          {meghivok.map((meghivo) => (
            <li key={meghivo.id} className={`${cardClass} flex flex-col gap-3`}>
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                <CopyLink
                  url={`${baseUrl}/meghivo/${encodeURIComponent(meghivo.token)}`}
                />
                <form
                  action={revokeMeghivoAction.bind(null, csoportId, meghivo.id)}
                >
                  <button type="submit" className={secondaryButtonClass}>
                    Visszavonás
                  </button>
                </form>
              </div>
              <p className="text-xs text-muted">
                Létrehozva: {formatDate(meghivo.createdAt)}
              </p>
            </li>
          ))}
        </ul>
      )}
      <form action={createMeghivoAction.bind(null, csoportId)}>
        <button type="submit" className={buttonClass}>
          Új meghívó link
        </button>
      </form>
    </section>
  );
}

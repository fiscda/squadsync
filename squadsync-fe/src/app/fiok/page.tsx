import { ArrowRight } from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import { getMyDiscordAccounts } from "@/lib/discord-link";
import { getMyGoogleNaptar } from "@/lib/google-naptar";
import {
  buttonClass,
  cardClass,
  formatDate,
  linkClass,
  secondaryButtonClass,
} from "@/lib/ui";
import {
  disconnectGoogleNaptarAction,
  unlinkDiscordAccountAction,
} from "./actions";

export default function FiokPage({ searchParams }: PageProps<"/fiok">) {
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-8 px-4 py-6 sm:px-8 sm:py-10">
      <div className="flex flex-col gap-2">
        <h1 className="text-2xl leading-tight font-semibold tracking-tight sm:text-[1.75rem]">
          Fiókom
        </h1>
        <Link
          href="/raeres"
          className={`${linkClass} inline-flex items-center gap-1 self-start text-sm [&_svg]:size-3.5`}
        >
          Ráérésem megadása
          <ArrowRight aria-hidden="true" />
        </Link>
      </div>
      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        {searchParams.then(({ kapcsolas }) => (
          <DiscordFiokok kapcsolas={first(kapcsolas)} />
        ))}
      </Suspense>
      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        {searchParams.then(({ google }) => (
          <GoogleNaptarSection google={first(google)} />
        ))}
      </Suspense>
    </main>
  );
}

function first(v: string | string[] | undefined): string | undefined {
  return Array.isArray(v) ? v[0] : v;
}

// The outcome of a linking flow, from the callback route's `?kapcsolas=`.
const kapcsolasMessages: Record<string, { text: string; ok: boolean }> = {
  ok: { text: "Sikerült: a fiókot hozzákapcsoltuk a tiédhez.", ok: true },
  "mar-a-tied": {
    text: "Ez a Discord fiók már a tiéd, nem változott semmi.",
    ok: true,
  },
  foglalt: { text: "Ez a fiók már használatban van.", ok: false },
  megszakitva: { text: "A kapcsolást megszakítottad.", ok: false },
  "nem-elerheto": {
    text: "A fiókkapcsolás most nem érhető el, mert nincs beállítva. Szólj az oldal gazdájának.",
    ok: false,
  },
  hiba: { text: "Nem sikerült a kapcsolás. Próbáld újra.", ok: false },
};

// Reads the session, so it streams in behind the Suspense boundary.
async function DiscordFiokok({ kapcsolas }: { kapcsolas?: string }) {
  const accounts = await getMyDiscordAccounts();
  const message = kapcsolas ? kapcsolasMessages[kapcsolas] : undefined;

  return (
    <section className="flex flex-col gap-4">
      <h2 className="text-lg font-semibold tracking-tight">Discord fiókjaim</h2>
      {message && (
        <output className={message.ok ? "text-success" : "text-danger"}>
          {message.text}
        </output>
      )}
      <ul className="flex flex-col gap-2">
        {accounts.map((account) => (
          <li
            key={account.discordId}
            className={`${cardClass} flex items-center justify-between gap-4`}
          >
            <div className="flex flex-col">
              <span className="font-medium">
                {account.name || "Discord fiók"}
              </span>
              <span className="text-sm text-muted">
                {account.main
                  ? "Fő fiók: ezzel lépsz be a weboldalra"
                  : `Kapcsolva ${formatDate(account.createdAt)} óta`}
              </span>
            </div>
            {!account.main && (
              <form
                action={unlinkDiscordAccountAction.bind(
                  null,
                  account.discordId,
                )}
              >
                <button type="submit" className={secondaryButtonClass}>
                  Leválasztás
                </button>
              </form>
            )}
          </li>
        ))}
      </ul>
      <p className="text-sm text-muted">
        A kapcsolt fiókjaidról is válaszolhatsz a botnak, és minden üzenetet
        mindegyikre megkapsz. A weboldalra csak a fő fiókoddal léphetsz be. A
        Discord oldalán a „Nem te vagy?” linkkel válthatsz át a másik fiókodra.
      </p>
      <form method="post" action="/fiok/discord/kapcsolas">
        <button type="submit" className={buttonClass}>
          Másik Discord fiók kapcsolása
        </button>
      </form>
    </section>
  );
}

// The outcome of connecting Google Calendar, from the callback's `?google=`.
const googleMessages: Record<string, { text: string; ok: boolean }> = {
  ok: {
    text: "Sikerült: a Google Naptárad össze van kapcsolva. Az eseményeid hamarosan megjelennek.",
    ok: true,
  },
  megszakitva: { text: "Az összekapcsolást megszakítottad.", ok: false },
  "nem-elerheto": {
    text: "A Google Naptár most nem érhető el, mert nincs beállítva. Szólj az oldal gazdájának.",
    ok: false,
  },
  lejart: { text: "A belépés lejárt, próbáld újra.", ok: false },
  engedely: {
    text: "Engedélyezd a naptár-hozzáférést a Google ablakában.",
    ok: false,
  },
  hiba: { text: "Nem sikerült az összekapcsolás. Próbáld újra.", ok: false },
  levalasztva: {
    text: "Leválasztottad a Google Naptárat, és töröltük a „Squad Sync” naptárat.",
    ok: true,
  },
  "levalasztas-hiba": {
    text: "Nem sikerült a leválasztás. Próbáld újra.",
    ok: false,
  },
};

// Reads the session, so it streams in behind the Suspense boundary.
async function GoogleNaptarSection({ google }: { google?: string }) {
  const naptar = await getMyGoogleNaptar();
  const message = google ? googleMessages[google] : undefined;
  const connectButton = (label: string) => (
    <form method="post" action="/fiok/google/kapcsolas">
      <button type="submit" className={buttonClass}>
        {label}
      </button>
    </form>
  );

  return (
    <section className="flex flex-col gap-4">
      <h2 className="text-lg font-semibold tracking-tight">Google Naptár</h2>
      {message && (
        <output className={message.ok ? "text-success" : "text-danger"}>
          {message.text}
        </output>
      )}
      <p className="text-sm text-muted">
        A véglegesített eseményeid, amelyeken részt veszel, bekerülnek egy külön
        „Squad Sync” naptárba a Google fiókodban. Csak ezt az egy naptárat
        használjuk: a többi naptáradhoz nem férünk hozzá. Egy kattintással
        elrejtheted a Google Naptárban.
      </p>
      {naptar.state === "not_configured" && (
        <p className="text-sm text-muted">
          A Google Naptár szinkron nincs beállítva ezen az oldalon. Szólj az
          oldal gazdájának.
        </p>
      )}
      {naptar.state === "disconnected" &&
        connectButton("Google Naptár összekapcsolása")}
      {(naptar.state === "connected" || naptar.state === "broken") && (
        <div className={`${cardClass} flex flex-col gap-3`}>
          {naptar.state === "connected" ? (
            <span className="font-medium text-success">
              Összekapcsolva
              {naptar.connectedAt && ` ${formatDate(naptar.connectedAt)} óta`}
            </span>
          ) : (
            <span className="font-medium text-danger">
              A kapcsolat megszakadt, újra kell kapcsolni: a Google
              visszautasította a hozzáférést.
            </span>
          )}
          <div className="flex flex-wrap gap-2">
            {naptar.state === "broken" && connectButton("Újrakapcsolás")}
            <form action={disconnectGoogleNaptarAction}>
              <button type="submit" className={secondaryButtonClass}>
                Leválasztás
              </button>
            </form>
          </div>
          <p className="text-sm text-muted">
            Leválasztáskor töröljük a „Squad Sync” naptárat a Google fiókodból,
            és nem szinkronizálunk tovább. Ha újra összekapcsolod, új naptárat
            hozunk létre. Ha leválasztás nélkül törlöd a naptárat, a következő
            változáskor újra létrehozzuk.
          </p>
        </div>
      )}
    </section>
  );
}

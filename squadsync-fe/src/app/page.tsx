import {
  CalendarDays,
  ChevronRight,
  LogOut,
  TriangleAlert,
  UserRound,
} from "lucide-react";
import Link from "next/link";
import { Suspense } from "react";
import { getMyCsoportok } from "@/lib/csoport";
import { getCurrentFelhasznalo } from "@/lib/felhasznalo";
import { loginErrorMessage } from "@/lib/login-error";
import {
  alertClass,
  buttonClass,
  hintClass,
  pageClass,
  pageTitleClass,
  secondaryButtonClass,
  sectionTitleClass,
} from "@/lib/ui";
import { getVendegEsemenyek } from "@/lib/vendeg";
import { retryFirstLogin, signInWithDiscord, signOut } from "./actions";
import { CsoportList } from "./csoportok/csoport-list";
import { allapotLabel } from "./esemenyek/format";

export default function Home({ searchParams }: PageProps<"/">) {
  return (
    <Suspense
      fallback={
        <main className={pageClass}>
          <p className="text-muted">Betöltés…</p>
        </main>
      }
    >
      <Greeting
        loginError={searchParams.then((params) => (
          <LoginError
            error={first(params.error)}
            description={first(params.error_description)}
          />
        ))}
      />
    </Suspense>
  );
}

function first(v: string | string[] | undefined): string | undefined {
  return Array.isArray(v) ? v[0] : v;
}

// A refused login comes back here with ?error= (see discordLoginUrl). The
// text never comes from the URL (see lib/login-error.ts).
async function LoginError({
  error,
  description,
}: {
  error?: string;
  description?: string;
}) {
  const message = await loginErrorMessage(error, description);
  if (!message) {
    return null;
  }
  return (
    <p role="alert" className={`${alertClass("danger")} text-left`}>
      <TriangleAlert aria-hidden="true" />
      <span>{message}</span>
    </p>
  );
}

/** The centred panel a logged-out (or not yet created) visitor sees. */
function Welcome({ children }: { children: React.ReactNode }) {
  return (
    <main className="flex flex-1 items-center justify-center px-4 py-16">
      <div className="flex w-full max-w-sm flex-col items-center gap-6 text-center">
        <div className="flex flex-col gap-2">
          <h1 className="text-3xl font-semibold tracking-tight">Squad Sync</h1>
          <p className="text-muted">
            Időpontok és szervezés a baráti csoportodnak.
          </p>
        </div>
        {children}
      </div>
    </main>
  );
}

// Reads the session, so it streams in behind the Suspense boundary.
async function Greeting({
  loginError,
}: {
  loginError: Promise<React.JSX.Element>;
}) {
  // Errors (e.g. Go is down) are shown by error.tsx.
  const current = await getCurrentFelhasznalo();

  if (current.status === "anonymous") {
    return (
      <Welcome>
        <Suspense>{loginError}</Suspense>
        <div className="flex w-full flex-col items-center gap-4 rounded-xl border border-line bg-surface p-6 shadow-raised">
          <p>Lépj be a Discord-fiókoddal, hogy lásd a csoportjaidat.</p>
          <form action={signInWithDiscord} className="w-full">
            <button type="submit" className={`${buttonClass} w-full`}>
              Belépés Discorddal
            </button>
          </form>
        </div>
      </Welcome>
    );
  }

  if (current.status === "missing") {
    return (
      <Welcome>
        <div className="flex w-full flex-col items-center gap-4 rounded-xl border border-line bg-surface p-6 shadow-raised">
          <p>Beléptél, de a profilodat még nem sikerült létrehozni.</p>
          <form action={retryFirstLogin} className="w-full">
            <button type="submit" className={`${buttonClass} w-full`}>
              Újrapróbálom
            </button>
          </form>
        </div>
      </Welcome>
    );
  }

  const { felhasznalo } = current;
  const since = new Intl.DateTimeFormat("hu-HU", {
    dateStyle: "long",
    timeZone: "Europe/Budapest",
  }).format(new Date(felhasznalo.createdAt));
  const csoportok = await getMyCsoportok();

  return (
    <main className={pageClass}>
      <div className="flex flex-col gap-1">
        <h1 className={pageTitleClass}>Szia, {felhasznalo.name}!</h1>
        <p className={hintClass}>{since} óta használod a Squad Syncet.</p>
      </div>

      <section className="flex flex-col gap-3">
        <div className="flex items-center justify-between gap-4">
          <h2 className={sectionTitleClass}>Csoportjaim</h2>
          <Link
            href="/csoportok"
            className="text-sm font-medium text-accent hover:underline"
          >
            Összes
          </Link>
        </div>
        {csoportok.length === 0 ? (
          <p className={hintClass}>
            Még egyetlen csoportnak sem vagy tagja. Hozz létre egyet, vagy kérj
            meghívó linket egy barátodtól.
          </p>
        ) : (
          <CsoportList csoportok={csoportok} />
        )}
      </section>

      <VendegEsemenyek />

      <div className="flex flex-wrap gap-2">
        <Link href="/raeres" className={secondaryButtonClass}>
          <CalendarDays aria-hidden="true" />
          Ráérésem
        </Link>
        <Link href="/fiok" className={secondaryButtonClass}>
          <UserRound aria-hidden="true" />
          Fiókom
        </Link>
        <form action={signOut}>
          <button type="submit" className={secondaryButtonClass}>
            <LogOut aria-hidden="true" />
            Kilépés
          </button>
        </form>
      </div>
    </main>
  );
}

/**
 * "Vendégként": the Események the Felhasználó was invited to as a Vendég,
 * so they find their way back. Nothing when there are none.
 */
async function VendegEsemenyek() {
  const esemenyek = await getVendegEsemenyek();
  if (esemenyek.length === 0) {
    return null;
  }
  return (
    <section className="flex flex-col gap-3">
      <h2 className={sectionTitleClass}>Vendégként</h2>
      <ul className="flex flex-col divide-y divide-line overflow-hidden rounded-xl border border-line bg-surface">
        {esemenyek.map((e) => (
          <li key={e.id}>
            <Link
              href={`/esemenyek/${e.id}`}
              className="group flex items-center gap-3 px-4 py-3 transition-colors hover:bg-subtle"
            >
              <span className="min-w-0 flex-1 truncate font-medium">
                {e.title}
              </span>
              <span className="text-sm text-muted">
                {allapotLabel[e.allapot]}
              </span>
              <ChevronRight
                aria-hidden="true"
                className="size-4 shrink-0 text-muted"
              />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

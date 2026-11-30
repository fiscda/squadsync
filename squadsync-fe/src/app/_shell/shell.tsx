import { CalendarDays, LogOut, UserRound, UsersRound } from "lucide-react";
import { getMyCsoportok } from "@/lib/csoport";
import { getCurrentFelhasznalo } from "@/lib/felhasznalo";
import { getVendegEsemenyek } from "@/lib/vendeg";
import { signOut } from "../actions";
import { Logo } from "./logo";
import { NavLink } from "./nav-link";

const mainNav = [
  { href: "/csoportok", label: "Csoportok", Icon: UsersRound },
  { href: "/raeres", label: "Ráérés", Icon: CalendarDays },
  { href: "/fiok", label: "Fiók", Icon: UserRound },
] as const;

/**
 * The app's frame: a sidebar on wide screens, a top bar on phones. Reads the
 * session, so the root layout renders it behind Suspense with ShellFallback.
 * Logged out, it's only the brand.
 */
export async function Shell() {
  const current = await getCurrentFelhasznalo();
  if (current.status !== "ok") {
    return <AnonymousBar />;
  }
  const [csoportok, vendegEsemenyek] = await Promise.all([
    getMyCsoportok(),
    getVendegEsemenyek(),
  ]);
  const { felhasznalo } = current;

  return (
    <>
      <header className="sticky top-0 z-20 flex h-14 items-center justify-between gap-3 border-b border-line bg-surface/90 px-4 backdrop-blur-md lg:hidden">
        <Logo />
        <nav aria-label="Fő navigáció" className="flex items-center gap-0.5">
          {mainNav.map(({ href, label, Icon }) => (
            <NavLink
              key={href}
              href={href}
              variant="topbar"
              esemenyCsoport={href === "/csoportok" ? "any" : undefined}
            >
              <Icon aria-hidden="true" />
              <span className="max-[380px]:sr-only">{label}</span>
            </NavLink>
          ))}
        </nav>
      </header>

      <aside className="sticky top-0 hidden h-dvh w-60 shrink-0 flex-col border-r border-line bg-sidebar lg:flex">
        <div className="flex h-14 items-center px-4">
          <Logo />
        </div>
        <nav
          aria-label="Fő navigáció"
          className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto px-3 py-2"
        >
          <ul className="flex flex-col gap-0.5">
            {mainNav.map(({ href, label, Icon }) => (
              <li key={href}>
                <NavLink
                  href={href}
                  variant="sidebar"
                  exact={href === "/csoportok"}
                >
                  <Icon aria-hidden="true" />
                  {label}
                </NavLink>
              </li>
            ))}
          </ul>

          {csoportok.length > 0 ? (
            <NavGroup title="Csoportjaid">
              {csoportok.map((csoport) => (
                <li key={csoport.id}>
                  <NavLink
                    href={`/csoportok/${csoport.id}`}
                    variant="sidebar"
                    esemenyCsoport={csoport.id}
                  >
                    <Initial name={csoport.name} />
                    <span className="truncate">{csoport.name}</span>
                  </NavLink>
                </li>
              ))}
            </NavGroup>
          ) : null}

          {vendegEsemenyek.length > 0 ? (
            <NavGroup title="Vendégként">
              {vendegEsemenyek.map((esemeny) => (
                <li key={esemeny.id}>
                  <NavLink href={`/esemenyek/${esemeny.id}`} variant="sidebar">
                    <Initial name={esemeny.title} />
                    <span className="truncate">{esemeny.title}</span>
                  </NavLink>
                </li>
              ))}
            </NavGroup>
          ) : null}
        </nav>

        <div className="flex items-center gap-2.5 border-t border-line px-4 py-3">
          <span
            aria-hidden="true"
            className="grid size-7 shrink-0 place-items-center rounded-full bg-accent-soft text-xs font-semibold text-accent-ink"
          >
            {initialOf(felhasznalo.name)}
          </span>
          <span className="min-w-0 flex-1 truncate text-sm font-medium">
            {felhasznalo.name}
          </span>
          <form action={signOut}>
            <button
              type="submit"
              title="Kilépés"
              className="grid size-8 place-items-center rounded-md text-muted transition-colors hover:bg-subtle hover:text-foreground [&_svg]:size-4"
            >
              <LogOut aria-hidden="true" />
              <span className="sr-only">Kilépés</span>
            </button>
          </form>
        </div>
      </aside>
    </>
  );
}

function NavGroup({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1">
      <h2 className="px-2.5 text-xs font-medium text-muted">{title}</h2>
      <ul className="flex flex-col gap-0.5">{children}</ul>
    </div>
  );
}

function initialOf(name: string): string {
  return (name.trim()[0] ?? "?").toLocaleUpperCase("hu-HU");
}

function Initial({ name }: { name: string }) {
  return (
    <span
      aria-hidden="true"
      className="grid size-5 shrink-0 place-items-center rounded-[5px] bg-subtle text-[0.6875rem] font-semibold text-muted ring-1 ring-line"
    >
      {initialOf(name)}
    </span>
  );
}

function AnonymousBar() {
  return (
    <header className="flex h-14 w-full items-center border-b border-line px-4 sm:px-8">
      <Logo />
    </header>
  );
}

/** What the frame looks like while the session is read. */
export function ShellFallback() {
  return (
    <>
      <header className="sticky top-0 z-20 flex h-14 items-center border-b border-line bg-surface/90 px-4 backdrop-blur-md lg:hidden">
        <Logo />
      </header>
      <aside className="sticky top-0 hidden h-dvh w-60 shrink-0 flex-col border-r border-line bg-sidebar lg:flex">
        <div className="flex h-14 items-center px-4">
          <Logo />
        </div>
      </aside>
    </>
  );
}

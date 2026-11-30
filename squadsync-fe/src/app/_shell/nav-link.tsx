"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { useCurrentCsoport } from "./current-csoport";

/**
 * A shell navigation link that marks itself as the current page. `match`
 * is the path prefix it owns ("/csoportok" also owns "/csoportok/123").
 */
export function NavLink({
  href,
  match = href,
  exact = false,
  esemenyCsoport,
  variant,
  children,
}: {
  href: string;
  match?: string;
  exact?: boolean;
  /**
   * Also current on an Esemény page: "any" for every Esemény, or a Csoport id
   * for the Események of that Csoport.
   */
  esemenyCsoport?: "any" | string;
  variant: "sidebar" | "topbar";
  children: ReactNode;
}) {
  const pathname = usePathname();
  const currentCsoport = useCurrentCsoport();
  const onEsemeny =
    esemenyCsoport !== undefined &&
    pathname.startsWith("/esemenyek/") &&
    (esemenyCsoport === "any" || esemenyCsoport === currentCsoport);
  const active =
    onEsemeny ||
    (exact
      ? pathname === match
      : pathname === match || pathname.startsWith(`${match}/`));
  const base =
    variant === "sidebar"
      ? "flex h-8 items-center gap-2.5 rounded-md px-2.5 text-sm font-medium transition-colors [&_svg]:size-4 [&_svg]:shrink-0"
      : "flex h-9 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium transition-colors [&_svg]:size-4 [&_svg]:shrink-0";
  const state = active
    ? variant === "sidebar"
      ? "bg-surface text-foreground shadow-xs ring-1 ring-line"
      : "bg-subtle text-foreground"
    : "text-muted hover:bg-subtle hover:text-foreground";
  return (
    <Link
      href={href}
      aria-current={active ? (onEsemeny ? "location" : "page") : undefined}
      className={`${base} ${state}`}
    >
      {children}
    </Link>
  );
}

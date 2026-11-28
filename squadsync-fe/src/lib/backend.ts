// Client for the Go backend's internal API (ADR-0004). Only server code may
// import this: it carries the shared secret, and the browser never talks to
// Go. (It doesn't import "server-only" because the Better Auth CLI loads it
// through src/lib/auth.ts.)
//
// The types here are kept in sync by hand with
// squadsync-be/internal/httpapi/httpapi.go.

const HEADER_SECRET = "X-Internal-Secret";
const HEADER_FELHASZNALO_ID = "X-Felhasznalo-Id";

export type Felhasznalo = {
  id: string;
  name: string;
  /** RFC 3339, UTC */
  createdAt: string;
};

export class BackendError extends Error {
  constructor(
    readonly status: number,
    message: string,
    /** Go's machine-readable reason for some errors, e.g. "last_admin"; "" otherwise. */
    readonly code: string = "",
    /** The raw response body, for errors that carry more than a code. */
    readonly body: string = "",
  ) {
    super(message);
    this.name = "BackendError";
  }
}

function backendUrl(path: string): string {
  const port = process.env.BACKEND_PORT || "8081";
  return `http://127.0.0.1:${port}${path}`;
}

/** The "code" of a Go error body like {"error":"…","code":"last_admin"}, or "". */
function errorCode(body: string): string {
  try {
    const code = (JSON.parse(body) as { code?: unknown }).code;
    return typeof code === "string" ? code : "";
  } catch {
    return "";
  }
}

/**
 * Calls Go. Pass the Felhasználó's id for routes that act for them, or null
 * for the few routes that run before a Felhasználó exists. Exported for the
 * per-Kiegészítő clients in lib/kiegeszito/.
 */
export async function callBackend<T>(
  felhasznaloId: string | null,
  method: "GET" | "POST" | "PUT" | "DELETE",
  path: string,
  body?: unknown,
): Promise<T> {
  const secret = process.env.INTERNAL_API_SECRET;
  if (!secret) {
    throw new Error("INTERNAL_API_SECRET is not set (see .env.example)");
  }

  const res = await fetch(backendUrl(path), {
    method,
    headers: {
      [HEADER_SECRET]: secret,
      ...(felhasznaloId === null
        ? {}
        : { [HEADER_FELHASZNALO_ID]: felhasznaloId }),
      ...(body === undefined ? {} : { "Content-Type": "application/json" }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
    // Go is on localhost; if it hangs, fail fast instead of hanging the page.
    signal: AbortSignal.timeout(5000),
  });

  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new BackendError(
      res.status,
      `${method} ${path} failed with ${res.status}: ${text}`,
      errorCode(text),
      text,
    );
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

/**
 * Tells Go about a Felhasználó's first login. Go creates the Felhasználó
 * with the same id as Better Auth's user.id and records their main Discord
 * account. Idempotent: calling it again returns the existing Felhasználó.
 */
export function firstLogin(
  felhasznaloId: string,
  input: { discordId: string; name: string },
): Promise<Felhasznalo> {
  return callBackend(felhasznaloId, "POST", "/felhasznalo/first-login", input);
}

/** Returns the Felhasználó, or null if Go doesn't know them (yet). */
export async function getFelhasznalo(
  felhasznaloId: string,
): Promise<Felhasznalo | null> {
  try {
    return await callBackend<Felhasznalo>(felhasznaloId, "GET", "/felhasznalo");
  } catch (err) {
    if (err instanceof BackendError && err.status === 404) {
      return null;
    }
    throw err;
  }
}

// --- Discord accounts (ADR-0002) ---

/** One of a Felhasználó's Discord accounts. */
export type DiscordAccount = {
  discordId: string;
  /** The account's Discord name when it was recorded. May be empty. */
  name: string;
  /** The main account is the one that logs in to the web. */
  main: boolean;
  /** RFC 3339, UTC */
  createdAt: string;
};

/** The Felhasználó's Discord accounts, the main one first. */
export function listDiscordAccounts(
  felhasznaloId: string,
): Promise<DiscordAccount[]> {
  return callBackend(felhasznaloId, "GET", "/felhasznalo/discord-account");
}

export type LinkOutcome =
  | {
      status: "linked";
      account: DiscordAccount;
      /** It already was theirs, so nothing changed. */
      alreadyLinked: boolean;
      /**
       * The empty Felhasználó (and Better Auth user) the account was taken
       * from, which Go removed; or "".
       */
      removedFelhasznaloId: string;
    }
  /** The account belongs to a Felhasználó with a Tag or other data. */
  | { status: "in-use" }
  /** Discord refused the code (expired, reused, wrong redirect URI). */
  | { status: "code-rejected" }
  /** Go isn't configured for linking (no Discord credentials or URL). */
  | { status: "unavailable" };

/**
 * Finishes linking a further Discord account: Go exchanges the code from
 * Discord's redirect with Discord, using its own redirect URI
 * (BETTER_AUTH_URL + /fiok/discord/callback), then records the link.
 */
export async function linkDiscordAccount(
  felhasznaloId: string,
  code: string,
): Promise<LinkOutcome> {
  try {
    const result = await callBackend<{
      account: DiscordAccount;
      alreadyLinked: boolean;
      removedFelhasznaloId: string;
    }>(felhasznaloId, "POST", "/felhasznalo/discord-account", { code });
    return { status: "linked", ...result };
  } catch (err) {
    if (err instanceof BackendError && err.status === 409) {
      return { status: "in-use" };
    }
    if (err instanceof BackendError && err.status === 400) {
      return { status: "code-rejected" };
    }
    if (err instanceof BackendError && err.status === 503) {
      return { status: "unavailable" };
    }
    throw err;
  }
}

/**
 * Unlinks one of the Felhasználó's extra Discord accounts. Go answers 409
 * for the main account and 404 for one that isn't theirs.
 */
export async function unlinkDiscordAccount(
  felhasznaloId: string,
  discordId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `/felhasznalo/discord-account/${encodeURIComponent(discordId)}`,
  );
}

// --- Google Naptár (ADR-0005) ---

/** A Felhasználó's Google Calendar connection, as Go reports it. */
export type GoogleNaptar = {
  /**
   * not_configured: the server has no Google credentials; broken: Google
   * refused the token, so they must connect again.
   */
  state: "not_configured" | "disconnected" | "connected" | "broken";
  /** RFC 3339, UTC; null when disconnected. */
  connectedAt: string | null;
};

/** The Felhasználó's Google Calendar connection. */
export function getGoogleNaptar(felhasznaloId: string): Promise<GoogleNaptar> {
  return callBackend(felhasznaloId, "GET", "/felhasznalo/google-naptar");
}

export type GoogleConnectOutcome =
  | "connected"
  /** Google refused the code (expired, reused, wrong redirect URI). */
  | "code-rejected"
  /** Calendar access was unticked on Google's consent page. */
  | "scope-missing"
  /** Go isn't configured for Google Calendar. */
  | "unavailable";

/**
 * Finishes connecting Google Calendar: Go exchanges the code from Google's
 * redirect, using its own redirect URI (BETTER_AUTH_URL +
 * /fiok/google/callback), stores the token and starts syncing.
 */
export async function connectGoogleNaptar(
  felhasznaloId: string,
  code: string,
): Promise<GoogleConnectOutcome> {
  try {
    await callBackend<void>(
      felhasznaloId,
      "POST",
      "/felhasznalo/google-naptar",
      { code },
    );
    return "connected";
  } catch (err) {
    if (err instanceof BackendError && err.status === 400) {
      return err.code === "google_scope_missing"
        ? "scope-missing"
        : "code-rejected";
    }
    if (err instanceof BackendError && err.status === 503) {
      return "unavailable";
    }
    throw err;
  }
}

/**
 * Disconnects Google Calendar: Go deletes the "Squad Sync" calendar and
 * revokes the token (both best effort). Disconnecting when not connected
 * is fine.
 */
export async function disconnectGoogleNaptar(
  felhasznaloId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    "/felhasznalo/google-naptar",
  );
}

/** Whether a Discord account may log in to the web, and if not, why. */
export type WebLoginCheck = {
  allowed: boolean;
  /** The refusal to show, naming the main account; "" when allowed. */
  message: string;
};

/**
 * Asks Go whether a Discord account may log in to the web. Runs during
 * login, before any Felhasználó is known, so it sends only the secret.
 */
export function checkWebLogin(discordId: string): Promise<WebLoginCheck> {
  return callBackend(
    null,
    "GET",
    `/discord-account/${encodeURIComponent(discordId)}/web-login`,
  );
}

// --- Csoport and Csoport-meghívó ---

export type Csoport = {
  id: string;
  name: string;
  /** RFC 3339, UTC */
  createdAt: string;
};

/** A Csoport in the list of the Csoports a Felhasználó is a Tag of. */
export type CsoportSummary = Csoport & {
  /** Whether the Felhasználó is an Admin of it. */
  admin: boolean;
  tagCount: number;
};

export type Tag = {
  felhasznaloId: string;
  name: string;
  admin: boolean;
  /** RFC 3339, UTC */
  createdAt: string;
};

export type CsoportDetail = Csoport & {
  /** Whether the caller is an Admin of the Csoport. */
  admin: boolean;
  /** Whether the caller muted the DMs of this Csoport. */
  muted: boolean;
  /** Admins first, then in the order they joined. */
  tags: Tag[];
  /** The linked Discord channel, or null. */
  csatorna: Csatorna | null;
  /** Emlékeztető offsets in minutes before the start, longest first. */
  emlekeztetoPercek: number[];
};

/** The Discord channel linked to a Csoport (with /csatorna in Discord). */
export type Csatorna = {
  guildId: string;
  channelId: string;
  /** Empty when the bot didn't know the channel's name. */
  channelName: string;
  /** RFC 3339, UTC */
  linkedAt: string;
};

export type CsoportMeghivo = {
  id: string;
  /** The unguessable secret in the invite link. */
  token: string;
  /** RFC 3339, UTC */
  createdAt: string;
};

export type JoinResult = Csoport & {
  /** False when the Felhasználó already was a Tag, so nothing changed. */
  joined: boolean;
};

export function createCsoport(
  felhasznaloId: string,
  name: string,
): Promise<Csoport> {
  return callBackend(felhasznaloId, "POST", "/csoport", { name });
}

export function listCsoportok(
  felhasznaloId: string,
): Promise<CsoportSummary[]> {
  return callBackend(felhasznaloId, "GET", "/csoport");
}

/** Returns null when the Csoport doesn't exist or the caller isn't a Tag. */
export async function getCsoport(
  felhasznaloId: string,
  csoportId: string,
): Promise<CsoportDetail | null> {
  return nullOnNotFound(
    callBackend(
      felhasznaloId,
      "GET",
      `/csoport/${encodeURIComponent(csoportId)}`,
    ),
  );
}

export function createCsoportMeghivo(
  felhasznaloId: string,
  csoportId: string,
): Promise<CsoportMeghivo> {
  return callBackend(
    felhasznaloId,
    "POST",
    `/csoport/${encodeURIComponent(csoportId)}/meghivo`,
  );
}

/** The Csoport-meghívók that still work. Null when the caller isn't a Tag. */
export function listCsoportMeghivok(
  felhasznaloId: string,
  csoportId: string,
): Promise<CsoportMeghivo[] | null> {
  return nullOnNotFound(
    callBackend(
      felhasznaloId,
      "GET",
      `/csoport/${encodeURIComponent(csoportId)}/meghivo`,
    ),
  );
}

export async function revokeCsoportMeghivo(
  felhasznaloId: string,
  csoportId: string,
  meghivoId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `/csoport/${encodeURIComponent(csoportId)}/meghivo/${encodeURIComponent(meghivoId)}`,
  );
}

/** Unlinks the Csoport's Discord channel. Admins only (403 otherwise). */
export async function unlinkCsatorna(
  felhasznaloId: string,
  csoportId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `/csoport/${encodeURIComponent(csoportId)}/csatorna`,
  );
}

/** Renames the Csoport. Admins only (403); 400 for an invalid name. */
export function renameCsoport(
  felhasznaloId: string,
  csoportId: string,
  name: string,
): Promise<Csoport> {
  return callBackend(
    felhasznaloId,
    "PUT",
    `/csoport/${encodeURIComponent(csoportId)}/name`,
    { name },
  );
}

/**
 * Grants or revokes another Tag's Admin role. Admins only (403). Go answers
 * 409 with code "last_admin" when the last Admin would drop the role.
 */
export async function setTagAdmin(
  felhasznaloId: string,
  csoportId: string,
  targetId: string,
  admin: boolean,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/csoport/${encodeURIComponent(csoportId)}/tag/${encodeURIComponent(targetId)}/admin`,
    { admin },
  );
}

/** An Esemény named in a refusal or a list. */
export type EsemenyRef = {
  id: string;
  title: string;
  allapot: Allapot;
};

/** An active Esemény a Tag is the Szervező of, with who could take it over. */
export type SzervezoEsemeny = EsemenyRef & {
  /** Tags with a Visszajelzés on it, ordered by name; empty if nobody. */
  utodok: { felhasznaloId: string; name: string }[];
};

/**
 * The Események in Egyeztetés or Véglegesítve that the Tag is the Szervező
 * of, oldest first, each with the Tags it could be handed to. A Tag may ask
 * about themselves, an Admin about any Tag (403 otherwise). These Események
 * stop the Tag from leaving, and an Admin removing them must reassign each.
 */
export function listSzervezoEsemenyek(
  felhasznaloId: string,
  csoportId: string,
  targetId: string,
): Promise<SzervezoEsemeny[]> {
  return callBackend(
    felhasznaloId,
    "GET",
    `/csoport/${encodeURIComponent(csoportId)}/tag/${encodeURIComponent(targetId)}/szervezo-esemenyek`,
  );
}

/**
 * Removes a Tag. Admins only (403). If the Tag is the Szervező of active
 * Események, `szervezok` must name a new Szervező (a Felhasználó id) for each
 * Esemény id that someone else answered; the ones nobody else answered (no
 * `utodok`) are cancelled by the removal. Otherwise Go answers 409 with code:
 * - "szervezo_of_active_esemeny": an Esemény has no pick,
 * - "not_eligible_szervezo": a pick isn't a Tag with a Visszajelzés on it,
 * - "last_admin".
 * Nothing changes when it is refused.
 */
export async function removeTag(
  felhasznaloId: string,
  csoportId: string,
  targetId: string,
  szervezok: Record<string, string> = {},
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `/csoport/${encodeURIComponent(csoportId)}/tag/${encodeURIComponent(targetId)}`,
    Object.keys(szervezok).length === 0 ? undefined : { szervezok },
  );
}

/** The caller leaves the Csoport. Go answers 409 like removeTag does. */
export async function leaveCsoport(
  felhasznaloId: string,
  csoportId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "POST",
    `/csoport/${encodeURIComponent(csoportId)}/kilepes`,
  );
}

/**
 * Sets the Csoport's Emlékeztető offsets (minutes before the start, each one
 * of EMLEKEZTETO_VALASZTEK; [] for none). Admins only (403); 400 for an
 * offset not on the list.
 */
export async function setEmlekeztetok(
  felhasznaloId: string,
  csoportId: string,
  percek: number[],
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/csoport/${encodeURIComponent(csoportId)}/emlekezteto`,
    { percek },
  );
}

/** Mutes or unmutes the caller's DMs from the Csoport. */
export async function setCsoportMuted(
  felhasznaloId: string,
  csoportId: string,
  muted: boolean,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/csoport/${encodeURIComponent(csoportId)}/nemitas`,
    { muted },
  );
}

/** All that a link's holder may learn before joining: the Csoport's name. */
export type MeghivoCsoport = { name: string };

export type MeghivoPreview =
  | { status: "ok"; csoport: MeghivoCsoport }
  | { status: "revoked" }
  | { status: "not-found" };

/** Which Csoport a link is for. Needs no login: the token is the secret. */
export async function previewCsoportMeghivo(
  token: string,
): Promise<MeghivoPreview> {
  try {
    const csoport = await callBackend<MeghivoCsoport>(
      null,
      "GET",
      `/csoport-meghivo/${encodeURIComponent(token)}`,
    );
    return { status: "ok", csoport };
  } catch (err) {
    return meghivoRefusal(err);
  }
}

/**
 * The id of the Csoport behind a link if the Felhasználó already is a Tag of
 * it, even when the link was revoked. Null for anyone else.
 */
export async function getTagCsoportOfMeghivo(
  felhasznaloId: string,
  token: string,
): Promise<string | null> {
  const found = await nullOnNotFound(
    callBackend<{ csoportId: string }>(
      felhasznaloId,
      "GET",
      `/csoport-meghivo/${encodeURIComponent(token)}/tag`,
    ),
  );
  return found?.csoportId ?? null;
}

export type JoinOutcome =
  | { status: "ok"; result: JoinResult }
  | { status: "revoked" }
  | { status: "not-found" };

export async function joinCsoport(
  felhasznaloId: string,
  token: string,
): Promise<JoinOutcome> {
  try {
    const result = await callBackend<JoinResult>(
      felhasznaloId,
      "POST",
      `/csoport-meghivo/${encodeURIComponent(token)}/join`,
    );
    return { status: "ok", result };
  } catch (err) {
    return meghivoRefusal(err);
  }
}

/**
 * Go answers 410 for a revoked link and 404 for an unknown one. (An unknown
 * Felhasználó is a 403, which stays an error.)
 */
function meghivoRefusal(err: unknown): {
  status: "revoked" | "not-found";
} {
  if (err instanceof BackendError) {
    if (err.status === 410) {
      return { status: "revoked" };
    }
    if (err.status === 404) {
      return { status: "not-found" };
    }
  }
  throw err;
}

export async function nullOnNotFound<T>(call: Promise<T>): Promise<T | null> {
  try {
    return await call;
  } catch (err) {
    if (err instanceof BackendError && err.status === 404) {
      return null;
    }
    throw err;
  }
}

// --- Ráérés ---

/** A day is szabad or foglalt; an unmarked day is unknown and has no entry. */
export type RaeresAllapot = "szabad" | "foglalt";

/** One marked day of the caller's own Ráérés. */
export type RaeresDay = {
  /** A Budapest date, like "2026-12-05". */
  day: string;
  allapot: RaeresAllapot;
};

/** One day of a Csoport's heatmap: how many of its Tags are szabad. */
export type HeatmapDay = {
  /** A Budapest date, like "2026-12-05". */
  day: string;
  szabad: number;
  /** How many Tags the Csoport has. */
  osszes: number;
};

/** How the Tags' (and the caller's) Ráérés stands on one Időpont's days. */
export type IdopontRaeres = {
  idopontId: string;
  /** Tags szabad on every day the Időpont covers, out of osszes Tags. */
  szabad: number;
  osszes: number;
  /**
   * None of the Időpont's days lies in the window (past or too far ahead),
   * so show "–" instead of szabad/osszes.
   */
  nincsRaeres: boolean;
  /** The caller's own Ráérés over those days; null when unknown or mixed. */
  sajat: RaeresAllapot | null;
};

/**
 * The caller's marked days from..to (Budapest dates, both included). Go cuts
 * the range to the window: today through 365 days later.
 */
export function getRaeres(
  felhasznaloId: string,
  from: string,
  to: string,
): Promise<RaeresDay[]> {
  return callBackend(
    felhasznaloId,
    "GET",
    `/raeres?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
  );
}

/**
 * Marks the days from..to (both included) as szabad or foglalt, or clears
 * them with "". Go answers 400 for days outside the window.
 */
export async function setRaeres(
  felhasznaloId: string,
  from: string,
  to: string,
  allapot: RaeresAllapot | "",
): Promise<void> {
  await callBackend<void>(felhasznaloId, "PUT", "/raeres", {
    from,
    to,
    allapot,
  });
}

/** A Csoport's per-day count of free Tags. Null when the caller isn't a Tag. */
export function getCsoportHeatmap(
  felhasznaloId: string,
  csoportId: string,
  from: string,
  to: string,
): Promise<HeatmapDay[] | null> {
  return nullOnNotFound(
    callBackend(
      felhasznaloId,
      "GET",
      `/csoport/${encodeURIComponent(csoportId)}/raeres?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
    ),
  );
}

/** "X/Y szabad aznap" for each Időpont, in chronological order. Null for a non-Tag. */
export function getEsemenyRaeres(
  felhasznaloId: string,
  esemenyId: string,
): Promise<IdopontRaeres[] | null> {
  return nullOnNotFound(
    callBackend(
      felhasznaloId,
      "GET",
      `/esemeny/${encodeURIComponent(esemenyId)}/raeres`,
    ),
  );
}

// --- Esemény, Időpont and Visszajelzés ---

/** Egyeztetés → Véglegesítve → Lezajlott, or Elmaradt. */
export type Allapot = "egyeztetes" | "veglegesitve" | "elmaradt" | "lezajlott";

export type Valasz = "igen" | "talan" | "nem";

export type Helyszin = {
  /** "" when none. */
  name: string;
  /** An absolute http(s) URL, meant for Google Maps; "" when none. */
  url: string;
};

export type Esemeny = {
  id: string;
  csoportId: string;
  title: string;
  /** "" when none. */
  description: string;
  helyszin: Helyszin;
  szervezoId: string;
  allapot: Allapot;
  /** RFC 3339, UTC */
  createdAt: string;
};

export type EsemenySummary = Esemeny & {
  idopontCount: number;
  /** The earliest Időpont's start (RFC 3339, UTC), null if none. */
  firstStart: string | null;
};

export type VisszajelzesOfEsemeny = {
  /** "" for a name-only Vendég, whose id is vendegId. */
  felhasznaloId: string;
  /** A name-only Vendég's id, "" otherwise. */
  vendegId: string;
  name: string;
  valasz: Valasz;
  /** False for a Vendég, or someone who is no longer a Tag. */
  isTag: boolean;
  /** A Vendég of the Esemény (shown as "vendég" unless also a Tag). */
  isVendeg: boolean;
  /** The Tag who answers for a name-only Vendég, "" otherwise. */
  vendegAddedBy: string;
  /** RFC 3339, UTC */
  updatedAt: string;
};

export type Idopont = {
  id: string;
  /** RFC 3339, UTC */
  start: string;
  /** RFC 3339, UTC; null when it has only a start. */
  end: string | null;
  /**
   * A whole-day Időpont: start is Budapest midnight of the first day and end
   * Budapest midnight after the last day. Show dates only.
   */
  egeszNapos: boolean;
  addedBy: string;
  /** Counts of Tags' Visszajelzések (the Helyezés counts only these). */
  igen: number;
  talan: number;
  nem: number;
  /** Counts of the Vendégek' Visszajelzések, on top of the Tags'. */
  vendegIgen: number;
  vendegTalan: number;
  vendegNem: number;
  /** 1 is first; null when no Tag has answered. */
  helyezes: number | null;
  /** The caller's own answer, null if none. */
  sajat: Valasz | null;
  /** Ordered by name. */
  visszajelzesek: VisszajelzesOfEsemeny[];
  /**
   * Whether it takes Visszajelzések now: every Időpont in Egyeztetés, only
   * the confirmed one in Véglegesítve, none otherwise.
   */
  answerable: boolean;
  /** The confirmed Időpont of a Véglegesítve or Lezajlott Esemény. */
  confirmed: boolean;
  /** The caller may remove it now (see removeIdopont). */
  removable: boolean;
};

/** Someone with igen on the confirmed Időpont: a Tag or a Vendég. */
export type Resztvevo = {
  /** "" for a name-only Vendég, whose id is vendegId. */
  felhasznaloId: string;
  /** A name-only Vendég's id, "" otherwise. */
  vendegId: string;
  name: string;
  isTag: boolean;
  isVendeg: boolean;
  /** The Tag of a name-only Vendég (who claims for them), "" otherwise. */
  addedBy: string;
};

/** The key of a Résztvevő in a list: their Felhasználó or Vendég id. */
export function resztvevoKey(r: {
  felhasznaloId: string;
  vendegId: string;
}): string {
  return r.vendegId !== "" ? `v:${r.vendegId}` : r.felhasznaloId;
}

/** A Vendég of an Esemény, as the caller sees them. */
export type Vendeg = {
  id: string;
  /** "felhasznalo": joined through an Esemény-meghívó; "nev": a name a Tag added. */
  kind: "felhasznalo" | "nev";
  felhasznaloId: string;
  name: string;
  /** The Tag who added a name-only Vendég, "" otherwise. */
  addedBy: string;
  addedByName: string;
  /** RFC 3339, UTC */
  createdAt: string;
  /** The caller answers and claims for them. */
  canAnswer: boolean;
  /** The caller may remove them. */
  canRemove: boolean;
};

export type EsemenyDetail = Esemeny & {
  csoportName: string;
  szervezoName: string;
  /** In chronological order. */
  idopontok: Idopont[];
  /** The confirmed Időpont while Véglegesítve or Lezajlott, null otherwise. */
  confirmedIdopontId: string | null;
  /** Ordered by name; empty unless Véglegesítve or Lezajlott. */
  resztvevok: Resztvevo[];
  /** The voting Határidő (RFC 3339, UTC), null for none. */
  hatarido: string | null;
  /** Every Kiegészítő that exists (is built), in display order. */
  kiegeszitok: Kiegeszito[];
  /** The caller is a Vendég: csoportName is "" and Tag-only parts hide. */
  viewerIsVendeg: boolean;
  /** Ordered by name. */
  vendegek: Vendeg[];
};

export type EsemenyInput = {
  title: string;
  description: string;
  helyszin: Helyszin;
  /**
   * Budapest wall clock times like "2026-12-05T20:00"; end may be "". With
   * egeszNapos, the first and last day like "2026-12-05" (both included).
   */
  idopontok: { start: string; end: string; egeszNapos: boolean }[];
  /**
   * The optional voting Határidő, a Budapest wall clock time like
   * "2026-12-05T20:00", or "". Go answers 400 with code "hatarido_not_future"
   * unless it is in the future.
   */
  hatarido: string;
};

export function proposeEsemeny(
  felhasznaloId: string,
  csoportId: string,
  input: EsemenyInput,
): Promise<Esemeny> {
  return callBackend(
    felhasznaloId,
    "POST",
    `/csoport/${encodeURIComponent(csoportId)}/esemeny`,
    input,
  );
}

/** Newest first. Null when the caller isn't a Tag. */
export function listEsemenyek(
  felhasznaloId: string,
  csoportId: string,
): Promise<EsemenySummary[] | null> {
  return nullOnNotFound(
    callBackend(
      felhasznaloId,
      "GET",
      `/csoport/${encodeURIComponent(csoportId)}/esemeny`,
    ),
  );
}

/** Null when the Esemény doesn't exist or the caller can't see it. */
export function getEsemeny(
  felhasznaloId: string,
  esemenyId: string,
): Promise<EsemenyDetail | null> {
  return nullOnNotFound(
    callBackend(
      felhasznaloId,
      "GET",
      `/esemeny/${encodeURIComponent(esemenyId)}`,
    ),
  );
}

/** Gives or changes the caller's Visszajelzés on one Időpont. */
export async function setVisszajelzes(
  felhasznaloId: string,
  esemenyId: string,
  idopontId: string,
  valasz: Valasz,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/esemeny/${encodeURIComponent(esemenyId)}/idopont/${encodeURIComponent(idopontId)}/visszajelzes`,
    { valasz },
  );
}

/**
 * The Szervező confirms one Időpont of an Esemény in Egyeztetés. Fails with
 * 403 for anyone else and 409 in any other state.
 */
export async function confirmIdopont(
  felhasznaloId: string,
  esemenyId: string,
  idopontId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "POST",
    `/esemeny/${encodeURIComponent(esemenyId)}/veglegesites`,
    { idopontId },
  );
}

/**
 * The Szervező takes a Véglegesítve Esemény back to Egyeztetés, keeping every
 * Visszajelzés. Fails with 403 for anyone else and 409 in any other state.
 */
export async function reopenEgyeztetes(
  felhasznaloId: string,
  esemenyId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "POST",
    `/esemeny/${encodeURIComponent(esemenyId)}/ujranyitas`,
  );
}

/**
 * The Szervező cancels an Esemény in Egyeztetés or Véglegesítve: it becomes
 * Elmaradt, for good. Fails with 403 for anyone else and 409 otherwise.
 */
export async function cancelEsemeny(
  felhasznaloId: string,
  esemenyId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "POST",
    `/esemeny/${encodeURIComponent(esemenyId)}/lemondas`,
  );
}

/**
 * The Szervező hands the role to another Tag, who needs a Visszajelzés on
 * the Esemény (409 with code "not_eligible_szervezo" otherwise). Only in
 * Egyeztetés or Véglegesítve (409), and only the Szervező may (403).
 */
export async function handOverSzervezo(
  felhasznaloId: string,
  esemenyId: string,
  newSzervezoId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "POST",
    `/esemeny/${encodeURIComponent(esemenyId)}/szervezo-atadas`,
    { felhasznaloId: newSzervezoId },
  );
}

/**
 * The Szervező edits the title, description and Helyszín, in any state but
 * Elmaradt. Fails with 403 for another Tag, 409 with code "esemeny_elmaradt",
 * and 400 for bad input.
 */
export async function editEsemeny(
  felhasznaloId: string,
  esemenyId: string,
  input: { title: string; description: string; helyszin: Helyszin },
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/esemeny/${encodeURIComponent(esemenyId)}`,
    input,
  );
}

/**
 * Any Tag adds an Időpont during Egyeztetés, in the format of
 * EsemenyInput.idopontok. Fails with 409 (code "not_egyeztetes" or
 * "too_many_idopontok"), 422 for a time skipped by the DST change and 400
 * for bad input.
 */
export async function addIdopont(
  felhasznaloId: string,
  esemenyId: string,
  idopont: EsemenyInput["idopontok"][number],
): Promise<void> {
  await callBackend<unknown>(
    felhasznaloId,
    "POST",
    `/esemeny/${encodeURIComponent(esemenyId)}/idopont`,
    idopont,
  );
}

/**
 * Removes an Időpont during Egyeztetés, with its Visszajelzések. The
 * Szervező may remove any; the Tag who added it only while nobody has
 * answered it. Fails with 403 (code "not_permitted"), 409 (code
 * "not_egyeztetes", "idopont_has_answers" or "last_idopont").
 */
export async function removeIdopont(
  felhasznaloId: string,
  esemenyId: string,
  idopontId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `/esemeny/${encodeURIComponent(esemenyId)}/idopont/${encodeURIComponent(idopontId)}`,
  );
}

/**
 * Any Tag copies an Esemény (in any state) into a new one in Egyeztetés,
 * with every Időpont a week later and the caller as Szervező.
 */
export function copyEsemeny(
  felhasznaloId: string,
  esemenyId: string,
): Promise<Esemeny> {
  return callBackend(
    felhasznaloId,
    "POST",
    `/esemeny/${encodeURIComponent(esemenyId)}/masolas`,
  );
}

/**
 * The Szervező sets, changes or (with "") clears the voting Határidő, a
 * Budapest wall clock time like "2026-12-05T20:00". Fails with 403 for anyone
 * else, 409 outside Egyeztetés, and 400 (code "hatarido_not_future") for a
 * time that isn't in the future.
 */
export async function setHatarido(
  felhasznaloId: string,
  esemenyId: string,
  hatarido: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/esemeny/${encodeURIComponent(esemenyId)}/hatarido`,
    { hatarido },
  );
}

// --- Kiegészítők (the framework; each Kiegészítő's own calls live in
// lib/kiegeszito/<kind>.ts) ---

export type KiegeszitoKind =
  | "koltsegek"
  | "autok"
  | "szallas"
  | "felszereles"
  | "kaja"
  | "lejatszasi_lista";

/** One Kiegészítő of an Esemény. */
export type Kiegeszito = {
  kind: KiegeszitoKind;
  enabled: boolean;
  /** Whether the Szervező can switch it in the Esemény's state. */
  switchable: boolean;
};

/**
 * The Szervező switches a Kiegészítő on or off. Switching off only hides its
 * data. Go answers 403 for anyone else, 409 with code "kiegeszito_locked"
 * once the Esemény is Elmaradt or Lezajlott, and 409 with
 * "kiegeszito_in_use" when the Kiegészítő refuses to be switched off.
 */
export async function setKiegeszito(
  felhasznaloId: string,
  esemenyId: string,
  kind: KiegeszitoKind,
  enabled: boolean,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `/esemeny/${encodeURIComponent(esemenyId)}/kiegeszito/${encodeURIComponent(kind)}`,
    { enabled },
  );
}

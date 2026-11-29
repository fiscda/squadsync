import "server-only";
import { cache } from "react";
import { BackendError, callBackend } from "../backend";
import { requireFelhasznalo } from "../felhasznalo";

// Autók: Go's /esemeny/{id}/autok routes. The types are kept in sync by hand
// with squadsync-be/internal/httpapi/autok.go.

export type Auto = {
  id: string;
  soforId: string;
  soforName: string;
  /** Free seats, not counting the Sofőr (1 to 8). */
  seats: number;
  note: string;
  /** RFC 3339, UTC */
  createdAt: string;
};

/** Someone in an Autó, saját úton, or without a seat. */
export type Szemely = {
  felhasznaloId: string;
  /** A name-only Vendég's id, "" or absent otherwise. */
  vendegId?: string;
  name: string;
};

export type AutoAllas = Auto & {
  /** Ordered by name. */
  utasok: Szemely[];
  szabad: number;
  /** The caller is its Sofőr. */
  canEdit: boolean;
  /** The caller is its Sofőr or the Szervező. */
  canDelete: boolean;
};

export type Autok = {
  /** Oldest first. */
  autok: AutoAllas[];
  sajatUton: Szemely[];
  /** Résztvevők with no seat who aren't saját úton. */
  helyNelkul: Szemely[];
  /** May offer an Autó, claim a seat or go saját úton (not a Sofőr). */
  canClaim: boolean;
  /** The Autó the caller drives, "" for none. */
  sajatAutoId: string;
  /** The Autó the caller has a seat in, "" for none. */
  sajatUlesAutoId: string;
  sajatUtonVan: boolean;
  isSzervezo: boolean;
  /** How many Autók the Szervező says are needed, 0 for no need set. */
  autoigeny: number;
  /** Résztvevők who pledged an Autó: igen answers and every Sofőr. */
  vallalok: number;
  /** Answers to the Autóigény, ordered by name. */
  autovalaszok: Autovalasz[];
  /** The caller's answer, null for none. */
  sajatAutovalasz: boolean | null;
  /** The caller may set the Autóigény (the Szervező, before it's over). */
  canSetAutoigeny: boolean;
};

/** A Résztvevő's answer to the Autóigény: can they bring an Autó? */
export type Autovalasz = {
  felhasznaloId: string;
  name: string;
  hoz: boolean;
};

/** An Autó's Sofőr and passengers (for the fuel shortcut, #21). */
export type AutoUtasai = {
  auto: Auto;
  utasok: Szemely[];
};

export type AutoInput = {
  seats: number;
  note: string;
};

function base(esemenyId: string): string {
  return `/esemeny/${encodeURIComponent(esemenyId)}/autok`;
}

function autoPath(esemenyId: string, autoId: string): string {
  return `${base(esemenyId)}/auto/${encodeURIComponent(autoId)}`;
}

/**
 * The Esemény's Autók, or null if the caller can't see them or Autók is
 * switched off.
 */
export const getAutok = cache(
  async (esemenyId: string): Promise<Autok | null> => {
    const felhasznalo = await requireFelhasznalo();
    try {
      return await callBackend<Autok>(felhasznalo.id, "GET", base(esemenyId));
    } catch (err) {
      if (
        err instanceof BackendError &&
        (err.status === 404 || err.status === 409)
      ) {
        return null;
      }
      throw err;
    }
  },
);

/** An Autó's Sofőr and passengers, for #21's fuel shortcut. */
export async function getAutoUtasai(
  felhasznaloId: string,
  esemenyId: string,
  autoId: string,
): Promise<AutoUtasai> {
  return await callBackend<AutoUtasai>(
    felhasznaloId,
    "GET",
    `${autoPath(esemenyId, autoId)}/utasai`,
  );
}

export type UzemanyagInput = {
  /** Whole HUF. */
  amount: number;
  /** "" for the default, "Üzemanyag – <Sofőr> autója". */
  description: string;
  /** "" means the caller. */
  payerId: string;
  /** Split among every Résztvevő instead of the Autó's people. */
  mindenki: boolean;
};

/** Records a fuel Kiadás from the Autó (#21). */
export async function addUzemanyag(
  felhasznaloId: string,
  esemenyId: string,
  autoId: string,
  input: UzemanyagInput,
): Promise<void> {
  await callBackend(
    felhasznaloId,
    "POST",
    `${autoPath(esemenyId, autoId)}/uzemanyag`,
    input,
  );
}

export async function offerAuto(
  felhasznaloId: string,
  esemenyId: string,
  input: AutoInput,
): Promise<void> {
  await callBackend(felhasznaloId, "POST", `${base(esemenyId)}/auto`, input);
}

export async function updateAuto(
  felhasznaloId: string,
  esemenyId: string,
  autoId: string,
  input: AutoInput,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    autoPath(esemenyId, autoId),
    input,
  );
}

export async function deleteAuto(
  felhasznaloId: string,
  esemenyId: string,
  autoId: string,
): Promise<void> {
  await callBackend<void>(felhasznaloId, "DELETE", autoPath(esemenyId, autoId));
}

/** The caller claims a seat in the Autó, or one for their name-only Vendég. */
export async function claimUles(
  felhasznaloId: string,
  esemenyId: string,
  autoId: string,
  vendegId = "",
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "POST",
    `${autoPath(esemenyId, autoId)}/ules`,
    { vendegId },
  );
}

/**
 * Takes a seat away: the caller's, their name-only Vendég's (vendegId), or
 * (the Szervező only) another Felhasználó's.
 */
export async function releaseUles(
  felhasznaloId: string,
  esemenyId: string,
  targetId?: string,
  vendegId = "",
): Promise<void> {
  const query = vendegId
    ? `?vendegId=${encodeURIComponent(vendegId)}`
    : targetId
      ? `?felhasznaloId=${encodeURIComponent(targetId)}`
      : "";
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `${base(esemenyId)}/ules${query}`,
  );
}

/** The Szervező puts someone into an Autó, out of their old one. */
export async function moveUtas(
  felhasznaloId: string,
  esemenyId: string,
  autoId: string,
  targetId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `${autoPath(esemenyId, autoId)}/utas`,
    { felhasznaloId: targetId },
  );
}

/** Marks the caller (or their name-only Vendég) saját úton, or unmarks them. */
export async function setSajatUton(
  felhasznaloId: string,
  esemenyId: string,
  on: boolean,
  vendegId = "",
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `${base(esemenyId)}/sajat-uton`,
    { on, vendegId },
  );
}

/** The Szervező sets how many Autók are needed (0 for none). */
export async function setAutoigeny(
  felhasznaloId: string,
  esemenyId: string,
  darab: number,
): Promise<void> {
  await callBackend<void>(felhasznaloId, "PUT", `${base(esemenyId)}/igeny`, {
    darab,
  });
}

/** The caller answers whether they can bring an Autó. */
export async function setAutovalasz(
  felhasznaloId: string,
  esemenyId: string,
  hoz: boolean,
): Promise<void> {
  await callBackend<void>(felhasznaloId, "PUT", `${base(esemenyId)}/valasz`, {
    hoz,
  });
}

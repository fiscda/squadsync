import "server-only";
import { cache } from "react";
import { BackendError, callBackend } from "../backend";
import { requireFelhasznalo } from "../felhasznalo";

// Kaja: Go's /esemeny/{id}/kaja routes. The types are kept in sync by hand
// with squadsync-be/internal/httpapi/kaja.go.

/** Someone backing a Javaslat (a Szavazat). */
export type Tamogato = {
  felhasznaloId: string;
  /** A name-only Vendég's id, "" otherwise. */
  vendegId: string;
  name: string;
};

export type Javaslat = {
  id: string;
  name: string;
  note: string;
  addedBy: string;
  addedByName: string;
  /** RFC 3339, UTC */
  createdAt: string;
  /** The place among the Étkezés's Javaslatok, 0 while nobody backs it. */
  helyezes: number;
  /** Ordered by name. */
  tamogatok: Tamogato[];
  /** Whether the caller backs it. */
  sajat: boolean;
  /** Whether the caller may delete it now. */
  canDelete: boolean;
};

export type Etkezes = {
  id: string;
  name: string;
  /** The winning Javaslat's id, "" while none is picked. */
  nyertesJavaslatId: string;
  /** Sorted by Helyezés, those nobody backs last. */
  javaslatok: Javaslat[];
};

export type Kaja = {
  /** In the Szervező's order. */
  etkezesek: Etkezes[];
  /** The Szervező may set up Étkezések and pick winners now. */
  canSetup: boolean;
  /** The caller may add and back Javaslatok now. */
  canClaim: boolean;
};

function base(esemenyId: string): string {
  return `/esemeny/${encodeURIComponent(esemenyId)}/kaja`;
}

function etkezesPath(esemenyId: string, etkezesId: string): string {
  return `${base(esemenyId)}/etkezes/${encodeURIComponent(etkezesId)}`;
}

function javaslatPath(esemenyId: string, javaslatId: string): string {
  return `${base(esemenyId)}/javaslat/${encodeURIComponent(javaslatId)}`;
}

/**
 * The Esemény's Kaja, or null if the caller can't see it or it is switched
 * off.
 */
export const getKaja = cache(
  async (esemenyId: string): Promise<Kaja | null> => {
    const felhasznalo = await requireFelhasznalo();
    try {
      return await callBackend<Kaja>(felhasznalo.id, "GET", base(esemenyId));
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

export async function addEtkezes(
  felhasznaloId: string,
  esemenyId: string,
  name: string,
): Promise<void> {
  await callBackend(felhasznaloId, "POST", `${base(esemenyId)}/etkezes`, {
    name,
  });
}

export async function renameEtkezes(
  felhasznaloId: string,
  esemenyId: string,
  etkezesId: string,
  name: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    etkezesPath(esemenyId, etkezesId),
    { name },
  );
}

/** Moves an Étkezés one place up (-1) or down (1) in the order. */
export async function moveEtkezes(
  felhasznaloId: string,
  esemenyId: string,
  etkezesId: string,
  direction: -1 | 1,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `${etkezesPath(esemenyId, etkezesId)}/hely`,
    { direction },
  );
}

export async function deleteEtkezes(
  felhasznaloId: string,
  esemenyId: string,
  etkezesId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    etkezesPath(esemenyId, etkezesId),
  );
}

/** Picks the winning Javaslat of an Étkezés; "" clears it. */
export async function setNyertes(
  felhasznaloId: string,
  esemenyId: string,
  etkezesId: string,
  javaslatId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `${etkezesPath(esemenyId, etkezesId)}/nyertes`,
    { javaslatId },
  );
}

export async function addJavaslat(
  felhasznaloId: string,
  esemenyId: string,
  etkezesId: string,
  name: string,
  note: string,
): Promise<void> {
  await callBackend(
    felhasznaloId,
    "POST",
    `${etkezesPath(esemenyId, etkezesId)}/javaslat`,
    { name, note },
  );
}

export async function deleteJavaslat(
  felhasznaloId: string,
  esemenyId: string,
  javaslatId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    javaslatPath(esemenyId, javaslatId),
  );
}

/**
 * Makes the caller (or, with vendegId, their name-only Vendég) back a
 * Javaslat, or stop backing it.
 */
export async function setSzavazat(
  felhasznaloId: string,
  esemenyId: string,
  javaslatId: string,
  backed: boolean,
  vendegId = "",
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "PUT",
    `${javaslatPath(esemenyId, javaslatId)}/szavazat`,
    { backed, vendegId },
  );
}

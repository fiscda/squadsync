import "server-only";
import { cache } from "react";
import { BackendError, callBackend } from "../backend";
import { requireFelhasznalo } from "../felhasznalo";

// Lejátszási lista: Go's /esemeny/{id}/lejatszasi-lista routes. The types are
// kept in sync by hand with squadsync-be/internal/httpapi/lejatszasi_lista.go.

/** One song (Dal) on the Esemény's Spotify playlist. */
export type Dal = {
  id: string;
  trackId: string;
  /** Opens the track in Spotify. */
  spotifyUrl: string;
  /** The track's name and artists, "" until Spotify told them. */
  cim: string;
  eloadok: string;
  addedBy: string;
  addedByName: string;
  /** Whether it is on the Spotify playlist yet. */
  felkerult: boolean;
  /** RFC 3339, UTC */
  createdAt: string;
  canRemove: boolean;
};

export type LejatszasiLista = {
  /** Whether the server has the Spotify credentials. */
  configured: boolean;
  /** "" while the playlist is being created. */
  playlistUrl: string;
  /** Oldest first. */
  dalok: Dal[];
  canAdd: boolean;
};

function base(esemenyId: string): string {
  return `/esemeny/${encodeURIComponent(esemenyId)}/lejatszasi-lista`;
}

/**
 * The Esemény's Lejátszási lista, or null if the caller can't see it or it
 * is switched off.
 */
export const getLejatszasiLista = cache(
  async (esemenyId: string): Promise<LejatszasiLista | null> => {
    const felhasznalo = await requireFelhasznalo();
    try {
      return await callBackend<LejatszasiLista>(
        felhasznalo.id,
        "GET",
        base(esemenyId),
      );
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

/** Adds the track of a Spotify link or URI for the caller. */
export async function addDal(
  felhasznaloId: string,
  esemenyId: string,
  link: string,
): Promise<void> {
  await callBackend(felhasznaloId, "POST", `${base(esemenyId)}/dal`, {
    link,
  });
}

export async function removeDal(
  felhasznaloId: string,
  esemenyId: string,
  dalId: string,
): Promise<void> {
  await callBackend<void>(
    felhasznaloId,
    "DELETE",
    `${base(esemenyId)}/dal/${encodeURIComponent(dalId)}`,
  );
}

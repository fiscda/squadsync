import { getLejatszasiLista } from "@/lib/kiegeszito/lejatszasi_lista";
import { linkClass, secondaryButtonClass } from "@/lib/ui";
import type { KiegeszitoPanelProps } from "../panel-props";
import { addDalAction, removeDalAction } from "./actions";

const inputClass =
  "min-w-0 flex-1 rounded-lg border border-zinc-300 bg-transparent px-3 py-1.5 text-sm dark:border-zinc-700";

/**
 * Lejátszási lista: the Esemény's Spotify playlist, its Dalok with who
 * added them, and the form to add one.
 */
export async function LejatszasiListaPanel({ esemeny }: KiegeszitoPanelProps) {
  const lista = await getLejatszasiLista(esemeny.id);
  if (lista === null) {
    return null;
  }
  const { configured, playlistUrl, dalok, canAdd } = lista;
  const dalokOpen =
    esemeny.allapot === "veglegesitve" || esemeny.allapot === "lezajlott";

  return (
    <div className="flex flex-col gap-4">
      {!configured ? (
        <p className="rounded-xl bg-amber-50 p-3 text-sm text-amber-900 dark:bg-amber-950 dark:text-amber-200">
          A Spotify nincs beállítva, ezért nincs lejátszási lista, és dalt sem
          lehet hozzáadni.
        </p>
      ) : playlistUrl !== "" ? (
        <p className="text-sm">
          <a
            href={playlistUrl}
            target="_blank"
            rel="noreferrer"
            className={linkClass}
          >
            Lejátszási lista megnyitása a Spotifyban
          </a>
        </p>
      ) : (
        <p className="text-sm text-zinc-500">
          A lejátszási lista készül… Frissítsd az oldalt egy perc múlva. Ha
          sokáig nem jelenik meg, egy dal hozzáadása vagy a kiegészítő ki- és
          bekapcsolása újra megpróbálja.
        </p>
      )}

      {dalok.length === 0 ? (
        <p className="text-sm text-zinc-500">Még nincs egy dal sem.</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {dalok.map((dal) => (
            <li
              key={dal.id}
              className="flex items-start justify-between gap-4 border-t border-zinc-200 pt-2 first:border-t-0 first:pt-0 dark:border-zinc-800"
            >
              <div className="flex min-w-0 flex-col">
                <a
                  href={dal.spotifyUrl}
                  target="_blank"
                  rel="noreferrer"
                  className={`${linkClass} font-medium`}
                >
                  {dal.cim !== "" ? dal.cim : dal.spotifyUrl}
                </a>
                <span className="text-sm text-zinc-600 dark:text-zinc-400">
                  {dal.eloadok !== "" ? `${dal.eloadok} · ` : ""}
                  {dal.addedByName} tette fel
                  {dal.felkerult ? "" : " · még nincs a listán"}
                </span>
              </div>
              {dal.canRemove ? (
                <form action={removeDalAction.bind(null, esemeny.id, dal.id)}>
                  <button
                    type="submit"
                    className={`${secondaryButtonClass} text-red-700 dark:text-red-400`}
                  >
                    Törlés
                  </button>
                </form>
              ) : null}
            </li>
          ))}
        </ul>
      )}

      {canAdd ? (
        <form
          action={addDalAction.bind(null, esemeny.id)}
          className="flex flex-wrap items-end gap-2"
        >
          <label className="flex min-w-64 flex-1 flex-col gap-1 text-sm">
            Új dal (Spotify link)
            <input
              name="link"
              required
              placeholder="https://open.spotify.com/track/…"
              className={inputClass}
            />
          </label>
          <button type="submit" className={secondaryButtonClass}>
            Hozzáadás
          </button>
        </form>
      ) : configured ? (
        <p className="text-sm text-zinc-500">
          {dalokOpen
            ? "Dalt a résztvevők adhatnak hozzá."
            : "Dalt a véglegesítés után lehet hozzáadni."}
        </p>
      ) : null}
    </div>
  );
}

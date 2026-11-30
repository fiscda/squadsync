import { getLejatszasiLista } from "@/lib/kiegeszito/lejatszasi_lista";
import { inputSmClass, linkClass, secondaryButtonClass } from "@/lib/ui";
import type { KiegeszitoPanelProps } from "../panel-props";
import { addDalAction, removeDalAction } from "./actions";

const inputClass = inputSmClass;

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
        <p className="rounded-xl bg-warning-soft p-3 text-sm text-warning-ink">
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
        <p className="text-sm text-muted">
          A lejátszási lista készül… Frissítsd az oldalt egy perc múlva. Ha
          sokáig nem jelenik meg, egy dal hozzáadása vagy a kiegészítő ki- és
          bekapcsolása újra megpróbálja.
        </p>
      )}

      {dalok.length === 0 ? (
        <p className="text-sm text-muted">Még nincs egy dal sem.</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {dalok.map((dal) => (
            <li
              key={dal.id}
              className="flex items-start justify-between gap-4 border-t border-line pt-2 first:border-t-0 first:pt-0"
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
                <span className="text-sm text-muted">
                  {dal.eloadok !== "" ? `${dal.eloadok} · ` : ""}
                  {dal.addedByName} tette fel
                  {dal.felkerult ? "" : " · még nincs a listán"}
                </span>
              </div>
              {dal.canRemove ? (
                <form action={removeDalAction.bind(null, esemeny.id, dal.id)}>
                  <button
                    type="submit"
                    className={`${secondaryButtonClass} text-danger`}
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
        <p className="text-sm text-muted">
          {dalokOpen
            ? "Dalt a résztvevők adhatnak hozzá."
            : "Dalt a véglegesítés után lehet hozzáadni."}
        </p>
      ) : null}
    </div>
  );
}

import { ListMusic } from "lucide-react";
import { LejatszasiListaPanel } from "./panel";

/** Lejátszási lista's entry in kiegeszitok/registry.tsx. */
export const lejatszasiListaEntry = {
  label: "Lejátszási lista",
  icon: ListMusic,
  Panel: LejatszasiListaPanel,
  hibak: {
    lejatszasi_lista_nincs_beallitva:
      "A Spotify nincs beállítva, ezért most nem lehet dalt hozzáadni.",
    lejatszasi_lista_rossz_link:
      "Ez nem Spotify dal link. Másold be a dal linkjét (https://open.spotify.com/track/…) vagy URI-ját (spotify:track:…).",
    lejatszasi_lista_nincs_ilyen_dal:
      "Ilyen dalt nem talál a Spotify. Ellenőrizd a linket.",
    lejatszasi_lista_duplikalt: "Ez a dal már rajta van a listán.",
    lejatszasi_lista_closed:
      "Dalt csak véglegesített vagy lezajlott eseményhez lehet hozzáadni vagy törölni.",
    lejatszasi_lista_tele: "A lista megtelt, több dal nem fér rá.",
    lejatszasi_lista_not_resztvevo:
      "Dalt csak a résztvevők adhatnak hozzá: mondj igent a végleges időpontra.",
  },
};

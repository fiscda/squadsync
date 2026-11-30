import {
  Backpack,
  BedDouble,
  Car,
  type LucideIcon,
  ReceiptText,
  Utensils,
} from "lucide-react";
import type { ReactNode } from "react";
import type { KiegeszitoKind } from "@/lib/backend";
import { AutokPanel } from "./autok/panel";
import { FelszerelesPanel } from "./felszereles/panel";
import { KajaPanel } from "./kaja/panel";
import { KoltsegekPanel } from "./koltsegek/panel";
import { lejatszasiListaEntry } from "./lejatszasi_lista/entry";
import type { KiegeszitoPanelProps } from "./panel-props";
import { SzallasPanel } from "./szallas/panel";

/**
 * Every Kiegészítő as the Esemény page shows it. To add one, write its panel
 * (kiegeszitok/<kind>/panel.tsx, a server component that fetches its own
 * data) and set Panel on its entry below. hibak words the error codes its
 * Go routes answer with, shown above the page as ?hiba=<code>; prefix them
 * with the kind ("felszereles_too_much") so they never clash.
 *
 * The toggles list only the Kiegészítők Go reports (the built ones); one
 * without a Panel shows nothing when switched on.
 */
export const kiegeszitoRegistry: Record<
  KiegeszitoKind,
  {
    label: string;
    icon: LucideIcon;
    Panel:
      | ((props: KiegeszitoPanelProps) => ReactNode | Promise<ReactNode>)
      | null;
    hibak?: Record<string, string>;
  }
> = {
  koltsegek: {
    label: "Költségek",
    icon: ReceiptText,
    Panel: KoltsegekPanel,
    hibak: {
      koltsegek_closed:
        "Kiadást csak véglegesített vagy lezajlott eseménynél lehet rögzíteni vagy módosítani.",
      koltsegek_locked:
        "Az elszámolás már elkészült, ezért a kiadások le vannak zárva.",
      koltsegek_not_resztvevo:
        "A fizető és a megosztás új tagjai csak a mostani résztvevők közül lehetnek.",
      koltsegek_split_sum:
        "Az egyedi összegeknek pontosan ki kell adniuk a kiadás teljes összegét.",
      koltsegek_elszamolas_not_open:
        "Az elszámolás csak lezajlott eseménynél nyílik meg, és csak ha van legalább egy kiadás.",
      koltsegek_elszamolas_tervezett:
        "Amíg te vagy egy tervezett kiadás fizetője, nem jelezheted, hogy rögzítetted a kiadásaidat. Jelöld kifizetettnek a valódi összeggel, vagy töröld.",
      koltsegek_elszamolas_not_resztvevo:
        "A kiadások rögzítését csak a résztvevők jelezhetik.",
      koltsegek_elszamolas_kiszamolva:
        "Az elszámolás közben elkészült, ezen már nem lehet változtatni.",
      koltsegek_elszamolas_not_kiszamolva:
        "Az elszámolás még nem készült el, így nincs mit újranyitni.",
      koltsegek_elszamolas_megvolt:
        "Az elszámolást már nem lehet újranyitni, mert egy utalás megvoltnak van jelölve.",
      koltsegek_elszamolva:
        "Minden utalás megvolt, az esemény el van számolva: ezen már nem lehet változtatni.",
      koltsegek_not_szervezo: "Ezt csak az esemény szervezője teheti meg.",
    },
  },
  autok: {
    label: "Autók",
    icon: Car,
    Panel: AutokPanel,
    hibak: {
      autok_full: "Ebben az autóban már nincs szabad hely.",
      autok_already_sofor: "Már ajánlottál egy autót.",
      autok_sofor_cant_ride:
        "A sofőr nem ülhet másik autóba, és nem lehet „saját úton” sem.",
      autok_already_seated:
        "Már van helyed egy autóban. Előbb szállj ki, utána szállhatsz be máshova.",
      autok_koltsegek_off:
        "Az üzemanyag rögzítéséhez a Költségek kiegészítő kell. Kérd meg a szervezőt, hogy kapcsolja be.",
      autok_seats_below_utasok:
        "Az autóban több utas ül, mint ahány helyet megadtál.",
    },
  },
  szallas: {
    label: "Szállás",
    icon: BedDouble,
    Panel: SzallasPanel,
    hibak: {
      szallas_agy_full: "Ebben az ágyban már nincs szabad hely.",
      szallas_already_in_agy:
        "Már van ágyad. Előbb költözz ki belőle, utána választhatsz másikat.",
      szallas_capacity_below_alvok:
        "Az ágyban többen alszanak, mint ahány férőhelyet megadtál. Előbb vedd ki őket, vagy töröld az ágyat.",
    },
  },
  felszereles: {
    label: "Felszerelés",
    icon: Backpack,
    Panel: FelszerelesPanel,
    hibak: {
      felszereles_too_much:
        "Ennyit nem vállalhatsz: többet, mint ami még hiányzik.",
      felszereles_mindenki_hozza:
        "Ezt mindenki maga hozza, nem lehet vállalni.",
      felszereles_tetel_claimed:
        "Ez a módosítás ütközik a vállalásokkal: a mennyiség nem lehet kevesebb a vállaltnál, és vállalt tétel nem lehet „mindenki hozza”.",
    },
  },
  kaja: {
    label: "Kaja",
    icon: Utensils,
    Panel: KajaPanel,
    hibak: {
      kaja_limit:
        "Elértad a határt: ennyi étkezés vagy javaslat már nem fér bele.",
    },
  },
  lejatszasi_lista: lejatszasiListaEntry,
};

export function isKiegeszitoKind(value: unknown): value is KiegeszitoKind {
  return typeof value === "string" && Object.hasOwn(kiegeszitoRegistry, value);
}

/** The framework's error codes (see httpapi/kiegeszito.go). */
const frameworkHibak: Record<string, string> = {
  kiegeszito_off: "Ez a kiegészítő közben ki lett kapcsolva.",
  kiegeszito_locked:
    "Ebben az állapotban ezt a kiegészítőt már nem lehet be- vagy kikapcsolni.",
  kiegeszito_in_use:
    "Ezt a kiegészítőt most nem lehet kikapcsolni, mert használatban van (a Költségeket például addig, amíg van benne kiadás).",
  setup_closed: "Elmaradt vagy lezajlott eseménynél már nem lehet módosítani.",
  claiming_closed:
    "Vállalni csak véglegesített eseménynél lehet. Újranyitott egyeztetés alatt a vállalások be vannak fagyasztva.",
  not_resztvevo:
    "Vállalni csak résztvevőként lehet: mondj igent a végleges időpontra.",
  not_permitted: "Ehhez nincs jogod.",
  ervenytelen: "Valamelyik mező hibás. Ellenőrizd az adatokat.",
  nincs: "Ez közben megszűnt. Az oldal már a mostani állapotot mutatja.",
};

/** The notice for a Kiegészítő error code, or null if it isn't one. */
export function kiegeszitoHibaText(code: unknown): string | null {
  if (typeof code !== "string") {
    return null;
  }
  if (Object.hasOwn(frameworkHibak, code)) {
    return frameworkHibak[code];
  }
  for (const entry of Object.values(kiegeszitoRegistry)) {
    if (entry.hibak && Object.hasOwn(entry.hibak, code)) {
      return entry.hibak[code];
    }
  }
  return null;
}

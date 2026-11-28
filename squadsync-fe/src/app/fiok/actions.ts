"use server";

import { revalidatePath } from "next/cache";
import { redirect, unstable_rethrow } from "next/navigation";
import {
  BackendError,
  disconnectGoogleNaptar,
  unlinkDiscordAccount,
} from "@/lib/backend";
import { requireFelhasznalo } from "@/lib/felhasznalo";

/**
 * Unlinks one of the Felhasználó's extra Discord accounts. It then gets no
 * more DMs, and the bot treats it as unknown. The main account has no
 * button; a 404 or 409 means the page is stale, so just show it again.
 */
export async function unlinkDiscordAccountAction(discordId: string) {
  const felhasznalo = await requireFelhasznalo();
  try {
    await unlinkDiscordAccount(felhasznalo.id, discordId);
  } catch (err) {
    unstable_rethrow(err);
    if (
      !(
        err instanceof BackendError &&
        (err.status === 404 || err.status === 409)
      )
    ) {
      throw err;
    }
  }
  revalidatePath("/fiok");
}

/**
 * Disconnects Google Calendar: Go stops syncing, deletes the "Squad Sync"
 * calendar and revokes the token. /fiok then says how it went.
 */
export async function disconnectGoogleNaptarAction() {
  const felhasznalo = await requireFelhasznalo();
  let result: "levalasztva" | "levalasztas-hiba" = "levalasztva";
  try {
    await disconnectGoogleNaptar(felhasznalo.id);
  } catch (err) {
    unstable_rethrow(err);
    console.error("disconnecting Google Calendar failed", err);
    result = "levalasztas-hiba";
  }
  revalidatePath("/fiok");
  redirect(`/fiok?google=${result}`);
}

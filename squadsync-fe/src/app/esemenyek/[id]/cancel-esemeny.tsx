"use client";

import { useState } from "react";
import { useFormStatus } from "react-dom";
import { dangerButtonClass, secondaryButtonClass } from "@/lib/ui";
import { cancelEsemenyAction } from "../actions";

/**
 * The Szervező's "Lemondás" button. Cancelling is final, so it asks once
 * more inline before submitting.
 */
export function CancelEsemeny({ esemenyId }: { esemenyId: string }) {
  const [confirming, setConfirming] = useState(false);

  if (!confirming) {
    return (
      <button
        type="button"
        onClick={() => setConfirming(true)}
        className={`${secondaryButtonClass} text-danger`}
      >
        Lemondás
      </button>
    );
  }
  return (
    <form
      action={cancelEsemenyAction.bind(null, esemenyId)}
      className="flex flex-col gap-2 rounded-2xl border border-danger-line p-3"
    >
      <p className="text-sm">
        Biztosan lemondod? Az esemény elmarad, ezt nem lehet visszavonni, és
        mindenki értesítést kap róla.
      </p>
      <div className="flex flex-wrap gap-2">
        <ConfirmButton />
        <button
          type="button"
          onClick={() => setConfirming(false)}
          className={secondaryButtonClass}
        >
          Mégse
        </button>
      </div>
    </form>
  );
}

function ConfirmButton() {
  const { pending } = useFormStatus();
  return (
    <button type="submit" disabled={pending} className={dangerButtonClass}>
      {pending ? "Lemondás…" : "Igen, lemondom"}
    </button>
  );
}

"use client";

import { useActionState } from "react";
import { buttonClass, cardClass, inputClass } from "@/lib/ui";
import { type CreateCsoportState, createCsoportAction } from "./actions";

export function CreateCsoportForm() {
  const [state, action, pending] = useActionState<CreateCsoportState, FormData>(
    createCsoportAction,
    {},
  );

  return (
    <form action={action} className={`${cardClass} flex flex-col gap-3`}>
      <label htmlFor="name" className="text-sm font-semibold">
        Új csoport létrehozása
      </label>
      <div className="flex flex-col gap-3 sm:flex-row">
        <input
          id="name"
          name="name"
          required
          maxLength={60}
          placeholder="Pl. Péntek esték"
          autoComplete="off"
          className={`${inputClass} sm:flex-1`}
        />
        <button type="submit" disabled={pending} className={buttonClass}>
          {pending ? "Létrehozás…" : "Létrehozás"}
        </button>
      </div>
      {state.error ? (
        <p role="alert" className="text-sm text-danger">
          {state.error}
        </p>
      ) : null}
    </form>
  );
}

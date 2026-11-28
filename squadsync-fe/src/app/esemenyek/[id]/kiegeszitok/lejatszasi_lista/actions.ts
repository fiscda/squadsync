"use server";

import { addDal, removeDal } from "@/lib/kiegeszito/lejatszasi_lista";
import { runKiegeszitoChange } from "../run-change";

export async function addDalAction(esemenyId: string, formData: FormData) {
  const link = String(formData.get("link") ?? "").trim();
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    addDal(felhasznaloId, esemenyId, link),
  );
}

export async function removeDalAction(esemenyId: string, dalId: string) {
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    removeDal(felhasznaloId, esemenyId, dalId),
  );
}

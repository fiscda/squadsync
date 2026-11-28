"use server";

import {
  addEtkezes,
  addJavaslat,
  deleteEtkezes,
  deleteJavaslat,
  moveEtkezes,
  renameEtkezes,
  setNyertes,
  setSzavazat,
} from "@/lib/kiegeszito/kaja";
import { runKiegeszitoChange } from "../run-change";

function text(formData: FormData, name: string): string {
  return String(formData.get(name) ?? "").trim();
}

export async function addEtkezesAction(esemenyId: string, formData: FormData) {
  const name = text(formData, "name");
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    addEtkezes(felhasznaloId, esemenyId, name),
  );
}

export async function renameEtkezesAction(
  esemenyId: string,
  etkezesId: string,
  formData: FormData,
) {
  const name = text(formData, "name");
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    renameEtkezes(felhasznaloId, esemenyId, etkezesId, name),
  );
}

export async function moveEtkezesAction(
  esemenyId: string,
  etkezesId: string,
  direction: -1 | 1,
) {
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    moveEtkezes(felhasznaloId, esemenyId, etkezesId, direction),
  );
}

export async function deleteEtkezesAction(
  esemenyId: string,
  etkezesId: string,
) {
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    deleteEtkezes(felhasznaloId, esemenyId, etkezesId),
  );
}

/** Picks the winner of an Étkezés; an empty javaslatId clears it. */
export async function setNyertesAction(
  esemenyId: string,
  etkezesId: string,
  javaslatId: string,
) {
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    setNyertes(felhasznaloId, esemenyId, etkezesId, javaslatId),
  );
}

export async function addJavaslatAction(
  esemenyId: string,
  etkezesId: string,
  formData: FormData,
) {
  const name = text(formData, "name");
  const note = text(formData, "note");
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    addJavaslat(felhasznaloId, esemenyId, etkezesId, name, note),
  );
}

export async function deleteJavaslatAction(
  esemenyId: string,
  javaslatId: string,
) {
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    deleteJavaslat(felhasznaloId, esemenyId, javaslatId),
  );
}

/**
 * Backs a Javaslat (backed) or stops backing it, as the caller or, with the
 * vendegId, as their name-only Vendég.
 */
export async function setSzavazatAction(
  esemenyId: string,
  javaslatId: string,
  backed: boolean,
  vendegId: string,
) {
  await runKiegeszitoChange(esemenyId, (felhasznaloId) =>
    setSzavazat(felhasznaloId, esemenyId, javaslatId, backed, vendegId),
  );
}

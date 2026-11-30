import { Suspense } from "react";
import { getMyCsoportok } from "@/lib/csoport";
import { hintClass, pageClass, pageTitleClass } from "@/lib/ui";
import { CreateCsoportForm } from "./create-csoport-form";
import { CsoportList } from "./csoport-list";

export default function CsoportokPage() {
  return (
    <main className={pageClass}>
      <h1 className={pageTitleClass}>Csoportjaim</h1>
      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        <Csoportok />
      </Suspense>
    </main>
  );
}

// Reads the session, so it streams in behind the Suspense boundary.
async function Csoportok() {
  const csoportok = await getMyCsoportok();

  return (
    <>
      {csoportok.length === 0 ? (
        <p className={hintClass}>
          Még egyetlen csoportnak sem vagy tagja. Hozz létre egyet, vagy kérj
          meghívó linket egy barátodtól.
        </p>
      ) : (
        <CsoportList csoportok={csoportok} />
      )}
      <CreateCsoportForm />
    </>
  );
}

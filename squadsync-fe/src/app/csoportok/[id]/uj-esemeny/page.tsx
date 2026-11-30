import { ChevronLeft } from "lucide-react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { getCsoport } from "@/lib/csoport";
import { backLinkClass, linkClass } from "@/lib/ui";
import { EsemenyForm } from "./esemeny-form";

export default function UjEsemenyPage({
  params,
}: PageProps<"/csoportok/[id]/uj-esemeny">) {
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-8 px-4 py-6 sm:px-8 sm:py-10">
      <Suspense fallback={<p className="text-muted">Betöltés…</p>}>
        {params.then(({ id }) => (
          <UjEsemeny csoportId={id} />
        ))}
      </Suspense>
    </main>
  );
}

// Reads the session and the route params, so it streams in behind Suspense.
async function UjEsemeny({ csoportId }: { csoportId: string }) {
  const csoport = await getCsoport(csoportId);
  if (!csoport) {
    notFound();
  }
  return (
    <>
      <div className="flex flex-col gap-2">
        <Link href={`/csoportok/${csoport.id}`} className={backLinkClass}>
          <ChevronLeft aria-hidden="true" />
          {csoport.name}
        </Link>
        <h1 className="text-2xl leading-tight font-semibold tracking-tight sm:text-[1.75rem]">
          Új esemény
        </h1>
      </div>
      <EsemenyForm csoportId={csoport.id} />
    </>
  );
}

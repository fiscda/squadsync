// Tailwind classes shared by the pages. Colours come from the tokens in
// app/globals.css, which carry their own dark values.

const buttonBase =
  "inline-flex shrink-0 items-center justify-center gap-2 rounded-lg text-sm font-medium whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-50 [&_svg]:size-4 [&_svg]:shrink-0";

/** The one primary action of a section. */
export const buttonClass = `${buttonBase} h-10 bg-accent px-4 font-semibold text-on-accent shadow-xs hover:bg-accent-hover`;

export const secondaryButtonClass = `${buttonBase} h-9 border border-line-strong bg-surface px-3.5 text-foreground shadow-xs hover:bg-subtle`;

/** A destructive action that still needs a second step. */
export const dangerSecondaryButtonClass = `${buttonBase} h-9 border border-line-strong bg-surface px-3.5 text-danger shadow-xs hover:border-danger-line hover:bg-danger-soft`;

/** The final, confirmed destructive action. */
export const dangerButtonClass = `${buttonBase} h-9 bg-danger-solid px-3.5 font-semibold text-white shadow-xs hover:opacity-90`;

export const linkClass =
  "font-medium text-accent underline decoration-accent/30 underline-offset-4 transition-colors hover:decoration-accent";

/** A quiet link back up the hierarchy ("← Csoport"). */
export const backLinkClass =
  "inline-flex items-center gap-1 self-start text-sm font-medium text-muted transition-colors hover:text-foreground [&_svg]:size-4";

export const cardClass = "rounded-xl border border-line bg-surface p-4";

export const inputClass =
  "h-10 min-w-0 rounded-lg border border-line-strong bg-surface px-3 text-sm text-foreground shadow-xs transition-colors placeholder:text-muted hover:border-muted/60 focus:border-accent focus:ring-3 focus:ring-accent/20 focus:outline-none";

/** The compact input used inside Kiegészítő panels. */
export const inputSmClass = inputClass.replace("h-10", "h-9");

/** A disclosure toggle; pair it with <SummaryChevron /> and a `group` details. */
export const summaryClass =
  "inline-flex cursor-pointer list-none items-center gap-1.5 rounded-md text-muted transition-colors select-none hover:text-foreground [&::-webkit-details-marker]:hidden";

export const labelClass = "text-sm font-medium";

export const hintClass = "text-sm text-muted";

/** Page containers inside the app shell. */
export const pageClass =
  "mx-auto flex w-full max-w-3xl flex-1 flex-col gap-8 px-4 py-6 sm:px-8 sm:py-10";

export const pageTitleClass =
  "text-2xl leading-tight font-semibold tracking-tight sm:text-[1.75rem]";

export const sectionTitleClass = "text-lg font-semibold tracking-tight";

/** One option of a segmented control or a pressable chip. */
export function toggleClass(pressed: boolean, tone: Tone = "accent"): string {
  const on: Record<Tone, string> = {
    accent:
      "border-accent/40 bg-accent-soft text-accent-ink hover:border-accent/70",
    success: "border-success-solid bg-success-solid text-white",
    warning: "border-warning-solid bg-warning-solid text-white",
    danger: "border-danger-solid bg-danger-solid text-white",
    neutral: "border-foreground bg-foreground text-background",
  };
  return `${buttonBase} h-9 border px-3.5 ${
    pressed
      ? on[tone]
      : "border-line-strong bg-surface text-foreground hover:bg-subtle"
  }`;
}

export type Tone = "accent" | "success" | "warning" | "danger" | "neutral";

const badgeTones: Record<Tone, string> = {
  accent: "bg-accent-soft text-accent-ink",
  success: "bg-success-soft text-success-ink",
  warning: "bg-warning-soft text-warning-ink",
  danger: "bg-danger-soft text-danger-ink",
  neutral: "bg-subtle text-muted",
};

export function badgeClass(tone: Tone = "neutral"): string {
  return `inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-semibold whitespace-nowrap [&_svg]:size-3.5 ${badgeTones[tone]}`;
}

const alertTones: Record<Exclude<Tone, "neutral">, string> = {
  accent: "border-accent/30 bg-accent-soft text-accent-ink",
  success: "border-success-line bg-success-soft text-success-ink",
  warning: "border-warning-line bg-warning-soft text-warning-ink",
  danger: "border-danger-line bg-danger-soft text-danger-ink",
};

/** A notice box: why something was refused, or a state worth stopping on. */
export function alertClass(tone: Exclude<Tone, "neutral">): string {
  return `flex items-start gap-3 rounded-xl border p-4 text-sm [&_svg]:mt-0.5 [&_svg]:size-4 [&_svg]:shrink-0 ${alertTones[tone]}`;
}

/** A date like "2026. március 2." in the group's time zone. */
export function formatDate(iso: string): string {
  return new Intl.DateTimeFormat("hu-HU", {
    dateStyle: "long",
    timeZone: "Europe/Budapest",
  }).format(new Date(iso));
}

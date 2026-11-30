---
name: Squad Sync
description: Időpontok és szervezés a baráti csoportodnak.
colors:
  background: "#fafafa"
  foreground: "#18181b"
  surface: "#ffffff"
  sidebar: "#f4f4f5"
  subtle: "#f4f4f5"
  line: "#e4e4e7"
  line-strong: "#d4d4d8"
  muted: "#62626b"
  accent: "#4f46e5"
  accent-hover: "#4338ca"
  accent-soft: "#eef2ff"
  accent-ink: "#3730a3"
  on-accent: "#ffffff"
  success: "#15803d"
  success-solid: "#15803d"
  success-soft: "#f0fdf4"
  success-ink: "#14532d"
  success-line: "#bbf7d0"
  warning: "#b45309"
  warning-solid: "#b45309"
  warning-soft: "#fffbeb"
  warning-ink: "#78350f"
  warning-line: "#fde68a"
  danger: "#b91c1c"
  danger-solid: "#dc2626"
  danger-soft: "#fef2f2"
  danger-ink: "#7f1d1d"
  danger-line: "#fecaca"
  heat-0: "#f4f4f5"
  heat-1: "#dcfce7"
  heat-2: "#86efac"
  heat-3: "#15803d"
  heat-4: "#14532d"
  heat-ink-hi: "#ffffff"
typography:
  headline:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.025em"
  title:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.556
    letterSpacing: "-0.025em"
  title-panel:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.5
  title-card:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.43
  body:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.5
    fontFeature: "\"cv11\", \"ss01\""
  body-sm:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
  label:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 600
    lineHeight: 1.33
  mono:
    fontFamily: "Geist Mono, ui-monospace, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
rounded:
  md: "6px"
  lg: "8px"
  xl: "12px"
  2xl: "16px"
  full: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  2xl: "32px"
  3xl: "40px"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
    padding: "0 16px"
    height: "40px"
  button-primary-hover:
    backgroundColor: "{colors.accent-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
    padding: "0 14px"
    height: "36px"
  button-secondary-hover:
    backgroundColor: "{colors.subtle}"
  button-danger-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.danger}"
    rounded: "{rounded.lg}"
    padding: "0 14px"
    height: "36px"
  button-danger-secondary-hover:
    backgroundColor: "{colors.danger-soft}"
  button-danger:
    backgroundColor: "{colors.danger-solid}"
    textColor: "#ffffff"
    rounded: "{rounded.lg}"
    padding: "0 14px"
    height: "36px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "40px"
  input-compact:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "36px"
  card:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.xl}"
    padding: "16px"
  inline-form-panel:
    rounded: "{rounded.2xl}"
    padding: "12px"
  toggle:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.lg}"
    padding: "0 14px"
    height: "36px"
  toggle-pressed:
    backgroundColor: "{colors.accent-soft}"
    textColor: "{colors.accent-ink}"
  answer-igen-pressed:
    backgroundColor: "{colors.success-solid}"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "32px"
  answer-talan-pressed:
    backgroundColor: "{colors.warning-solid}"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "32px"
  answer-nem-pressed:
    backgroundColor: "{colors.danger-solid}"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "32px"
  answer-unpressed:
    textColor: "{colors.muted}"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "32px"
  badge-neutral:
    backgroundColor: "{colors.subtle}"
    textColor: "{colors.muted}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  badge-accent:
    backgroundColor: "{colors.accent-soft}"
    textColor: "{colors.accent-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  badge-success:
    backgroundColor: "{colors.success-soft}"
    textColor: "{colors.success-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  badge-warning:
    backgroundColor: "{colors.warning-soft}"
    textColor: "{colors.warning-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  badge-danger:
    backgroundColor: "{colors.danger-soft}"
    textColor: "{colors.danger-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  alert-warning:
    backgroundColor: "{colors.warning-soft}"
    textColor: "{colors.warning-ink}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.xl}"
    padding: "16px"
  alert-danger:
    backgroundColor: "{colors.danger-soft}"
    textColor: "{colors.danger-ink}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.xl}"
    padding: "16px"
  nav-sidebar:
    backgroundColor: "{colors.sidebar}"
    width: "240px"
  nav-link:
    textColor: "{colors.muted}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: "0 10px"
    height: "32px"
  nav-link-hover:
    backgroundColor: "{colors.subtle}"
    textColor: "{colors.foreground}"
  nav-link-active:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.foreground}"
  topbar:
    height: "56px"
  list-row:
    backgroundColor: "{colors.surface}"
    padding: "12px 16px"
  list-row-hover:
    backgroundColor: "{colors.subtle}"
---

# Design System: Squad Sync

## Overview

**Creative North Star: "The Calm Planner"**

The category standard, executed with care: a calm, precise, neutral app where the squad's plans read at a glance. Zinc greys carry the structure, a single indigo marks what you can act on, and green, amber and red appear only where an answer or a state needs them. The personality lives in the Hungarian copy, not in the chrome; the interface refuses themed costume.

Density is moderate and work-oriented, in the Linear and Cal.com tradition: 14px is the working text size, hairline borders separate rather than shadows, and every count, sum and time sits on tabular figures so columns line up. Phones get the same features in a single column behind a sticky top bar; desktops get a 240px sidebar and a second column for the Esemény's context.

Light and dark both follow the system setting. Every colour token carries its own dark value, so no component needs a dark variant.

**Key Characteristics:**
- Zinc neutrals, one indigo accent, semantic green/amber/red reserved for igen/talán/nem and states.
- Inter with `cv11` and `ss01`, 15px body, tabular numerals for every count, amount and time.
- Hairline borders and tonal layering; shadow only as a whisper on controls and a soft lift on rare raised surfaces.
- Gently rounded rectangles: 6px for small things, 8px for controls, 12px for cards.
- Lucide icons, never emoji or text glyphs.

## Colors

A restrained zinc ground with one indigo voice and a semantic triad that means something every time it appears.

### Primary
- **Signal Indigo** (accent): primary buttons, the pressed state of toggles, links, focus outlines, caret, checkbox fills, text selection tint, the logo tile, the rank-one Helyezés tile and avatar initials. Its hover is a deeper indigo (accent-hover); in dark mode it lightens to a periwinkle so it stays legible on near-black.
- **Indigo Wash** (accent-soft) with **Indigo Ink** (accent-ink): the quiet form of the accent, used for pressed toggles, accent badges (Egyeztetés), Kiegészítő panel icon tiles and initial avatars.
- **On Accent** (on-accent): text on a solid indigo fill. White in light mode, near-black in dark mode, because the dark accent is light.

### Semantic (answers and states)
- **Igen Green** (success family): igen answers, the Véglegesítve state, the confirmed Időpont's frame, Résztvevő avatars, settled money. Solid fill for a pressed igen; soft wash plus ink for badges and alerts; line for frames.
- **Talán Amber** (warning family): talán answers and warning notices (a refused action, an expiring invite).
- **Nem Red** (danger family): nem answers, Elmaradt, destructive actions and their confirmation panels.
- Each family has five roles: text (`success`), solid fill (`*-solid`), soft wash (`*-soft`), ink on the wash (`*-ink`) and border (`*-line`). The solid fills keep the same value in both modes so white text on them always passes.

### Neutral
- **Zinc Ground** (background): the page canvas behind everything, faintly off-white; near-black in dark mode.
- **Ink Zinc** (foreground): all primary text.
- **Paper White** (surface): cards, lists, inputs, buttons and the top bar; the layer content sits on.
- **Sidebar Zinc** (sidebar): the desktop navigation column, one step darker than the ground.
- **Subtle Zinc** (subtle): hover fills, neutral badges, the Időpont answer footer, initial tiles.
- **Hairline** (line) and **Firm Hairline** (line-strong): dividers, card borders, and (stronger) control borders.
- **Quiet Zinc** (muted): secondary text, hints, meta, inactive navigation. Tuned darker than zinc-500 to pass AA on the ground.

### Heat ramp
- **heat-0 to heat-4**: the Ráérés heatmap, from nobody free (a neutral zinc) through two pale greens to deep green when everyone is free. The two top steps take white numerals (heat-ink-hi). The legend shows all five swatches between "senki" and "mindenki".

### Named Rules
**The Token-Only Rule.** Colour is applied only through the tokens in `globals.css` (bg-surface, text-muted, border-line, bg-success-soft…). Raw palette classes (zinc-200, indigo-600) and `dark:` variants are not used; the tokens carry the dark values. The one literal is white text on the `*-solid` fills, which are held constant across modes for exactly that pairing.

**The One Voice Rule.** Indigo is the only accent. It marks what you can act on and where focus is, never decoration.

**The Meaning-Only Triad Rule.** Green, amber and red appear only where they carry an igen/talán/nem answer or a state (Véglegesítve, Elmaradt, warning, destructive). They are never used as decoration or to brighten a page.

## Typography

**Body Font:** Inter (with ui-sans-serif, system-ui)
**Mono Font:** Geist Mono (with ui-monospace), only for copyable links

**Character:** One neutral grotesque at a tight scale, set with the `cv11` (single-storey a) and `ss01` (open digits) features. Hierarchy comes from weight (400 body, 500 labels and links, 600 titles) more than size.

### Hierarchy
- **Headline** (600, 24px on phones, 28px from sm, line-height 1.25, tracking -0.025em): the page title, one per page (Esemény title, Csoport name).
- **Title** (600, 18px, tracking -0.025em): section headings (Időpontok, Kiegészítők, Események, Ráérés).
- **Title Panel** (600, 16px): a Kiegészítő panel heading beside its icon tile.
- **Title Card** (600, 14px): side-card headings (Résztvevők, Helyszín, Szervezőként) and the Időpont time line.
- **Body** (400, 15px, line-height 1.5): running text and descriptions, capped at 70ch.
- **Body Small** (400–500, 14px): the working size for controls, meta, hints, lists and form labels.
- **Label** (600, 12px): badges; 12px at 500 muted for sidebar group headings (Csoportjaid, Vendégként).

### Named Rules
**The Tabular Rule.** Counts, money and times use tabular numerals (`time`, `td` and the `.tabular` utility), so they line up in columns.

**The Sentence-Case Rule.** Headings and labels are sentence case at normal tracking; there are no uppercase, letter-spaced labels.

## Layout

- **Shell.** From lg (1024px) a sticky, full-height 240px sidebar on Sidebar Zinc with a right hairline: logo row (56px), main navigation (Csoportok, Ráérés, Fiók), then the "Csoportjaid" and "Vendégként" lists with initial tiles, and the user with Kilépés pinned at the bottom. Below lg it becomes a sticky 56px top bar (surface at 90% with backdrop blur, bottom hairline) holding the logo and the three main links; labels collapse to icons under 380px. The shell marks the current Csoport even on an Esemény page.
- **Page containers.** Most pages are a centred column (max 768px) with 16px gutters on phones and 32px from sm, and 24px/40px vertical padding. The Esemény page widens to 1152px.
- **Esemény grid.** From lg, two columns: a fluid main column and a 320px side column (40px column gap) that holds Résztvevők, Helyszín and the Szervező controls. On phones it stacks into one column.
- **Rhythm.** A 4px base. 8px between related controls, 12px within a card section, 16px card padding and between cards, 24–32px between page sections.
- **Forms.** Stacked on phones (flex-col) and in a row from sm; the input takes the remaining width only from sm (`sm:flex-1`).

## Elevation & Depth

Depth is tonal first: a faint zinc ground, white surfaces on it, hairline borders between. Shadows are rare and soft.

### Shadow Vocabulary
- **Whisper** (`0 1px 2px 0 rgb(0 0 0 / 0.05)`): buttons, inputs, the pressed answer and the active sidebar link. Barely there; it gives controls a physical edge.
- **Raised** (`0 1px 2px rgb(24 24 27 / 0.05), 0 4px 12px -2px rgb(24 24 27 / 0.06)`; darker in dark mode): a surface lifted off the page, such as the login card on the home page.

### Named Rules
**The Hairline-First Rule.** Cards, lists and panels are separated by a 1px hairline, not a shadow. Raised shadow is for a surface that genuinely floats above the page.

## Shapes

Gently rounded rectangles throughout, scaled to the element: 6px for small marks (badges, nav links, the answer segments, heatmap days), 8px for controls (buttons, inputs, toggles, icon tiles), 12px for cards, row lists, alerts and Időpont cards, and 16px for an opened inline form or confirmation panel nested inside a card. Avatars and Résztvevő chips are fully round. Borders are 1px, Hairline on containers and Firm Hairline on controls.

## Components

### Buttons
Quiet, compact, confident: one primary per section.
- **Shape:** 8px radius, 14px medium text (primary is semibold), icon 16px with an 8px gap.
- **Primary:** solid Signal Indigo with On Accent text, 40px tall, 16px side padding, whisper shadow; hover deepens the indigo.
- **Secondary:** white surface, Firm Hairline border, foreground text, 36px tall; hover fills Subtle Zinc.
- **Danger secondary:** like secondary with red text; hover turns the border and fill to the danger line and wash. It opens a confirmation step.
- **Danger:** solid red with white text, the final confirmed destructive action.
- **Focus / disabled:** a 2px indigo outline at 2px offset on every interactive element; disabled at 50% opacity with a not-allowed cursor.

### Toggles and chips
- **Style:** 36px, 8px radius, secondary styling when off.
- **Pressed:** Indigo Wash fill, Indigo Ink text, a tinted indigo border, and a trailing Lucide Check. Used for switching Kiegészítők on and off.

### Badges
- **Style:** 12px semibold on a soft wash with matching ink, 6px radius, 2px 8px padding, optional 14px icon.
- **Tones:** accent (Egyeztetés), success (Véglegesítve, Végleges időpont), danger (Elmaradt), neutral (Lezajlott), warning.

### Cards / Containers
- **Corner Style:** 12px.
- **Background:** Paper White on the Zinc Ground.
- **Shadow Strategy:** none; Hairline border (see Elevation).
- **Internal Padding:** 16px, 20px from sm for Kiegészítő panels.

### Alerts
A 12px-radius box with a 1px tonal border, soft wash, ink text, 16px padding and a leading 16px Lucide icon. Warning for a refused action; danger for an Elmaradt Esemény.

### Inputs / Fields
- **Style:** white surface, Firm Hairline border, 8px radius, 40px tall (36px compact inside Kiegészítő panels), 12px side padding, whisper shadow, muted placeholder.
- **Hover:** border darkens toward muted.
- **Focus:** border turns indigo with a 3px indigo ring at 20% opacity.

### Navigation
- **Sidebar link:** 32px, 6px radius, 14px medium, 16px icon. Muted at rest; hover fills Subtle Zinc; current is a white surface with a hairline ring and whisper shadow.
- **Top bar link:** 36px; current is a Subtle Zinc fill.
- **Back link:** a muted 14px link with a leading chevron ("← Csoport"), darkening on hover.

### Disclosures
A `<details>` whose summary is a muted inline-flex row with a 16px Lucide ChevronRight that rotates 90° (150ms) when open. The opened content is a 16px-radius bordered panel.

### Row lists
Csoportok and Események are one bordered 12px container with hairline dividers. Each row is 12px/16px padded with a leading tile or badge, a truncating title and muted meta, and a muted trailing chevron that nudges 2px right on hover while the row fills Subtle Zinc.

### Időpont card (signature)
The Esemény page's primary action. A 12px bordered card: a 40px Helyezés tile (Indigo Wash for first place, Subtle Zinc otherwise), the time in semibold, then the igen/talán/nem counts with 8px coloured dots. Its footer is a Subtle Zinc band with "A válaszod: …" and the **segmented answer control**: a 6px-radius group on the ground with three 32px segments (Lucide Check, CircleQuestionMark, X). The chosen segment fills with its solid semantic colour and white text; the others stay muted. A confirmed Időpont gets a green line frame and a "Végleges időpont" badge; unconfirmed ones dim to 60% once the Esemény is final.

### Ráérés heatmap (signature)
A seven-column month grid of square 6px-radius day cells shaded heat-0 to heat-4 by the share of Tags szabad, with the day number small and the free count semibold and tabular. Months page with secondary chevron buttons; a five-swatch legend reads "senki … mindenki".

## Do's and Don'ts

### Do:
- **Do** apply colour only through the tokens (surface, line, muted, accent, success-soft…), so dark mode works without `dark:` variants.
- **Do** keep indigo as the single accent: primary actions, pressed toggles, links, focus.
- **Do** reserve green, amber and red for igen/talán/nem and for states.
- **Do** write all UI copy in Hungarian using the GLOSSARY.md terms exactly (Esemény, Időpont, Kiegészítő, Ráérés, Szervező…).
- **Do** use Lucide icons at 16px in controls and 14px in badges and meta, hidden from assistive tech with `aria-hidden`.
- **Do** build disclosure toggles from the shared summary style plus `SummaryChevron` inside a `group` `<details>`.
- **Do** let inputs in stacked forms grow only from sm (`sm:flex-1`).
- **Do** set counts, money and times in tabular numerals.

### Don't:
- **Don't** use raw palette classes (`bg-zinc-100`, `text-indigo-600`) or `dark:` variants.
- **Don't** use emoji or text glyphs (✓, ★, →) as icons; use the Lucide equivalent.
- **Don't** put `flex-1` on an input in a column (stacked) form; it collapses the field on phones.
- **Don't** add a second accent colour, or use the semantic colours decoratively.
- **Don't** separate cards with shadows; use the hairline, and keep the raised shadow for genuinely floating surfaces.
- **Don't** add uppercase, letter-spaced eyebrow labels above headings.

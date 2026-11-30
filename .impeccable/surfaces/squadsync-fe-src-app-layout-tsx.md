---
version: 1
slug: "squadsync-fe-src-app-layout-tsx"
primary_target: "squadsync-fe/src/app/layout.tsx"
related_targets: []
---

# App-wide style and shell

Scope: the whole authenticated web app (Csoportok, Csoport, Esemény with Kiegészítők, Ráérés, Fiók, home, invites, error pages). Visitor mode: Operate.

Audience and job: the squad answering quickly on a phone from Discord links, and organising in depth on desktop (see PRODUCT.md). Constraints: same features, flows and copy. A shared app shell is added. Light and dark both follow the system. WCAG 2.2 AA.

Craft bar: Linear (precision), Cal.com (scheduling states), Splitwise (money legibility), Partiful (friend-event warmth, in copy only).

## Direction contract

THESIS: The category standard, executed impeccably: a calm, precise, neutral app where the squad's plans read at a glance. It refuses themed costume; the copy carries the personality.

OWN-WORLD: Zinc-tinted neutrals (white content on a faint zinc ground, a zinc-50 sidebar), one indigo accent (#4F46E5 light, #818CF8 dark) for primary actions, selection and focus. Semantic igen (green), talán (amber) and nem (red) only where they carry answers and states. Inter at a tight 1.125 scale with tabular numerals. 8–10px radii, hairline borders, a soft offset shadow only on raised surfaces. Lucide icons at a 1.75 stroke.

STORY: The visitor lands from a Discord link, sees where they are (the shell), what state the Esemény is in, and what's waiting on them, then answers with one tap. On desktop they organise Kiegészítők with room to work.

FIRST VIEWPORT: Desktop: a 240px left sidebar (Squad Sync, Csoportok, Ráérés, Fiók, then a "Csoportjaid" list, with the user and Kilépés at the bottom). On the Esemény page: breadcrumb, a 28px title, a state badge plus Szervező and Helyszín meta, then Időpontok as bordered rows with the Helyezés, the counts and an Igen/Talán/Nem segmented control (the primary action) in the main column, and a right column for Résztvevők, Helyszín and Szervező controls. Mobile: a top bar with the brand and three nav links, then a single column.

FORM: canon (the standing exit, chosen by the user after two re-rolls); seed:a5e4e71240a35332

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance

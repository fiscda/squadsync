# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

A small, recurring group of real friends: the owner's one or two squads, all Hungarian speakers who already live in Discord together. Everyone is a Felhasználó who logs in with Discord. Within a Csoport, one person acts as Szervező for each Esemény. Other people answer Időpontok, tell the group when they're free (Ráérés) and claim their share of what the gathering needs. Vendégs join single Események through an Esemény-meghívó.

Their job is to agree on a time without a 200-message group chat, commit to it, and then sort out the practical side: who drives, who sleeps where, who brings what, what to eat, and who owes whom.

Devices are genuinely mixed. Quick answers (a Visszajelzés, an Autóválasz, a Vállalás) usually happen on a phone after tapping a Discord link. Heavier planning (setting up Kiegészítők, Szállás layouts, Kiadások and Elszámolás) often happens on a desktop.

## Product Purpose

Squad Sync helps a friend group find a time to meet, play or travel together, commit to it, and organise what the gathering needs. Success means Események actually happen: an Időpont gets Véglegesítve, Résztvevők know the plan, nobody is left without a seat or a bed, and the money gets settled afterwards without awkward reminders.

It is a personal tool for a handful of known people. Growing it into a product is only a "maybe later". It is not designed for scale, multi-tenancy or abuse resistance.

## Positioning

It is Discord-native and covers the whole life of a gathering. A scheduling poll stops once a time is picked. Squad Sync carries the same Esemény from Egyeztetés through Véglegesítve to Lezajlott and Elszámolva, with the Kiegészítők (Költségek, Autók, Szállás, Felszerelés, Kaja, Lejátszási lista) attached to it. Ráérés is shared across all of a Felhasználó's Csoports. It is built in Hungarian for this specific group, not localised from a generic tool.

## Operating Context

- **Discord comes first; the web adds depth.** Most people should be able to live in Discord: the bot posts in the Csoport's Csatorna (or by DM), takes Visszajelzések and Autóválaszok through buttons, sends Emlékeztetők and Kiegészítő-értesítések, and creates Események via `/esemeny`. The web app is for detail the bot can't hold, such as the Ráérés heatmap, Kiegészítő panels, Szállás layouts, Kiadások and Elszámolás, and Csoport administration. Web pages are usually reached from a link the bot posted.
- **Typical gatherings** are in-person evenings out (dinners, bars, board-game nights) and multi-day trips or weekends away. Trips are where Szállás, Autók, Költségek and Felszerelés matter most. Pure online gaming sessions are not the main case.
- **Integrations:** Google Calendar sync into a dedicated calendar (ADR-0005), and one Spotify owner account for Lejátszási listák (ADR-0006). Times are in Europe/Budapest, and money is in whole HUF.

## Capabilities and Constraints

- Domain language is Hungarian and fixed in `GLOSSARY.md`. UI text uses those terms exactly, and the glossary's _Avoid_ lists apply to copy too. All UI text is in Hungarian.
- Stack: Next.js 16 frontend (`squadsync-fe/`, the only public surface, Better Auth Discord login), with a Go backend and bot (`squadsync-be/`) on localhost. They share SQLite and run on one EC2 behind Caddy (ADR-0003, ADR-0004).
- Every v1 feature is built: core scheduling plus every Kiegészítő, Google Calendar sync and the Spotify playlist. Only deployment and the owner's checklist remain.
- The current web UI is functional scaffolding: the default Next.js theme, Geist, zinc neutrals and shared Tailwind class strings in `src/lib/ui.ts`. It is not an established visual identity yet.

## Brand Commitments

- Name: **Squad Sync**.
- Visual direction (chosen 2026-11-29, after three rounds of distinctive worlds): the category standard, played straight and executed impeccably. Squad Sync should sit alongside Linear, Cal.com, Splitwise and Partiful at their level of craft. Personality lives in the copy and in small precise details, not in a themed visual world. Don't propose a themed world again unless asked.
- Voice: playful Hungarian tegezés. Banter, personality and in-jokes are welcome because it's only for the squad. Clarity still wins over jokes on anything about money, times or commitments.

## Evidence on Hand

- There are no logos, brand assets, imagery, testimonials or usage metrics. `squadsync-fe/public/` holds only the Next.js starter SVGs. Don't fabricate any of them.
- The real content is the domain itself: `GLOSSARY.md`, the ADRs in `docs/adr/`, and the existing Hungarian UI copy.

## Product Principles

1. **Discord is home; the web is the workshop.** Never make someone open the web for something a bot button could do. When they do arrive from a link, take them straight to the thing they came for.
2. **Get to a Véglegesítve Időpont.** The core loop (Időpontok, Visszajelzés, Helyezés, confirmation) must stay the fastest, clearest path. Kiegészítők must never get in its way.
3. **Fast on a phone, roomy on a desktop.** Answering takes seconds on mobile. Organising has the space it needs on a big screen.
4. **Fun, never fuzzy.** The tone is playful, but state, money, times and who-owes-whom are always unambiguous.
5. **Built for these friends, not for scale.** Prefer the simplest thing that works for a handful of known people.

## Accessibility & Inclusion

No specific needs are known in the group. WCAG 2.2 AA is the baseline.

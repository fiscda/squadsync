# squadsync

Squad Sync is a Hungarian-language web app and Discord bot that helps a small friend group find a time to meet and organise the gathering. Read `GLOSSARY.md` for the domain language and `docs/adr/` for the architecture decisions.

- `squadsync-fe/`: Next.js. It's the only public surface, and it handles Discord login through Better Auth.
- `squadsync-be/`: Go. It holds the domain logic and an internal HTTP API that listens on `127.0.0.1` only.
- Both use one SQLite file in WAL mode. Better Auth owns the `user`, `session`, `account` and `verification` tables. Go owns every other table and never touches Better Auth's.

## Prerequisites

- **Go:** `go.mod` asks for Go 1.26.4. With an older local Go, `GOTOOLCHAIN=auto` (the default) downloads it automatically.
- **Bun 1.3.9.** Always use `bun` for the frontend, never npm, yarn or pnpm.
- **Node.js 24** (22.13 or later also works). Next.js runs on Node, and Better Auth uses Node's built-in `node:sqlite`, so there's no native module to build.
- **make** and **openssl** (or any other way to generate random secrets).

## Setup

### 1. Create a Discord application for login

Every developer uses their own test application.

1. Open the [Discord Developer Portal](https://discord.com/developers/applications) and click **New Application**. Any name works, for example "Squad Sync (dev)".
2. Open **OAuth2** in the sidebar.
3. Copy the **Client ID**. Then click **Reset Secret** and copy the **Client Secret**.
4. Under **Redirects**, add both of these and save:
   - `http://localhost:3000/api/auth/callback/discord` (web login, Better Auth)
   - `http://localhost:3000/fiok/discord/callback` (linking a further Discord account on `/fiok`)
   - In production, add the same two paths on `https://<your domain>` too. Both are built from `BETTER_AUTH_URL`.

Login asks only for the `identify` and `email` scopes; linking asks only for `identify`. Discord accounts registered with only a phone number have no email, so they get a placeholder address on the reserved `.invalid` domain. The app never sends email.

### 1b. Add the bot (optional)

Go runs without the bot when `DISCORD_BOT_TOKEN` is empty, so you can skip this until you work on Discord features.

The bot connects in the background. If Discord can't be reached when Go starts (an outage, no network, a wrong token), Go logs the error and keeps retrying with backoff, from 5 seconds up to every 5 minutes, while the internal API keeps working. Once connected, it reconnects by itself.

1. In the same application, open **Bot** in the sidebar. Click **Reset Token** and copy the token into `DISCORD_BOT_TOKEN`.
   - No privileged gateway intents are needed: leave **Presence**, **Server Members** and **Message Content** off.
   - Optionally, turn off **Public Bot** so only you can add it to servers.
2. Open **OAuth2** → **OAuth2 URL Generator**. Tick the scopes `bot` and `applications.commands`, then the bot permissions **View Channels**, **Send Messages**, **Embed Links** and **Read Message History**. Open the generated URL and add the bot to your test server. The invite URL has this shape:
   `https://discord.com/oauth2/authorize?client_id=<CLIENT_ID>&scope=bot+applications.commands&permissions=84992`
3. For instant slash-command updates, set `DISCORD_DEV_GUILD_ID` to your test server's id: in Discord, turn on **User Settings** → **Advanced** → **Developer Mode**, right-click the server icon and click **Copy Server ID**. Without it, commands are registered globally.

In a channel of that server, an Admin of a Csoport runs `/csatorna` and picks the Csoport to link the channel to it. The Csoport page on the web shows the linked channel, and Admins can unlink it there.

Any Tag runs `/esemeny`, picks a Csoport and fills in the modal to propose an Esemény. Each line of its Időpontok field is `12.05 20:00`, `12.05 20:00-23:00`, `12.05-12.07` or `12.05 18:00-12.07 14:00` (month.day, Budapest time, up to 5 lines).

### 1c. Create a Google OAuth client for Calendar sync (optional)

Without `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`, Google Calendar sync is off and `/fiok` says it isn't set up. Login never uses Google. See ADR-0005 for why the app is published but not verified.

1. Open the [Google Cloud Console](https://console.cloud.google.com/), click the project picker at the top, then **New Project**. Name it (for example "Squad Sync") and click **Create**, then select it.
2. **APIs & Services** → **Library**: search for **Google Calendar API**, open it and click **Enable**.
3. **APIs & Services** → **OAuth consent screen** (in newer consoles: **Google Auth Platform** → **Branding** / **Audience** / **Data Access**):
   - Click **Get started** (or **Configure consent screen**). Fill in the app name ("Squad Sync"), a support email and a developer contact email.
   - **Audience** (User type): **External**.
   - **Data Access** (Scopes): **Add or remove scopes**, filter for `calendar.app.created`, tick `https://www.googleapis.com/auth/calendar.app.created` ("Make secondary Google calendars, and see, create, change, and delete events on them") and click **Update**, then **Save**. Add no other scopes.
   - **Audience** → **Publishing status**: click **Publish app** and confirm, so the status is **In production**. Don't submit it for verification. In Testing mode, refresh tokens expire after 7 days.
4. **APIs & Services** → **Credentials** (or **Google Auth Platform** → **Clients**) → **Create credentials** → **OAuth client ID**:
   - Application type: **Web application**.
   - **Authorized redirect URIs**: add `http://localhost:3000/fiok/google/callback` (in production, `<BETTER_AUTH_URL>/fiok/google/callback`). No JavaScript origins are needed.
   - Click **Create** and copy the **Client ID** into `GOOGLE_CLIENT_ID` and the **Client secret** into `GOOGLE_CLIENT_SECRET`.

When connecting, everyone sees Google's "Google hasn't verified this app" warning once: click **Advanced** → **Go to Squad Sync (unsafe)**. The unverified app allows 100 users over its lifetime.

### 1d. Authorize the Spotify owner account for Lejátszási lista (optional)

Every Lejátszási lista is a public playlist on **one** owner account (ADR-0006). Without `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET` and `SPOTIFY_REFRESH_TOKEN`, the Kiegészítő can still be switched on but says "A Spotify nincs beállítva", and no songs can be added.

The owner account needs **Spotify Premium**: development-mode apps stop working when the owner's Premium lapses.

1. Open the [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) and log in with the owner account. Accept the developer terms if asked.
2. Click **Create app**:
   - **App name**: "Squad Sync"; **App description**: anything.
   - **Redirect URIs**: add exactly `http://127.0.0.1:8888/callback` and click **Add**. Spotify refuses `localhost`; a loopback IP literal over plain HTTP is allowed.
   - **Which API/SDKs are you planning to use?**: tick **Web API**.
   - Tick the terms checkbox and click **Save**.
3. Open the app → **Settings** → **Basic Information**. Copy the **Client ID** into `SPOTIFY_CLIENT_ID`, click **View client secret** and copy it into `SPOTIFY_CLIENT_SECRET`.
4. Only if you authorize with a different Spotify account than the one that created the app: **Settings** → **User Management**, add that account's name and email (development mode allows 5 users).
5. With both values in `.env`, run:

   ```sh
   make spotify-auth
   ```

   It prints Spotify's consent URL (scopes `playlist-modify-public playlist-modify-private`) and listens on `http://127.0.0.1:8888/callback`. Open the URL in a browser logged in as the owner, click **Agree**, and the terminal prints `SPOTIFY_REFRESH_TOKEN=…`. Put that line in `.env` and restart `make dev`. This is a one-time step; run it again only if the owner revokes the app's access (Spotify account → **Manage apps**).

### 2. Configure the environment

```sh
cp .env.example .env
```

Fill in `.env`:

| Variable | What to put there |
| --- | --- |
| `DATABASE_PATH` | The SQLite file both servers share. The default is `./data/squadsync.db`. |
| `INTERNAL_API_SECRET` | The output of `openssl rand -hex 32`. Next.js sends it to Go on every call. |
| `BACKEND_PORT` | The port Go listens on, on `127.0.0.1`. The default is `8081`. |
| `BETTER_AUTH_SECRET` | The output of `openssl rand -base64 32`. |
| `BETTER_AUTH_URL` | `http://localhost:3000` |
| `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET` | The values from step 1. Go uses them too, to exchange the code when a Felhasználó links a further Discord account. |
| `DISCORD_BOT_TOKEN`, `DISCORD_DEV_GUILD_ID` | Optional: the values from step 1b. |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Optional: the values from step 1c. Next.js builds Google's consent URL with the id; Go exchanges the code and calls the Calendar API with both. |
| `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET`, `SPOTIFY_REFRESH_TOKEN` | Optional: the values from step 1d. Only Go uses them. |

The Makefile exports everything in `.env` to both servers, so there's no separate `.env` inside `squadsync-fe/` or `squadsync-be/`.

### 3. Install, migrate and run

```sh
make install   # frontend dependencies
make dev       # migrates, then starts Go and Next.js; Ctrl+C stops both
```

Open http://localhost:3000 and click **Belépés Discorddal**.

## Migrations

Each side migrates only its own tables in the shared SQLite file. `make dev` runs both migrations first. To run them on their own:

```sh
make migrate       # both
make migrate-be    # Go: embedded SQL files in squadsync-be/internal/store/migrations/
make migrate-fe    # Better Auth CLI: bun run auth:migrate (in squadsync-fe/)
```

- **Go:** the server also migrates on every start. Applied versions are recorded in `schema_migrations`. To add a migration:
  - Name the file `YYYYMMDDHHMM_description.sql`, using the current UTC time (`date -u +%Y%m%d%H%M`). Timestamps keep parallel branches from picking the same number.
  - Two files with the same version make the migration fail.
  - Never edit or rename a file once it has been applied anywhere. A version recorded under a different file name makes the migration fail.
  - Each file runs in one transaction with foreign keys enforced. SQLite can't turn them off inside a transaction, so a migration that rebuilds a table (create new, copy, drop old, rename) must start with `PRAGMA defer_foreign_keys = ON;`. The checks then run at commit.
- **Better Auth:** the CLI reads `squadsync-fe/src/lib/auth.ts` and adds missing tables and columns.

## Checks

```sh
make test   # cd squadsync-be && go test ./...; cd squadsync-fe && bun test
make lint   # cd squadsync-fe && bun run lint && bunx tsc --noEmit
```

`bunx tsc --noEmit` needs Next.js's generated route types (`LayoutProps` and others). `next dev` and `next build` create them, and `make lint` runs `next typegen` first.

## How the pieces talk

1. The browser talks only to Next.js. Every call to Go happens on the server, in a server component, server action or route handler, through `squadsync-fe/src/lib/backend.ts`.
2. Each call to Go sends two headers:
   - `X-Internal-Secret`: the shared secret. Go answers `401` without it.
   - `X-Felhasznalo-Id`: Better Auth's `user.id`, which is also the Felhasználó id.
3. **First login.** When Better Auth creates the Discord account of a new user, a database hook (`squadsync-fe/src/lib/auth.ts`) calls `POST /felhasznalo/first-login` with the Discord user id. Go creates the Felhasználó and records the main Discord account. The call is idempotent.
   - If that call failed (for example, Go was down), it's repeated by `ensureFelhasznalo` (`squadsync-fe/src/lib/felhasznalo.ts`). This runs in the `/login/complete` route handler, where Better Auth redirects after every login. If the Felhasználó is still missing, the page offers a retry button, which calls a server action.
   - Rendering never mutates. Pages only read, through `getCurrentFelhasznalo`.
4. **Linking.** Better Auth's own account linking is turned off. Linking more Discord accounts belongs to Go (ADR-0002):
   - On `/fiok`, the "Másik Discord fiók kapcsolása" button posts to `/fiok/discord/kapcsolas`. That route stores a random `state` in an httpOnly cookie bound to the Felhasználó, and sends the browser to Discord (scope `identify`, `prompt=consent`, so you can switch to the other account with "Not you?").
   - Discord redirects to `/fiok/discord/callback`. The route checks the state, then forwards the code to `POST /felhasznalo/discord-account`. Go exchanges the code with Discord (`gateway.DiscordOAuth`), using the redirect URI it builds from its own `BETTER_AUTH_URL`, and records the link. Without the Discord credentials or `BETTER_AUTH_URL`, Go answers 503 and `/fiok` says linking isn't available.
   - An account of a Felhasználó with a Tag or any other data is refused ("Ez a fiók már használatban van."). One whose Felhasználó has nothing else (they only logged in once) is moved over, that empty Felhasználó is removed, and Next.js ends its Better Auth sessions.
   - Extra accounts can be unlinked on `/fiok`; the main one can't.
5. **Web login with a linked account is refused.** Better Auth's `user.validateUserInfo` (`squadsync-fe/src/lib/web-login-guard.ts`) asks Go's secret-only `GET /discord-account/{discordId}/web-login`. It runs before Better Auth creates a user and before it creates the session of an existing one, so a linked account gets neither. The refusal ("Ez a fiók X-hez van kapcsolva, lépj be azzal.") is shown on the home page. The redirect URL carries only the Discord id signed with `BETTER_AUTH_SECRET`; the home page verifies it and asks Go for the message again, so no text from the URL is ever shown.
6. **DMs** to a Felhasználó go to every linked Discord account, on purpose (ADR-0002). Every DM goes through `squadsync-be/internal/app/dm.go`, which fans out to all of them.
7. **Google Calendar** (ADR-0005), on `/fiok`:
   - "Google Naptár összekapcsolása" posts to `/fiok/google/kapcsolas`, which stores a `state` cookie bound to the Felhasználó and sends the browser to Google (scope `calendar.app.created` only, `access_type=offline`, `prompt=consent`).
   - Google redirects to `/fiok/google/callback`. The route checks the state and forwards the code to `POST /felhasznalo/google-naptar`. Go exchanges it with the redirect URI it builds from its own `BETTER_AUTH_URL`, stores the refresh token in its `google_naptar` table, and schedules a sync of every Esemény the Felhasználó is a Résztvevő of. Without the Google credentials Go answers 503.
   - Syncing is a durable `gcal_sync` job per (Felhasználó, Esemény) (`squadsync-be/internal/app/google_naptar.go`). The first one creates the "Squad Sync" calendar. An event exists while the Esemény is Véglegesítve or Lezajlott and the Felhasználó is a Résztvevő. If Google refuses the token, `/fiok` says to connect again.
   - Disconnecting (`DELETE /felhasznalo/google-naptar`) forgets the token, deletes the "Squad Sync" calendar and then revokes the token (both best effort), so connecting again starts with a fresh calendar. Connecting again after a broken connection keeps the calendar and rewrites every event (recreating the calendar if it was deleted).
   - Google must grant `calendar.app.created`; if the person unticks it on the consent page, Go refuses with code `google_scope_missing`.
8. **Lejátszási lista** (ADR-0006, `squadsync-be/internal/app/lejatszasi_lista.go`):
   - Switching it on (or copying an Esemény that has it) schedules a durable `lejatszasi_lista_letrehozas` job, unless a playlist is stored or being created. It creates a public "<cím> – Squad Sync" playlist on the owner account (`POST /me/playlists`). The playlist is never deleted.
   - Résztvevők add songs (Dalok) from Véglegesítve on, by pasting a Spotify track link (`open.spotify.com/track/…`; `spotify.link` short links aren't resolved) or URI on the Esemény page or with `/zene link:<link> [esemeny:<Esemény>]` in Discord. A track is on a list at most once. Each Dal is added on Spotify by a durable `dal_hozzaadas` job (`POST /playlists/{id}/items`); one added while the playlist is still being created waits for it, and one whose job gave up is retried on the next add or switch-on. Its name and artists come from `GET /tracks/{id}`.
   - Its adder or the Szervező removes a Dal; a durable `dal_torles` job takes it off the playlist (`DELETE /playlists/{id}/items`).

## Go backend layout

| Package | Contents |
| --- | --- |
| `cmd/squadsync` | `main`. It reads the environment, migrates and serves. `squadsync migrate` only migrates; `squadsync spotify-auth` runs the one-time Spotify owner authorization. |
| `internal/app` | **The application core.** Every use case is a method on `app.App`, which is the test seam. Generic errors live in `app.go`; area-specific errors live in that area's file. |
| `internal/domain` | Plain domain types (`Felhasznalo`, `DiscordAccount`). |
| `internal/store` | SQLite: open (WAL, busy timeout, `BEGIN IMMEDIATE`), embedded migrations (`migrations/`) and queries. Use `Store.InTx` for transactions. |
| `internal/httpapi` | The thin internal HTTP API. A global middleware checks the secret, and `withFelhasznalo` requires the Felhasználó id on routes that act for one. Each area registers its routes in its own file with `register<Area>(mux)`. |
| `internal/bot` | The Discord bot: a thin adapter like `httpapi`. Its `Router` resolves every interaction to a Felhasználó, then routes slash commands by name and buttons and modals by custom-id prefix (`name:arg:arg`). Handlers that may exceed Discord's 3-second limit return a deferred reply. See the package comment for how to add a handler. `bot.Messenger` is the real `gateway.DiscordMessenger`. |
| `internal/gateway` | Outbound interfaces: Discord messaging, Discord OAuth (for linking, with the real `DiscordOAuthClient`), Google Calendar and Spotify. |
| `internal/gateway/gatewayfake` | Recording fakes of the gateways, for tests. |
| `internal/clock` | The `Clock` interface, `clock.System` and the controllable `clock.Fake`. |
| `internal/apptest` | The test harness. `apptest.New(t)` gives an `App` on a temporary SQLite file with the real migrations, a fake clock and the recording fakes. |

Core tests live next to the use cases (for example `internal/app/felhasznalo_test.go`), in package `app_test`, and use `apptest.New(t)`.

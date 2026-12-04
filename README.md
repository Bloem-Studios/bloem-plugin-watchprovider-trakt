# Trakt watch-provider plugin

Syncs each profile on a media server with its own [Trakt](https://trakt.tv) account: watch
history, resume points, favorites, the watchlist, ratings and dropped shows, both ways, plus live
scrobbling. It runs on any server whose plugin host speaks the `watch_sync_provider.v1`
contract, such as Bloem Server.

This is a maintained port of the archived
[Silo-Server/silo-plugin-watchprovider-trakt](https://github.com/Silo-Server/silo-plugin-watchprovider-trakt)
plugin (v0.2.0). Silo dropped Trakt support on 2026-10-16. Built releases are published in the
[bloem-plugins](https://github.com/Bloem-Studios/bloem-plugins) catalog.

## Set it up

Setup has four parts: a Trakt API app, the plugin on your server, the app's client ID in the
plugin settings, and one sign-in per profile. Menu names below are Bloem Server's; other hosts
name them differently.

### 1. Create a Trakt API app

The app is free. Trakt asks for no VIP plan, only a verified GitHub account connected to your
Trakt account.

1. Sign in to Trakt and open the [developer portal](https://developer.trakt.tv/apps).
   Connect a GitHub account first if Trakt asks for one.
2. Create a new app and fill in the form:
   - **Name:** any name your users will recognize. Trakt shows it when they approve the
     sign-in.
   - **Description:** optional for a Development app. Trakt reads it if you later request
     Production access.
   - **Redirect URI:** required by the form, but the plugin signs in with a device code and
     never uses it. Enter an `https://` address you control, such as your server's, or
     `urn:ietf:wg:oauth:2.0:oob`. Trakt marks the second one as insecure but saves it.
   - **JavaScript (CORS) origins:** leave empty. The plugin calls Trakt from the server, not
     from a browser.
   - **Permissions,** if the form offers them: tick `/scrobble`, because the plugin reports
     live playback through Trakt's scrobble endpoints. It does not use `/checkin`.
3. Save the app and copy its **Client ID**. Copy the **Client secret** too if Trakt shows one.
   Trakt no longer issues secrets to new apps, and the plugin works without one.

**Development or Production.** A new app is a Development app: only you and up to 16 Trakt
users you invite on the app's page can sign in with it. Trakt refuses everyone else when they
try to approve the code. To let anyone sign in, request Production access on the app's page.
Trakt reviews the request and asks for a description, a link to your app, a privacy policy and
a notice that Trakt does not endorse your app. If you switch to a different app, enter its client
ID in the plugin settings (part 3 below). Every connected profile then has to connect again,
because Trakt ties each sign-in to the app that issued it.

### 2. Install the plugin

1. Add the catalog to your server if it isn't listed yet. In Bloem Server, open
   **Admin → Plugins**, select **Add repository**, and enter
   `https://raw.githubusercontent.com/Bloem-Studios/bloem-plugins/main/manifest.json` as the
   repository URL.
2. On the **Catalog** tab, find **Trakt** and select **Install**.

The plugin runs on Linux (amd64, arm64) and macOS (arm64). Until it has a client ID, the server
lists it as needing setup, and profiles cannot connect.

### 3. Enter the Trakt app

1. Open the plugin's settings: **Admin → Plugins → Installed → Trakt**, or **Configure** next
   to Trakt under the admin settings' **Watch providers**.
2. Under **Trakt API app**, enter the **Client ID**. Enter the **Client secret** only if Trakt
   issued one, and leave it blank otherwise.
3. Select **Save Trakt app**.

Every profile on the server signs in through this one app.

### 4. Connect each profile

Each profile connects its own Trakt account:

1. Open **Settings → Watch Providers** and select **Connect** next to Trakt.
2. Copy the code the server shows, open [trakt.tv/activate](https://trakt.tv/activate), enter
   the code and approve the app.
3. Back on the server, select **I've entered it**.

The profile shows **Connected**, and the first sync reads the whole Trakt account. After that
the server syncs on its own schedule; **Sync now** starts one at once. The toggles on the same
page choose what syncs: watched history, paused progress, favorites, the watchlist, ratings,
dropped shows and live scrobbling.

### When something goes wrong

- **"Server setup required" or "Needs setup":** the plugin has no client ID yet. Do step 3.
- **Trakt refuses the approval:** the app is a Development app and this Trakt user isn't
  invited. Invite them on the app's page, or request Production access.
- **A title doesn't reach the watchlist:** the Trakt list is full. A free account's watchlist
  holds 500 items. The plugin adds what fits, refuses the rest one title at a time, and the
  sync carries on.
- **"Reconnect Trakt":** Trakt no longer accepts the saved sign-in. Disconnect and connect the
  profile again.

## What differs from the Silo plugin

- **Plugin ID `bloem.watchprovider.trakt`.** The plugin no longer claims Silo's
  `silo.watchprovider.trakt`, so it has its own ID. Each installation stores its
  connections under its own provider key, and every profile signs in fresh. Upstream's
  "Upgrading from Silo's built-in Trakt provider" section below does not apply.
- **Needs a Trakt API app.** Before profiles can connect, an administrator enters a Trakt API
  app's client ID in the plugin settings, plus its client secret if Trakt issued one (new apps
  get none). Until then the plugin is installed but not
  ready, and profiles cannot sign in. Creating the app is free: Trakt's API use policy needs no
  VIP, only a verified GitHub account connected in its developer portal.
- **Full lists don't fail the sync.** A free Trakt account holds a limited number of
  items in a list (500 in the watchlist). When a list is full, the plugin adds what still
  fits and reports the rest on each title, and the sync carries on.
- Trakt sees the plugin as `bloem-plugin-watchprovider-trakt/<version>`.

Sync behavior is unchanged; see [NOTICE](NOTICE) for every change.

## Development

```bash
make verify          # gofmt, race tests, vet, manifest check
make release         # three catalog binaries, manifests, archives, catalog-entry.json
make release-check   # CATALOG=<bloem-plugins manifest.json> also checks the catalog entry
make source-archive  # the source tarball every release carries
```

## Credits

This plugin was written by the Silo-Server project and its contributors (Quick104). All credit
for its design and implementation goes to them; see [NOTICE](NOTICE).

## License

AGPL-3.0-only. The upstream [LICENSE](LICENSE) is kept byte for byte.

---

The upstream README follows unchanged.

# Trakt watch-provider plugin for Silo

Syncs Silo profiles with their [Trakt](https://trakt.tv) accounts through Silo's `watch_sync_provider.v1` plugin contract. It replaces the Trakt provider that was built into the Silo server, with the same behavior and the same stored identifiers, so existing connections carry over.

Version 0.2.0 needs a Silo server whose plugin host supports `silo-plugin-sdk` v0.21, the release that added dropped shows to the contract. An older server ignores the plugin's dropped-show support and syncs everything else.

## Capabilities

- Signs each profile in with Trakt's device code: Silo shows a code, and the profile owner enters it at trakt.tv/activate.
- Imports watched movies and episodes with their play counts and last watch times.
- Imports resume progress for movies and episodes.
- Imports favorites, the watchlist, and movie and show ratings as complete lists, so a title removed on Trakt is removed in Silo.
- Exports completed plays. Trakt stores every play it receives, repeats included, so before writing a batch the plugin reads the Trakt history around those plays and skips any play Trakt already has in the same minute.
- Exports unwatched titles. Trakt removes history by title, so this clears every play of the title.
- Adds and removes favorites and watchlist entries, and sets and clears movie and show ratings. Trakt uses the same 1–10 rating scale as the plugin contract.
- Syncs dropped shows both ways. Dropping a show on Trakt hides it from Up Next, progress, and the calendar without touching its history, and Trakt undrops a show on its own when it is watched again. The plugin imports Trakt's dropped shows as a complete list, and drops and undrops shows on Trakt in batches. Dropping a show that is already dropped, or undropping one that is not, succeeds without a change. Trakt's dropped list leaves out drops that apps make, Silo's included, so Silo keeps a drop it sent rather than reading the omission as an undrop.
- Sends live playback start, pause, and stop events. Trakt records a play when a stop arrives at 80% progress or later.

### How the plugin reads Trakt

Every sync reads the full Trakt lists; Trakt has no change feed the plugin could resume from. Trakt pages its lists, and a list that changes while it is read can shift a row between pages. A list longer than one page is therefore read twice, and the read only counts when both passes match. A list that changes during a sync is read again up to three times; if it keeps changing, or it changes after the plugin has already returned part of it to Silo, that sync stops and the next one starts over.

The plugin keeps to Trakt's rate limits for each connection: one write per second, and paged reads paced to stay under 500 per five minutes. When Trakt asks it to wait ten seconds or less, the plugin waits and retries; a longer wait, or no stated wait (five minutes), pauses that profile's sync until then.

## Setup

1. Create an API app on the [Trakt developer portal](https://developer.trakt.tv/apps). Trakt requires a verified GitHub account to create one.
2. Trakt's form requires a redirect URI, but device sign-in never uses it. Enter an `https://` address you control, such as your Silo server's. `urn:ietf:wg:oauth:2.0:oob` also works: Trakt marks it as insecure but still saves it.
3. Install the plugin in Silo, open its settings, and enter the app's **Client ID**. Enter its **Client secret** only if Trakt issued one; since October 2026 Trakt treats the secret as deprecated, and newer apps may show it as not issued. Every profile on the server connects through this one app.
4. Each profile connects its own Trakt account from its watch-provider settings.

Until the client ID is set, every Trakt request fails with a message asking an administrator to configure the plugin. The plugin sends the client secret only when one is saved; when you switch to an app without one, select **Clear saved secret** in the plugin settings.

## Upgrading from Silo's built-in Trakt provider

Existing Trakt connections move to the plugin once you run a Silo server release that serves Trakt through it. That release registers the plugin under the built-in provider's key, keeps every profile's sign-in and sync records, and copies the client ID and secret saved for the built-in provider into the plugin's settings. Profiles do not need to reconnect.

The first sync reads each account in full, as every Trakt sync does. Plays and ratings Silo already imported are not imported twice, and plays Silo already sent are not sent again.

A connection whose refresh token Trakt issued before its 2026 sign-in migration fails with "reconnect Trakt" under the plugin, as it did under the built-in provider. Signing in again fixes it.

## Development

The plugin builds against `silo-plugin-sdk` v0.21.0.

```bash
make test
make build
./plugin manifest
```

`make build-all` produces static binaries for the platforms declared in `manifest.json`.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request. Changes to authentication, reconciliation, idempotency, or the watch-sync contract should start as an issue.

## License

AGPL-3.0-only.

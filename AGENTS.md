# Trakt watch-provider plugin

A public, maintained port of Silo's archived Trakt plugin
([Silo-Server/silo-plugin-watchprovider-trakt](https://github.com/Silo-Server/silo-plugin-watchprovider-trakt)
v0.2.0). Read [README.md](README.md) and [NOTICE](NOTICE) first.

- Keep plugin ID `bloem.watchprovider.trakt` and capability ID `trakt`. Bloem Server retires
  `silo.watchprovider.trakt` and binds it to Silo's archived repository with required signatures,
  so this build can never install under it. Connections are stored under the per-installation
  provider key `plugin:<installation id>:trakt`.
- One plain `watch_sync_provider.v1` capability with device-code sign-in and no host extensions.
  The Trakt API app (client ID and secret) is install-wide plugin configuration. Client IDs,
  secrets and tokens must not appear in schemas, logs, errors or fixtures outside synthetic tests.
- Keep upstream provider behavior unless a change is needed. Record every change in NOTICE. Keep the upstream LICENSE byte for byte and the upstream credit in README and NOTICE.
- The plugin talks to the server through the runtime host (gRPC), never the HTTP API. Silo's
  `/api/v1` is retired; never call or document it.
- Run `make verify`, `make release` and `make release-check` before publication, and publish
  through the bloem-plugins catalog only: never a hand-built manifest or archive. Every release
  attaches `make source-archive` output: the plugin contains Silo's AGPL-3.0 code, so each
  binary release carries its Corresponding Source next to the binaries.
- Publishing a release does not authorize installing or enabling it on production.
- This repository is public. Commits, issues and docs carry no private hostnames, addresses,
  client IDs or deployment details.

## Writing

Give human-facing prose a final readability pass. Lead with the outcome, use concrete plain
language and active voice, and cut filler, stock framing, repetition and promotional claims.
Never rewrite exact quotations, commands, logs, identifiers, API names or contractual language.

## Pull requests

Never create a pull request unless the developer explicitly asks.

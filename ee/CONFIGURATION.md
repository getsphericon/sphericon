# Configuration of the Enterprise Edition

Besides the core's variables ([`../docs/configuration.md`](../docs/configuration.md)), a program built with
the Edition reads these.

<!-- The list is written by envdoc from the `env` tags and the doc comments of wiring.Environment
(ee/wiring/settings.go): change the code and run `mise run generate:configdoc`, never edit it by hand. -->

<!--envdoc:begin-->

## Environment

Environment is every variable the Edition reads besides the core's.

 - `SPHERICON_LICENSE_KEY` - The Enterprise Edition license key (ADR 0014), a JWT signed with Ed25519. Empty runs the free
core. An expired key also runs the free core and logs a warning (ADR 0035); a malformed key or
one whose signature does not verify stops the start.
 - `SPHERICON_ANALYTICS_STORE_URL` - The address of the Analytics store (ADR 0347), such as `http://analytics-store:8090`. With the
`analytics_store` license feature, Segment previews and counts read their Event tests from it;
empty, or without the feature, Postgres answers them.
 - `SPHERICON_ANALYTICS_STORE_TOKEN` - The shared token the app sends the Analytics store, which must be the store's own
`SPHERICON_ANALYTICS_STORE_TOKEN`.

<!--envdoc:end-->

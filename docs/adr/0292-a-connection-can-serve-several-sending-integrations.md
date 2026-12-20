---
status: accepted
build: [2926]
terms: [Sending integration, Managed Connection]
---

# A Connection can serve several Sending integrations

> **Amended by [[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]:** the
> Provider limit and what the provider says about the account are the Connection's, shared by
> every Sending integration through it.

One account may send SMS from two numbers, send on another Channel and supply customer data.
Authorizing each use separately duplicates secrets and makes rotating them error-prone. A shared
authorization also means a single revocation can affect several uses, so the console shows them together.

## Account and use

- A Workspace may create multiple named Connections per Provider. Authorize once per Connection.
  A Connection may remain unused. Activate each use separately. Keep account credentials on the
  Connection and the sender, limits, reports and configuration on each Sending integration.
  This amends ADRs 0023 and 0074. Keep one Channel per Sending integration and at most one default
  per Workspace and Channel. An explicit send route still wins. Coordinate account and per-use limits
  across workers.
- Show authorization health separately from the health and availability of each use. Disabling the
  Connection suspends all uses while preserving which were individually disabled. Block deletion
  until dependencies have been removed or moved. Rotate credentials only for the same account.
  A different external account needs a new Connection.
- A Provider declares exclusive resources such as a bot with one webhook. Prevent a second binding
  across the Instance without disclosing the other Workspace. Otherwise a later save could redirect
  replies or consent changes to another Workspace.
- Operators can provision Managed Connections and restrict editing, disabling and deletion. The same
  catalog includes user-configured Connections. Keep usage attributable to the Connection and its
  management mode under the counting rule of ADR 0248. Keep domain verification in one flow,
  including the Provider's checks and DNS requirements alongside the app's own (ADRs 0010 and 0233).

## Catalog and access

One catalog presents available Providers, Event sources and supported external tools with their own
setup flows. Categories are filters. Each Provider supplies a manifest with stable ID, icon, description,
documentation, authentication choices, Capabilities, maturity, translations and JSON Schemas for
the Connection and each use. English is the fallback. The console owns the controls and standard
authorization, selection, mapping and review steps. Providers can supply dependent choices with
search and pagination. No provider-supplied executable UI runs in the console.

Choose one authentication method per Connection from the methods offered (API key, bearer, basic,
OAuth 2.0, provider-specific or none). The app encrypts credentials and supplies only those required
by a call. External secret stores are deferred. Keep one OAuth application per Provider per Instance.
The app owns redirect handling, state, PKCE, token storage, refresh coordination and reauthorization.
Adapters build authorization URLs, exchange codes, refresh and revoke tokens. Request incremental
permissions where supported and disclose fixed scopes otherwise.

Offer a read-only connection check. Surface account access, permissions, hook health and available
features separately. Record changes, diagnostics, imports and failures in activity and audit history.
Individual sends retain their existing history. Never log credentials, content or personal data.

Use this vocabulary across the console, API, SDK and MCP. Replace the old account configuration
model directly. This decision describes the target while existing implementations migrate.

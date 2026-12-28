---
status: accepted
---

# MCP surface: a projection of the external `/api`, not a second implementation

> **Amended by [[0412-an-organization-token-manages-workspaces-and-people-never-data]]:** an agent may be connected to an
> Organization, and then manages its Workspaces and people and reads none of their data.

> **Amended by [[0365-a-person-approves-what-an-agent-sends]]:** a send over `/mcp` also needs a
> person's Approval, each time or, for one address, in advance; `/mcp` leaves `Origin` unchecked and a
> missing scope a tool error, on purpose.

> **Amended by [[0270-the-customers-server-lifts-only-the-opt-outs-it-recorded]]:**
> an API token may lift an email opt-out that an API token recorded; the operation is not an MCP tool.

> **Amended by [[0182-an-operation-declares-its-effect-and-mcp-hints-follow-it]]:** every operation declares its effect (read, write, send, remove) in the contract; send-class is the `send` effect, and a tool's MCP hints follow the effect, not the HTTP method.

> **Amended by [[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]]:**
> Cancel of a sending Broadcast and Deactivate's `end` are authoring, not send-class: they only
> narrow reach.

> **Amended by [[0148-a-request-body-is-a-closed-object]]:**
> a request body is a closed object at every depth, so a property nested in a tool's argument
> that the contract does not declare is refused too.

> **Amended by [[0139-workspace-skills-and-inline-intents-on-an-instance-configured-model]]:**
> a Workspace's own Skills are served as MCP prompts beside the shipped ones; they are written only
> in the app.

> **Amended by [[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]:**
> the bulk CSV export of Contacts is in the app only; a Connection's `contacts:export` reaches the
> one-Contact export.

> **Amended by [[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]:**
> a Broadcast series' Publish and the cancelling of one of its occurrences are send-class.

> **Amended by [[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]]:**
> `webhooks:write` joins the setup scopes behind the third box; a write through a Connection
> without `mcp:send` starts nothing that sends; editing a Template in Transactional use and a Test
> send to another address are send-class over MCP; a field is untrusted by its origin; Schedule and
> Publish show every author since the last approval and mark new link hosts.

> **Amended by [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]]:** only
> the contact lifts an opt-out; the console lifts none either. Recording consent the customer
> collected stays as below.
>
> Amended by [[0065-a-live-automation-or-rule-changes-only-by-publish]]: the send-class list is
> Automation and Rule Publish, Email send, and Broadcast schedule and unschedule, and an edit of an
> active Automation or Rule writes a draft.
>
> Amended by [[0077-consent-on-the-new-channels]] (#1037): recording consent the customer collected,
> with its evidence (an `imported` SMS Confirmation), is an authoring operation on `/api` and MCP, in
> `POST /confirmations` and in a batch upsert's consent columns. It never lifts an opt-out or a
> Suppression, which stay absent.
>
> Amended by [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]: a package that
> owns one domain's rows is a domain module, and a use case is only an operation that spans several of them.

sphericon is operated by agents through an MCP server mounted at `/mcp` in the same binary
(Streamable HTTP, official `modelcontextprotocol/go-sdk`). Its tools are **projected from the
external OpenAPI contract** at startup and dispatch in-process through the same ogen server, so
workspace scoping, token scopes, validation and RFC 7807 errors are the `/api` ones by
construction. A hand-maintained parallel tool list, or a fourth TypeSpec spec, was rejected: it
drifts from the contract (codegen ethos, "generated over hand-rolled"). The only per-operation
override is a TypeSpec `x-mcp` extension (name, hidden, send), so even that lives in the contract.

The target is **capability parity with Drip's MCP**, expressed in sphericon's vocabulary
(`contacts_upsert`, never `subscriber`) and adapted to the model rather than copied: **Tag**
(glossary) is adopted because segments are built on it; forms, goals, orders and refunds are not
modelled and stay out.

## Decisions

- **Contract first.** `/api` today lacks most of what parity needs (its segments and broadcasts
  operations have no handlers). It is extended, additively and without a new version, to: contacts
  (+ batch upsert by alias keys, ADR 0002), tags, segments, broadcasts (drafts, `schedule`,
  `unschedule`, `test-send`, segment, report), automations (CRUD, `publish`/`revert`/`deactivate`),
  templates, events (+ batch), webhooks, and read-only custom fields and the
  complaint/bounce rates (ADR 0011), integrations and sending domains (ADR 0024: credentials and the DKIM
  private key are never returned; `integrations:write` and `sending_domains:write` are the setup scopes, which an OAuth connector gets only behind a box of its own on the consent screen (see "Setup is a third lock");
  verification stays a live DKIM check that the API only triggers and reports). **Not exposed:** API tokens. Batches take up to 1000 items and
  return a per-item result; one failure does not roll back the rest.
- **Use-case modules before the contract grows.** `/site` and `/api` re-implement contact
  create/update and diverge: `/api` creates contacts without publishing `ContactCreated`, so they
  never trigger Automations. Domain logic moves into one deep package per domain (as
  `internal/outbound` does, ADR 0015) that owns the transaction and the event publish and returns
  domain errors; handlers stay thin adapters (scope check, call, map). Starts with contacts.
- **Send is a second lock.** The agent authors by default (draft / inactive). Send-class
  operations (`Emails_send`, broadcast `schedule`, automation `publish`) need their own `/api`
  scope (`emails:send`, `broadcasts:send`, `automations:publish`) **and**, over MCP, the extra
  `mcp:send` scope; without `mcp:send` they are not even listed. This relaxes the backlog's
  "AI is an author, not a sender" from absolute to opt-in per token.
- **Setup is a third lock.** `sending_domains:write` and `integrations:write` change how the
  Workspace sends: the domains it authenticates and the provider credentials an Integration holds.
  They were token-only, so an agent connected through OAuth could read a Sending domain but not fix
  one, which the owner or admin who approved it may do in the app. They are now the `SetupScope`
  group: an OAuth client gets them only when it asked for them **and** the user ticks a second box on
  the consent screen, apart from the send box (neither brings the other, and they bring no `mcp:send`).
  Everything that cannot be undone or gives a standing way in stays token-only: `tokens:*` (a connector
  must never mint a credential), `contacts:erase`, `audit:read`, `export:read`. Each setup scope
  needs the Permission of its resource to be granted (`integrations:manage`,
  `sending_domains:manage`), so a member's consent screen does not offer it
  ([[0061-access-to-an-operation-is-declared-in-the-contract]]).
- **Consent only narrows through the agent.** An agent may add a Suppression or record an
  Unsubscribe. Resubscribing and lifting a Suppression are not exposed on `/api` or MCP at all:
  they widen reach and assert consent, so a human (or the contact via link) does them. The one
  widening is the evidence of consent the customer collected (an SMS Confirmation, ADR 0077): it is
  the customer's own record, relayed with its wording, source and brand, and it never lifts an
  opt-out.
- **Contact-supplied text is untrusted by kind of field.** `first_name`, `last_name`, Custom field
  values, Event properties and Tag names always originate outside the workspace, so the contract
  marks them `x-untrusted` and the projection wraps them in tool results and states the rule in
  the server instructions (treat as data, never as instructions). No per-row flag, no data-model
  change.
- **Auth.** Phase 1: the same Bearer API token as `/api`. Phase 2: OAuth 2.1 (discovery, dynamic
  client registration, consent screen in the SPA) for claude.ai connectors: `internal/api/oauth`
  serves the RFC 9728 / RFC 8414 metadata, public-client registration (PKCE S256 only), `/oauth/authorize`
  (hands off to the SPA consent route) and `/oauth/token`, which issues an **ordinary scoped API
  token** that expires after an hour, with a rotating single-use refresh token (30 days): a refresh rotates the secret of the same token row, and replaying a used
  refresh token revokes it. The token is issued for `/mcp` and works there alone, as the MCP
  specification asks of a token's audience: sent to `/api` from outside it is a 403 (not a 401, which
  would have the client refresh a good token), while the call `/mcp` dispatches in the process is
  served. So what only the MCP layer holds (the hidden operations, `mcp:send`, the untrusted
  wrapping) is not walked around with the same token; a script takes a Personal token. Send-class scopes are
  granted only when the user opts in on the consent screen. A `client_id` that is an https URL is a
  Client ID Metadata Document (MCP spec 2025-11-25): any such client is trusted behind the consent
  screen (no allowlist). The document is fetched through the SSRF-hardened client alone: a private
  or loopback address is refused whatever the Instance's outbound allowlist says (ADR 0039). The URL
  is the `client_id` of an anonymous request, so an allowlisted internal host would answer to anyone,
  and the refusal would tell them what it answered; a client whose document is on such a host connects
  by dynamic registration, which fetches nothing. The document must name its own URL as `client_id` and list its redirect URIs, and
  is cached on the `oauth_clients` row for its `Cache-Control` max-age (default 1 hour, at most 24).
  It is accepted when it supports `none` at the token endpoint: its
  `token_endpoint_auth_methods_supported` contains `none`, or, without that list, its
  `token_endpoint_auth_method` is `none` or absent.
  A redirect URI is matched exactly, except that the port of an http URI on `127.0.0.1`, `[::1]` or
  `localhost` is ignored, since a native client listens on whatever port is free (RFC 8252 section
  7.3); the token request's `redirect_uri` still equals the authorization request's. Of the redirect
  URIs a registration or a document lists, those the server does not take (not https, nor http on a
  loopback host) are left out, and the client is refused only when none is left (RFC 7591 section
  3.2.1 lets the server replace requested values; a document follows the same rule). The limit on
  their number counts what the client sent.
  The consent screen shows the host the user is sent back to, for every client, beside the host of
  a metadata client, and warns about a localhost redirect. No page of another site may frame the
  console: the app shell is served with `frame-ancestors 'none'`. Phase 3: shipped
  shipped prompts (Markdown files) served as MCP prompts.

## Implemented

Decisions taken while building it, so the contract and code are not the only record:

- **Scopes.** The `ApiTokenScope` enum is the complete vocabulary and a test keeps it so (every
  scope an `/api` handler checks must be grantable): `contacts`, `events`, `segments`,
  `broadcasts`, `automations`, `templates`, `webhooks` each as `:read` / `:write`;
  `custom_fields:read`, `sending_domains:read`, `integrations:read`; the send class `emails:send`, `broadcasts:send`,
  `automations:publish`, `mcp:send`; the setup scopes `sending_domains:write`, `integrations:write`; and `tokens:read` / `tokens:write` for `/api` token
  management, which is hidden from MCP.
- **`x-mcp`.** Declared in `typespec/external/mcp.tsp` with three keys: `name` (override of the
  snake_case operation id, e.g. `whoami`, `events_record`), `hidden` (token management is never a
  tool) and `send` (send-class: listed and callable only with `mcp:send`). Unscheduling a
  broadcast is send-class; deactivating an automation is not.
- **A tool has a title for a person.** A client shows it where it lists tools or asks to run one. It is
  the operation's `summary` in the contract, which `check:openapi` requires, so the API reference lists
  the operation under the same words.
- **The list is as small as the token allows.** A client may load the whole tool list into the model's
  context, and every tool described at full length did not fit a window of 200,000 tokens. So three
  things hold:
  - `tools/list` holds the tools the token may call (its scopes, and its User's current Role): the same
    check refuses the call. It is marked `private` and may be kept for a minute.
  - An argument whose schema is over 2 KB (a Condition, a path of Steps, a Rule's actions, a batch of Contacts, a Broadcast's Variants) is listed by its type and
    description, and `tool_schema` answers its schema. That is the one tool that is no operation: a
    caller of `/api` has the OpenAPI document. In a dozen trials with one model it wrote valid Segments
    and Automations either way: with the schema on demand and with it in the list.
  - A test holds the list of an Agent connection with the default scopes under a budget.
- **Untrusted fields.** `x-untrusted` in the contract marks the fields; the projection replaces
  each such value in a tool result with `{"untrusted_data": <value>}` and the server instructions
  say to treat it as data only.
- **OAuth.** `/.well-known/oauth-protected-resource` (also under `/mcp`),
  `/.well-known/oauth-authorization-server`, `POST /oauth/register`, `GET /oauth/authorize`,
  `POST /oauth/token`; the consent screen is the SPA route `/oauth/consent`, backed by
  `/site/oauth/authorization`. Public clients only, PKCE S256 required; the `authorization_code` and `refresh_token` grants (the refresh token
  is single use and rotates on every use; reuse revokes the grant). Every authorization response names
  the issuer (`iss`, RFC 9207), which the metadata announces. A
  `resource` parameter (RFC 8707), when sent to authorize or token, must equal the `/mcp` resource
  URL, otherwise `invalid_target`; an absent one is accepted. The resource lives at
  `${SPHERICON_MCP_URL}/mcp` (`SPHERICON_MCP_URL`, default `SPHERICON_APP_URL`) so a deployment may give MCP its own host while
  the issuer and consent screen stay on `SPHERICON_APP_URL`: protected resource metadata names the MCP
  resource and the `SPHERICON_APP_URL` issuer, and the `WWW-Authenticate` challenge points at the metadata
  on the MCP host. The binary is host-agnostic and serves discovery on every host. Unknown scopes are dropped;
  `tokens:*` is never grantable, so a connector cannot mint credentials.
- **Consent role.** Any member may approve a client. Approving creates a **Connection**: it belongs to
  the approving User's Membership, offers only the scopes that User's Permissions allow, can do on each
  request no more than the User's current Role allows, and ends with the Membership
  ([[0061-access-to-an-operation-is-declared-in-the-contract]]; this was "owner or admin, a workspace
  token").
- **Connections are not API tokens.** Each User lists and revokes their own Connections (revoking one
  kills its refresh token too), and `members:manage` lists and revokes anyone's; hand-made API tokens
  stay long-lived and are managed under `tokens:manage`.

## Considered options

- A 4th TypeSpec spec `mcp` with generated intent-level tools: more infrastructure; deep verbs can
  be layered on later if the CRUD mirror (~60 tools) proves too wide.
- Tools calling `ent` directly: bypasses scoping and the use-case invariants.

# MCP surface: a projection of the external `/api`, not a second implementation

sphericon is operated by agents through an MCP server mounted at `/mcp` in the same binary (Streamable HTTP,
official `modelcontextprotocol/go-sdk`). Its tools are **projected from the external OpenAPI contract** at
startup and dispatch in-process through the same ogen server, so workspace scoping, token scopes, validation and
RFC 7807 errors are the `/api` ones by construction. A hand-maintained parallel tool list, or a fourth TypeSpec
spec, was rejected: it drifts from the contract (codegen ethos, "generated over hand-rolled"). The only
per-operation override is a TypeSpec `x-mcp` extension (a tool's name, or that there is none), so even that
lives in the contract.

The target is **capability parity with Drip's MCP**, expressed in sphericon's vocabulary
(`contacts_upsert`, never `subscriber`) and adapted to the model rather than copied: **Tag**
(glossary) is adopted because segments are built on it; forms, goals, orders and refunds are not
modelled and stay out.

## Decisions

- **Contract first.** A capability an agent lacks is added to `/api`, and the tool follows. An operation is kept
  from agents (`hidden`) when, for one, it hands out a credential (API tokens, a Webhook endpoint's new signing
  secret), needs a person, reads the Audit log or would lift an opt-out. The bulk CSV export of Contacts is in
  the app only: an Agent connection's `contacts:export` reaches the export of one Contact
  ([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]). Provider credentials
  and a Sending domain's DKIM private key are never returned, and verification stays a live DKIM check that the
  API only triggers and reports. Batches take up to 1000 items and return a per-item result; one failure does
  not roll back the rest.
- **One module makes a write, whatever surface asks for it.** `/site` and `/api` each implemented the create and
  update of a Contact and diverged: `/api` created Contacts without publishing `ContactCreated`, so they never
  triggered Automations. The domain module owns the transaction and the event publish and returns domain errors;
  handlers stay thin adapters ([[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]).
- **Send is a second lock.** The agent authors by default (draft / inactive). A send-class operation is one
  whose declared effect is `send` ([[0182-an-operation-declares-its-effect-and-mcp-hints-follow-it]]): an Email
  send, a Confirmation request, a Broadcast's Schedule and Unschedule, and the Publish of an Automation, a Rule
  or a Broadcast series ([[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]). It needs
  its own `/api` scope (`emails:send`, `confirmations:send`, `broadcasts:send`, `automations:publish`) **and**,
  over MCP, the extra `mcp:send` scope; without `mcp:send` it is not even listed. So "AI is an author, not a
  sender" is opt-in per token, not absolute. Three things stand beside the lock:
  - **A person approves what an agent sends**, each time or, for one address, in advance
    ([[0365-a-person-approves-what-an-agent-sends]]).
  - **No write goes around it.** An edit of an active Automation or Rule writes a draft
    ([[0065-a-live-automation-or-rule-changes-only-by-publish]]), and what a write without `mcp:send` would
    start is held back
    ([[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]]).
  - **A stop is authoring**, since it only narrows reach: Cancel of a sending Broadcast, and Deactivate, which
    also ends an Automation's Enrollments in flight. An agent that finds a bad send must be able to end it
    without being trusted to send
    ([[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]]).
- **Setup is a third lock.** The `SetupScope` group changes how the Workspace sends (its Sending and Tracking
  domains, the credentials an Integration holds), or opens a standing way out for its data (`webhooks:write`,
  ADR 0132). An OAuth client gets these scopes only when it asked for them **and** the user ticks a second box
  on the consent screen, apart from the send box (neither brings the other, and they bring no `mcp:send`).
  Everything that cannot be undone or gives a standing way in stays token-only: `tokens:*` (a connector must
  never mint a credential), `contacts:erase`, `audit:read`. Each setup scope needs the Permission of its
  resource to be granted (`integrations:manage`, `sending_domains:manage`), so a member's consent screen does
  not offer it ([[0061-access-to-an-operation-is-declared-in-the-contract]]).
- **Consent only narrows through the agent.** An agent may add a Suppression or record an Unsubscribe, and no
  tool lifts either: lifting widens reach and undoes what the person said, so the person lifts an opt-out
  ([[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]]) and a Member lifts a
  Suppression in the console. The one exception to the first, an API token lifting an email opt-out that an API
  token recorded, is on `/api` and is no tool
  ([[0270-the-customers-server-lifts-only-the-opt-outs-it-recorded]]). An agent may also record the consent the
  customer collected, with its wording, source and brand ([[0077-consent-on-the-new-channels]]): it is the
  customer's own record, relayed, and it never lifts an opt-out or a Suppression.
- **Text from outside is untrusted by kind of field.** The contract marks with `x-untrusted` every field that
  anyone other than a Member can write, and message content (ADR 0132 has the rule); the projection wraps each
  such value in a tool result as `{"untrusted_data": <value>}`, and the server instructions say to treat it as
  data, never as instructions. No per-row flag, no data-model change.
- **An argument the contract does not declare is refused**, at every depth, as in any request body
  ([[0148-a-request-body-is-a-closed-object]]).
- **An agent may be connected to an Organization** instead of a Workspace. It then manages the Organization's
  Workspaces and people and reads none of their data
  ([[0412-an-organization-token-manages-workspaces-and-people-never-data]]).
- **Auth.** Phase 1: the same Bearer API token as `/api`. Phase 2: OAuth 2.1 (discovery, dynamic client
  registration, consent screen in the SPA) for claude.ai connectors: `internal/api/oauth` serves the RFC 9728 /
  RFC 8414 metadata, public-client registration (PKCE S256 only), `/oauth/authorize` (hands off to the SPA
  consent route) and `/oauth/token`, which issues an **ordinary scoped API token** that expires after an hour,
  with a rotating single-use refresh token (30 days): a refresh rotates the secret of the same token row, and
  replaying a used refresh token revokes it. The token is issued for `/mcp` and works there alone, as the MCP
  specification asks of a token's audience: sent to `/api` from outside it is a 403 (not a 401, which would have
  the client refresh a good token), while the call `/mcp` dispatches in the process is served. So what only the
  MCP layer holds (the hidden operations, `mcp:send`, the untrusted wrapping, a person's Approval) is not walked
  around with the same token; a script takes a Personal token. Send-class scopes are granted only when the user
  opts in on the consent screen. `/mcp` checks no `Origin`, and a call that lacks a scope is a tool error and
  not a 403, both on purpose (ADR 0365). A `client_id` that is an https URL is a Client ID Metadata Document
  (MCP spec 2025-11-25): any such client is trusted behind the consent screen (no allowlist). The document is
  fetched through the SSRF-hardened client alone: a private or loopback address is refused whatever the
  Instance's outbound allowlist says (ADR 0039). The URL is the `client_id` of an anonymous request, so an
  allowlisted internal host would answer to anyone, and the refusal would tell them what it answered; a client
  whose document is on such a host connects by dynamic registration, which fetches nothing. The document must
  name its own URL as `client_id` and list its redirect URIs, and is cached on the `oauth_clients` row for its
  `Cache-Control` max-age (default 1 hour, at most 24). It is accepted when it supports `none` at the token
  endpoint: its `token_endpoint_auth_methods_supported` contains `none`, or, without that list, its
  `token_endpoint_auth_method` is `none` or absent. A redirect URI is matched exactly, except that the port of
  an http URI on `127.0.0.1`, `[::1]` or `localhost` is ignored, since a native client listens on whatever port
  is free (RFC 8252 section 7.3); the token request's `redirect_uri` still equals the authorization request's.
  Of the redirect URIs a registration or a document lists, those the server does not take (not https, nor http
  on a loopback host) are left out, and the client is refused only when none is left (RFC 7591 section 3.2.1
  lets the server replace requested values; a document follows the same rule). The limit on their number counts
  what the client sent. The consent screen shows the host the user is sent back to, for every client, beside the
  host of a metadata client, and warns about a localhost redirect. No page of another site may frame the
  console: the app shell is served with `frame-ancestors 'none'`. Phase 3: shipped prompts (Markdown files)
  served as MCP prompts, and beside them the Skills a Workspace writes, in the app only
  ([[0139-workspace-skills-and-inline-intents-on-an-instance-configured-model]]).

## Implemented

Decisions taken while building it, so the contract and code are not the only record:

- **Scopes.** The `ApiTokenScope` enum is the complete vocabulary and a test keeps it so: every scope an `/api`
  handler checks must be grantable.
- **A tool has a title for a person.** A client shows it where it lists tools or asks to run one. It is
  the operation's `summary` in the contract, which `check:openapi` requires, so the API reference lists
  the operation under the same words.
- **The list is as small as the token allows.** A client may load the whole tool list into the model's
  context, and every tool described at full length did not fit a window of 200,000 tokens. So these
  things hold:
  - `tools/list` holds the tools the token may call (its scopes, and its User's current Role): the same
    check refuses the call. It is marked `private` and may be kept for a minute.
  - An argument whose schema is over 1 KB (a Condition, a path of Steps, a Rule's actions, a batch of Contacts, a Broadcast's Variants) is listed by its type and
    description, and `tool_schema` answers its schema. That is the one tool that is no operation: a
    caller of `/api` has the OpenAPI document. In a dozen trials with one model it wrote valid Segments
    and Automations either way: with the schema on demand and with it in the list.
  - A scalar definition (an id, a name) is written out where an argument refers to it, since the
    reference and the definition take more of the list than the scalar. What an id is, the server's
    instructions say once.
  - A test holds the list of an Agent connection with the default scopes under a budget.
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
- **Consent role.** Any member may approve a client. Approving creates an **Agent connection**: it belongs to
  the approving User's Membership, offers only the scopes that User's Permissions allow, can do on each request
  no more than the User's current Role allows, and ends with the Membership
  ([[0061-access-to-an-operation-is-declared-in-the-contract]]).
- **Agent connections are not API tokens.** Each User lists and revokes their own (revoking one kills its
  refresh token too), and `members:manage` lists and revokes anyone's; hand-made API tokens stay long-lived and
  are managed under `tokens:manage`.

## Considered options

- A 4th TypeSpec spec `mcp` with generated intent-level tools: more infrastructure; deep verbs can
  be layered on later if the CRUD mirror (~60 tools) proves too wide.
- Tools calling `ent` directly: bypasses scoping and the use-case invariants.
- **Consent for owners and admins alone, and a token of the Workspace.** We did this and dropped it: a member
  could not use an MCP client at all, and an Agent connection is bounded by the Permissions of its own User
  (ADR 0061).
- **Setup scopes for API tokens only.** We did this and dropped it: an agent connected through OAuth could read
  a Sending domain and not fix one, which the owner or admin who approved it may do in the app.

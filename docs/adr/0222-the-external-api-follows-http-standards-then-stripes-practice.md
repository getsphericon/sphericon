---
status: accepted
build: [2323]
---

# The external API follows HTTP's standards, then Stripe's practice

> **Amended by [[0414-a-workspace-runs-one-batch-of-history-at-a-time]]:** the `429` of a batch of
> history that waits for its turn has `Retry-After` and no `RateLimit` item.

> **Amended by [[0344-the-external-api-finishes-resource-routing]]:** every operation declares `429`
> with its headers, and `412` and `428` where it takes `If-Match`; a Broadcast's read and actions are per
> Channel, with a read-only list across Channels at `GET /broadcasts`.

> **Amended by [[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]]:** the OpenAPI
> `webhooks` object is generated from the `WebhookEvent` union.

> **Amended by [[0342-lists-page-by-number-and-only-a-feed-reads-by-cursor]]:** every list pages by
> number (`page`, `pageSize`, an exact total) on every surface, in the order its module sets; a cursor
> remains only for the `/service` change feeds and the `/staff` job list.

> **Amended by [[0331-each-surface-owns-its-transport-contract]].**
> The external API keeps Problem Details. Other surfaces own their error contracts.

> **Amended by [[0330-every-url-follows-resource-routing]]:** Broadcasts are per Channel on `/api` too
> (`/email-broadcasts`, `/sms-broadcasts`, `/telegram-broadcasts`), replacing the "One resource per
> thing" `oneOf`; the lookup, Erasure and Data export names change (`/destination-lookups`,
> `/privacy-erasures`, `/privacy-data-exports`, `/contacts/{contactId}/data-exports`). A `PUT` sets a
> value that can be absent (a Connection's order subscription, a Broadcast's segment); a resource
> addressed by its id is still updated only with `PATCH`.

> Amended by [[0245-a-send-goes-out-at-most-once-and-an-unanswered-one-is-unconfirmed]]: a takeover
> of an `Idempotency-Key` keeps its row and raises its generation, a Transactional message is keyed
> by that row, and a Hold is not replayed.

> Amends [[0119-an-edit-names-the-revision-it-was-made-on]] (the revision travels as `ETag` and
> `If-Match`), [[0103-every-error-is-the-default-problem-response]] (every problem carries a code;
> field errors are a list), [[0045-export-streams-are-a-pull-api-with-a-time-cursor]] (rows are
> camelCase) and [[0025-rate-limiting-hybrid-store-workspace-key]] (`RateLimit` and
> `RateLimit-Policy` replace `X-RateLimit-*`) and [[0210-a-broadcasts-pages-and-contract-are-per-channel]]
> (the external contract has one `/broadcasts` resource; the console's per-Channel contract stays).
> The API's version travels in the `Sphericon-Version` header, not in the path (see Decisions). `/site`, `/staff` and the other surfaces keep their design; only their documents move
> to OpenAPI 3.2.

The external `/api` grew one operation at a time, each shaped by the decision of its day, and graded
against an outside baseline it falls short in ways an integrator meets on the first call: no version
anywhere; an update is a `PUT` that keeps absent fields, which is not what `PUT` means; the revision
an edit names rides in the body; lists page by number and count every row on every request, while the
Export streams use a cursor; seven problems in eight carry no `code`; an erasure and a Contact export
put the email address in the query string, where proxies and traces log it; only `POST /emails`
accepts an `Idempotency-Key`; and the OpenAPI document is 3.0, which cannot state a type that is
nullable without `nullable`, nor describe webhook payloads.

The app has no production users and keeps no compatibility (AGENTS.md), so the API is rewritten to
the baseline at once, not adapted.

## Decisions

- **Order of authority.** Where they speak, the IETF documents decide: RFC 9110 (HTTP semantics),
  RFC 9457 (problem details), RFC 7396 (JSON Merge Patch), RFC 6585 (`428`), RFC 9745 and RFC 8594
  (`Deprecation`, `Sunset`), the httpapi drafts for `Idempotency-Key` and `RateLimit`. Where they
  are silent, Stripe's API is the practice we follow; where Stripe is silent too, Zalando's RESTful
  API Guidelines. Google's AIPs and Microsoft's guidelines are read, not followed: where they
  disagree with the order above, the order wins.
- **OpenAPI 3.2** for every document of the contract. TypeSpec emits it, and ogen, kin-openapi,
  openapi-ts and vacuum read it. The switch lands first and alone, changing no behavior.
- **The version is a `Sphericon-Version: YYYY-MM-DD` request header, pinned per credential, and the
  path names none: `/api`.** An API token and an Agent connection pin the current version when they
  are created, a Webhook endpoint too (each delivery carries the header; payloads will be shaped by
  it once a second version exists). A request without the header is answered at its credential's
  pin, so a client that never sends it does not break when the instance upgrades; every response
  carries the version it was answered at; an unknown or retired version is `400` with the code
  `unknown_api_version`. The versions are the contract's `ApiVersion` enum, the one place a
  version is stated, and the generated SDKs send the one they were built against. A removal is
  marked `deprecated` in the contract and answered with `Deprecation` and `Sunset` headers before a
  later version drops it; they belong to the operation, not to a path. `/mcp` takes no version from
  the client: an MCP client does not choose one, `/mcp` ignores a `Sphericon-Version` header, and
  each tool call is answered at the version its Agent connection pinned. A pin the API no longer
  serves is refused with the same `400`, as a version a request names; a request that names a
  served version is answered at it whatever the pin is.
  _Reason:_ the first draft put a version segment in the path, which cannot reach clients one at a time:
  the API ships to integrations, generated SDKs and MCP clients of self-hosted instances on
  different releases, and a breaking change after a release must not break the ones that never
  chose to move. A path version moves every client at once or forks the whole surface; a pinned
  date moves each credential when its owner chooses, as Stripe's does.
- **Updates are `PATCH` with `application/merge-patch+json`**: an absent field keeps its value,
  `null` clears it. The external API has no `PUT`.
- **The revision is the `ETag`.** A read and every write that answers a resource carry it. Every
  operation that names a revision today (each update, and Publish, Revert, Schedule and the
  Broadcast's segment) requires `If-Match`: `428` without it, `412` when the resource has moved.
  The rule holds for every client, MCP included; a `DELETE` names none.
- **A create answers `201` with `Location`** and the resource.
- **An action is `POST /{id}/<verb>`** (`publish`, `archive`, `cancel`); `status` is read-only.
- **Every list pages by cursor**: `limit` and an opaque `cursor` in, `items` and `nextCursor` (null on
  the last page) out, newest first with the id as the tiebreaker, no total. A bounded set (an
  Instance catalog, an aggregate with a row per Sending domain) is no list that grows with a
  Workspace's data: it answers `items` in one response, with no cursor and no total. A list filters by named
  parameters of its own (`status`, `channel`, `createdAfter`); there is no filter language, no
  `sort`, no `expand` and no field selection.
- **Every problem carries a `code`** from one catalog, and its field errors are a list of
  `{ pointer, code, detail }`, the pointer a JSON Pointer (RFC 6901) into the request. The `default`
  response stays the only error response an operation declares (ADR 0103).
- **Statuses**: `400` for any input refused, `409` for a state that refuses the action, `412` for a
  stale `If-Match`, `404` for a resource of another Workspace; `422` only for an `Idempotency-Key`
  reused with another body, as the draft says.
- **Every `POST` that creates or acts takes an optional `Idempotency-Key`**, scoped to the API token
  and kept 24 hours: a repeat answers the stored response, the same key with another body `422`, a
  key whose first request is still running `409`. An Event's `clientEventId` stays its own,
  longer-lived dedupe.
- **Rate limits answer `429` with `Retry-After`** and the `RateLimit` and `RateLimit-Policy`
  headers; `X-RateLimit-*` goes.
- **No personal data in a URL.** An erasure is `POST /contacts/erasures`, an export
  `POST /contacts/exports`, each naming the Contact in the body. The state of a Destination (its
  Suppression, Confirmations, Unsubscribes and engagement-tracking consent) is read by
  `POST /destinations/lookup` with the address in the body; the records themselves have `GET /{id}`
  and a list without an address filter. A Contact is found by an alias key the same way:
  `POST /contacts/lookups` takes the `key` (`email`, `phone` or `subject_id`) and its `value` in the
  body, reads the value as a write reads it, and answers `200` with `contact: null` when no Contact of
  the Workspace holds it (ADR 0021).
- **One resource per thing.** One `/broadcasts` with a `channel` and a body that is a `oneOf` by it;
  one `POST /events` taking a list and answering a result per item (`POST /contacts/batch` stays for
  the upsert); `POST /emails` answers `202` with the Message, readable at `GET /messages/{id}`. A
  Message is any Outbound message, whatever asked for it and on whatever Channel, and
  `GET /messages` lists the Workspace's, narrowed by what sent them, their state and time, and
  `GET /contacts/{contactId}/messages` lists a Contact's, the skipped and the failed ones with
  their reason. A Contact's Tag is applied by name in the body and removed by id; clearing the captured messages is
  `DELETE /captured-messages`; a Tracking domain is created like any resource.
- **A batch answers `200`** with a result per item, its error shaped like a problem's; not `207`,
  which HTTP does not define. A batch of `POST /contacts/batch` or `POST /events` stops starting
  items shortly before its request's time is up and keeps the rest of it to answer and to record what
  it did (the `contact.import` Audit entry, the attempts of Live Events, both recorded whatever became
  of the request). An item it did not get to, or that the deadline cut off, is `failed` with the code
  `not_processed` and status `503`, apart from a fault of the server (`internal_error`), and the
  answer then carries `Retry-After`. An answer in which an item failed with a `5xx` is not kept under
  the `Idempotency-Key`, as a `5xx` of the whole request is not. _Reason:_ kept, a retry with the key
  would replay the failures for 24 hours. The COMMIT of an item's transaction ends with the request's
  time, not the items', so an item is not answered `not_processed` while it is being written; only a
  COMMIT that outlasts the kept time too leaves it unknown whether the item was written.
- **Wire shapes.** Ids are opaque strings a client must not parse. Every response field is present,
  `null` when empty. An enum in a response is open (a client accepts a value it does not know); an
  enum in a request is closed. Property names are camelCase everywhere, the Export stream rows
  included.
- **Webhooks** keep the Standard Webhooks signature. The event's type is the payload's `type`, and
  the `X-sphericon-Event` header goes. Every event type has a schema in the contract, gathered in one
  `oneOf` by `type`; the OpenAPI `webhooks` object waits until TypeSpec emits it.
- **The document is checked for its prose**: `check:openapi` fails an operation or a parameter
  without a description, and a request body or a resource without an example.
- **MCP follows.** Its tools are still projected from these operations (ADR 0016): an update takes
  partial arguments, and `ifMatch` is a required argument wherever the operation requires it.

## Considered options

- **Google's AIPs as the one rulebook.** Complete and consistent, but shaped by gRPC: field masks,
  `:verb` custom methods, a `409` for a stale etag. RFC 9110 already settles the HTTP questions.
- **A version in the path** (`/api/v1`), the first draft. Simple to route and to read in a log, but
  a breaking change moves every client at once or forks the whole surface; the header and its pin
  were chosen instead (see Decisions). Each version a header serves needs its translation kept for
  as long as a pin names it.
- **An optional `If-Match`.** Easier for a script, but a write without it silently undoes an edit
  made since the read, which ADR 0119 exists to stop, and MCP would need an exception.
- **A `GET` list filtered by address** for a Destination's state. It puts the address in the query
  string; the lookup is a `POST` that only reads, like `POST /segments/preview`.

## Consequences

Every caller of the external API changes: the handlers, the Node SDK under `packages/node`, the MCP
projection, the end-to-end suite and the Schemathesis run. The readers of the contract that walk
schemas themselves (`boundgen`, `scopegen`, `contractcopy`, `kernel/untrusted`, the MCP projection,
`upgradecheck`, `kernel/convert`, the contract decorators) learn 3.2's `anyOf` with `null`, which
replaces `nullable`, and drop `allOf`. The documentation site describes the new API in full.

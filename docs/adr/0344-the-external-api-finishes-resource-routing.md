---
build: [3515]
---

# The external API finishes resource routing

> Builds on [[0222-the-external-api-follows-http-standards-then-stripes-practice]] (errors an operation declares,
> the Data source an integrator writes through), [[0330-every-url-follows-resource-routing]] (the remaining verbs
> and the one non-id path parameter) and [[0103-every-error-is-the-default-problem-response]] (for `/api` only).

ADR 0222 set the external API's baseline and ADR 0330 its URL grammar. The contract followed the baseline: the
version header, merge-patch, `If-Match`, `Idempotency-Key`, problem codes and rate-limit headers were built. The
grammar was not finished. A Broadcast was read at two addresses, the flat `/broadcasts/{broadcastId}` and its
Channel's `/<channel>-broadcasts/{broadcastId}`, and its actions lived only on the first. Four operations were
still verbs (`regenerate-key`, `test`, `check`, and the Webhook endpoint's `regenerate-secret`, which ADR 0345
replaced). A store's order delivery was called an order event, against the glossary, and its list and its retry
sat on two unrelated paths. The Provider catalog was an operation of Connections. A Segment version was
addressed by `{number}`.

No integrator depends on the API yet, so it changes in place, under the one served version.

## Decisions

- **No new API version.** The contract changes under `2026-12-10`, the only `ApiVersion`. A new date
  is added with the first breaking change after a release, not for this one.
- **A Broadcast has one address, its Channel's.** Its read and every action (`archive`, `unarchive`,
  `schedule`, `unschedule`, `cancel`, `test-send`, its report, review and segment) are under
  `/<channel>-broadcasts/{broadcastId}`. `GET /broadcasts` stays as a read-only list across Channels,
  of summaries with a `channel` filter, like the console's one list; there is no `/broadcasts/{id}`.
- **Business event deliveries are a resource of their own**, named as the glossary names them
  ([[0357-what-a-connection-receives-is-a-business-event-delivery]]):
  `GET /connections/{connectionId}/business-event-deliveries` lists a Connection's, paged by number (ADR 0342),
  `GET /business-event-deliveries/{businessEventDeliveryId}` reads one, and
  `POST /business-event-deliveries/{businessEventDeliveryId}/retry` retries a failed one.
- **The Provider catalog is `GET /providers`**, an interface of its own, answered as a bounded set
  (all items, no page). There is no read by id.
- **A Connection's check is `POST /connections/{connectionId}/checks`**, a calculation that answers
  `200` with the Capabilities the account can use and records nothing.
- **An Integration's hook key changes by Key rotation**: `POST /integrations/{integrationId}/key-rotations`.
  The new key takes over at once, and the previous hook URL keeps accepting callbacks for 24 hours; a
  hook URL registered at the Provider moves to the new key at once, as before, and before the
  rotation takes the Workspace lock (ADR 0108). A rotation during an overlap is refused (`409`), as
  is one whose sender or account changed while the Provider was asked; of two at once, one is
  refused and the Provider is left at the stored key. It stays hidden from MCP.
- **A Webhook endpoint's test is `POST /webhooks/{webhookId}/test-deliveries`**, synchronous, answering
  `200` with its outcome; it records a Webhook attempt and an Audit entry, as the test does today.
- **A Segment version is addressed by `{segmentVersionNumber}`.** The `{<singular>Id}` rule of ADR 0330
  gains one exception: a number that orders the children of one parent and means something to the
  reader keeps a name that says so.
- **An operation declares the errors a client handles apart**: every operation declares `429` with
  `Retry-After`, `RateLimit` and `RateLimit-Policy`; every operation that takes `If-Match` declares
  `412` and `428`. Each is the one problem body, and `default` stays for the rest. The contract's
  decorators derive the declarations from what an operation already declares (its rate limit, its
  `If-Match`); none is written by hand.
- **`/api` writes as the HTTP API Data source.** `POST /events` and `POST /contacts/batch` say so in their
  descriptions: a Contact an Event creates is a claim without consent
  ([[0396-an-event-names-its-person-by-any-alias-key-and-claims-someone-new]]), and the consent the customer
  collected is recorded only through `POST /confirmations`. Event sources, their inputs and Keys are not managed
  through `/api`.
- **Definitions stay whole.** `/api` keeps reading and writing one Automation's whole graph and one
  Segment's whole Condition tree; an agent through MCP authors with them. A list answers summaries:
  `GET /templates` without `doc`, `body` and `style`, `GET /automations` and `GET /rules` without
  their versions, which `hasLive` and `hasDraft` stand for, and `GET /segments` without `condition`.
  A page of whole documents is more than an MCP client keeps in one answer, and the read by id
  answers each. The transport models `/api` shares field for field with `/site` stay copies, as ADR
  0331 allows.

## Considered options

- **Every Broadcast operation per Channel with no list across Channels.** One address too, but an
  integrator lists three resources to see what is scheduled, which the console never asks of a
  person.
- **One `/broadcasts` resource with a body that is a `oneOf` by Channel**, the first form of ADR 0222.
  ADR 0330 replaced it: a Broadcast never changes Channel, and its content's shape is the Channel's.
- **Only `default` errors.** Every generator types a `default` problem, but only declared statuses give
  a class or a case per status, and a `429` without its headers leaves a client to guess its wait.
- **Every status an operation can answer, declared.** Most add nothing a client does differently, and a
  list kept by hand drifts from the code.
- **Event sources managed through `/api`.** Nothing an integrator needs now; it waits for configuration
  as code.

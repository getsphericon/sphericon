---
status: accepted
# prettier-ignore
build: [3376, 3377, 3378, 3379, 3380, 3381, 3382, 3383, 3384, 3385, 3386, 3387, 3388, 3389, 3390, 3391]

> **Amended by [[0390-the-consoles-own-apis-are-under-ui-and-ui-staff]]:** the prefix `/site` is now `/ui`
> and `/staff` is now `/ui-staff`; the paths under them are unchanged.

---

# Every URL follows resource routing

> **Amended by [[0348-every-add-has-an-address-and-a-search-param-never-picks-the-screen]]:**
> `data-sources/stores/new` is removed, and a console page takes no record or Provider
> as a search param.

> **Amended by [[0283-the-contacts-of-a-segment-are-erased-by-hand]]:** `…/segment-erasures/{erasureId}[/stop]`
> is `…/contact-erasures/{erasureId}[/stop]`, in the one collection of the erasures of many Contacts.

> **Amended by [[0344-the-external-api-finishes-resource-routing]]:** a number that orders the
> children of one parent keeps a name that says so (`{segmentVersionNumber}`); the last verbs of `/api`
> become nouns (`checks`, `key-rotations`, `test-deliveries`, `store-order-deliveries`).

Amends [[0210-a-broadcasts-pages-and-contract-are-per-channel]] (the per-Channel paths become
`…/<channel>-broadcasts/{broadcastId}`, the split by Channel kept) and
[[0222-the-external-api-follows-http-standards-then-stripes-practice]] (Broadcasts are per Channel on
`/api` too, replacing its "One resource per thing" `oneOf`; the lookup, Erasure and Data export names
below).

Builds on [[0016-mcp-surface-projection-of-external-api]], [[0036-paths-embedded-in-sent-mail-and-customer-sites-outlive-a-major]],
[[0176-linking-a-sign-in-provider-asks-for-a-fresh-proof-and-tells-the-owner]] (fresh proof), [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]] (the `/site` update), [[0297-settings-group-provider-uses-by-task]] (Settings navigation) and [[0305-the-console-reads-business-decisions-and-submits-one-operation]]
(a form submits one operation).

## Context

An integrator cannot predict a URL from the thing it acts on. A pause is `POST …/set-pause` with a
boolean, a delete is `POST …/delete`, a clear-all is `DELETE …/all`, a deleted Workspace lives under
`/workspaces/deleted`, one URL is several operations chosen by a body field or by "exactly one of",
some answer two success statuses, a person's address rides in a query string where proxies and traces
log it, one resource is `{id}` at one level and `{contactId}` at the next, and sign-in is spelled
`login`, `signin` and `sign-up` side by side. About 160 operations use TypeSpec's resource routing,
the rest hand-written `@route` paths, and nothing checks either. Decided in getsphericon/sphericon#3374.

## Decision

Every contract (`/api`, `/site`, `/staff`, Enterprise staff, `/service`, `/forms`) and every console
page follows one grammar, enforced where a check is cheap. The project is greenfield: a path changes in
place with all its callers, with no alias and no redirect.

- **Resource routing in the contract.** An operation is declared with `@autoRoute`, `@segment` and
  `@parentResource`, a member action with `@action`, a collection action with `@collectionAction`. A
  hand-written `@route` stands only with its reason beside it: an ingestion path, an OAuth callback, a
  link a browser follows from a mail. `@sharedRoute` is not used.
- **Paths are nouns**: plural kebab-case collections, a singleton as a bare singular noun, every noun a
  glossary term. A static segment under a collection is a sub-collection or a computed noun, never a
  verb, a pseudo-id (`all`, `deleted`, `order`) or a subset; a subset is a query filter.
- **A change of state** takes one of three forms: a field written by the update; a valueless
  transition as `POST …/<verb>`, a pair for a reversible one (`pause`/`resume`); a thing with its own
  id, state, listing or history as a noun collection (a **Key rotation**, a Segment Erasure, a
  Workspace deletion). A value that can be absent is a sub-resource with `GET`, `PUT` and `DELETE`. No
  field in a body picks between two actions.
- **Methods mean what HTTP says**: `DELETE` deletes; `PUT` replaces and never triggers an action;
  `/api` updates with `PATCH` (ADR 0222), `/site` with `PUT` (ADR 0206). The one `PUT` on `/api`
  sets a value that can be absent, a sub-resource such as a Connection's order subscription or a
  Broadcast's segment; a resource addressed by its id is never replaced there.
- **A calculation** that stores nothing is `POST` on the noun it computes and answers `200`
  (an **HTTP step preview**, a **Firing preview**, an email preview, a sending window forecast).
- **A relation is a child of its owner**; an identity is never a query parameter of a flat path.
- **No personal data in a URL** (RFC 9110 section 17.9): an address or a phone number travels in a
  body; a lookup by Destination is `POST` on a noun (the `QUERY` method, RFC 10008, waits for
  TypeSpec and ogen). A token appears in a path only on a link a browser follows from a mail or a
  one-time download: the confirmation, preference, invitation and join links and the CSV export's and
  Contact import report's downloads, which stay on `/site` and keep their paths (ADR 0036).
- **Singletons** are readable and writable at one address; a settings singleton serves one form of the
  console, never a whole screen, since a screen holds several forms with their own Save, permission
  and history (ADR 0305, ADR 0297).
- **Parameter names and depth**: every resource is `{<singular>Id}` wherever it appears, set by its
  `@key`. Below the tenant prefix (`/workspaces/{workspaceId}` on `/site`) a path holds at most one
  parent collection; a child with a globally unique id is also addressed on its own, its list staying
  under the parent. This applies to the contracts; a console page's URL follows the Settings
  navigation and its breadcrumbs.
- **Auth is a session resource** on `/site` and `/staff`: sign-in creates the session, sign-out
  deletes it, the caller is `/me`. The words in paths and pages are `sign-in`, `sign-out` and `sign-up`.
- **One operation does one thing**: no `mode`, `kind` or boolean that picks a behaviour, no "exactly
  one of", one success status and one response schema. An outcome that depends on state, not on input,
  is a field of one `200`: a Confirmation request answers `sent` or `alreadyConfirmed`, a form
  submission `accepted` or `emailSuggestion`; a refusal stays `400`. A discriminated union of data is
  allowed; a list filter is not a variant.
- **A confirmation is the console's, a proof is the server's**: the typed Workspace name and the typed
  email of a User deletion are checked by the console's dialog only; the password, Second factor code,
  Passkey check or mailed link's token of a User deletion is a fresh proof obtained before
  `DELETE /me`, carried by the cookie the flows of ADR 0176 already set, extended to the password with
  a code and to the mailed link.
- **`/site` and `/api` share the grammar, not the tail**: `/site` paths are chosen on their own under
  the same rules, and its bodies stay those of ADRs 0206 and 0305. Broadcasts are per Channel on both,
  as `…/<channel>-broadcasts/{broadcastId}`.

### The replacement map

The paths that change beyond renaming parameters; all others keep their path.

- `/api`: `PUT /connections/{id}` becomes `PATCH`; `set-pause` becomes `pause` and `resume`;
  `set-customer-import` becomes `GET` and `PATCH …/customer-import`; `preview-customer-import` becomes
  `…/customer-import/previews`; `run-customer-import` becomes `…/customer-import/run`;
  `POST …/order-import` becomes `…/order-import/run`; `set-order-subscription` becomes `GET`, `PUT`
  and `DELETE …/order-subscription`; `revoke-oauth` becomes `DELETE …/authorization`;
  `…/order-events/{eventId}/retry` becomes `/order-events/{orderEventId}/retry`;
  `/automations/{automationId}/enrollments/{enrollmentId}[/timeline]` becomes
  `/enrollments/{enrollmentId}[/timeline]`; `/automations/dry-run-http-step` becomes
  `/http-step-previews`; `/rules/{id}/dry-run` becomes `/rules/{ruleId}/firing-previews`;
  `/broadcasts` create, read and update become `/email-broadcasts`, `/sms-broadcasts` and
  `/telegram-broadcasts` (Test send under the Channels that have one); `POST /broadcasts/{id}/segment`
  becomes `PUT`; `/contacts/erasures` becomes `DELETE /contacts/{contactId}`, `POST /privacy-erasures`
  and `DELETE /visitors/{visitorId}`; `/contacts/exports` becomes `/contacts/{contactId}/data-exports`
  and `/privacy-data-exports`; `POST /engagement-tracking-consents` becomes
  `/engagement-tracking-grants` and `/engagement-tracking-refusals` (the list stays);
  `/destinations/lookup` becomes `/destination-lookups`; `/unsubscribes/lift` becomes
  `/unsubscribe-lifts`; `/emails/lint` becomes `/email-lint-reports`; `/auth/me` and `/auth/tokens`
  become `/me` and `/tokens`; `/auth/tokens/bootstrap` becomes `/initial-tokens`.
- `/site` under a Workspace: `/workspaces/{workspaceId}/delete` becomes `DELETE /workspaces/{workspaceId}`;
  `/workspaces/deleted` and `…/deleted/{id}/restore` become `GET /workspace-deletions` and
  `DELETE /workspace-deletions/{workspaceId}`; `…/leave` becomes `DELETE …/membership`;
  `…/account-link` becomes `…/account-link-tokens`; `…/captured-messages/all` becomes
  `DELETE …/captured-messages`; `…/contacts/lookup` becomes `…/privacy-lookups`; `…/contacts/erase`
  becomes `…/privacy-erasures`; `…/contacts/export` becomes `…/contacts/{contactId}/data-exports` and
  `…/privacy-data-exports`; `…/contact-exports[/{token}]` becomes `…/csv-exports[/{token}]`;
  `…/contacts/{contactId}/engagement-tracking` becomes `…/engagement-tracking-grants` and
  `…/engagement-tracking-refusals`; `…/contacts/{contactId}/tags/{name}` becomes `{tagId}`;
  `…/events/contact-timeline` becomes `…/contacts/{contactId}/timeline`; `…/connection-oauth/start`
  and `…/complete` become `…/oauth-attempts` and `…/oauth-attempt-completions`; the Connection
  operations as on `/api`; `…/email-preview`, `…/sms-preview` and `…/telegram-preview` become plural;
  `…/automations/unknown-path` becomes `…/unknown-path-checks`; `…/automations/dry-run-http-step`
  becomes `…/http-step-previews`; `…/rules/{id}/dry-run` becomes `…/firing-previews`;
  `…/automations/{automationId}/enrollments/{enrollmentId}` becomes `…/enrollments/{enrollmentId}`;
  `…/broadcasts/<channel>…` becomes `…/<channel>-broadcasts…`; `…/broadcasts/outside-window` becomes
  `…/sending-window-forecasts`; `…/event-sources/{platform}/inputs/{inputId}…` becomes
  `…/event-source-inputs/{inputId}…` (create and list stay under the platform), its two `PATCH`es
  become one `PUT`, its Key operations become `GET`, `POST …/keys`, `POST …/key-rotations`,
  `DELETE …/keys/{keyId}` and `DELETE …/keys`; `…/segments/{segmentId}/erasure…` becomes
  `GET …/erasure-preview`, `POST …/segments/{segmentId}/erasures`, and `GET` and `POST`
  `…/segment-erasures/{erasureId}[/stop]`; `…/report-link` becomes `…/report-links`;
  `PATCH …/sending-domains/{id}` becomes `PUT`; `…/timezone` becomes a field of the General form's
  singleton; `…/tracker-consent`, `…/link-identity`, `…/engagement-tracking-default` and
  `…/second-factor-requirement` gain their `GET`; `…/confirmed-opt-in` and `…/confirmation-email`
  become one singleton; `…/consent-statement` becomes `…/consent-statements`;
  `/preferences/{token}/tracking-*` becomes `…/engagement-tracking-*`.
- `/site` without a Workspace: `/auth/login` and `/auth/logout` become `POST` and `DELETE /session`;
  `/auth/second-factor` becomes `/session/second-factor`; `/auth/passkey[/finish]` becomes
  `/session/passkey-challenge` and `/session/passkey`; `/auth/signin-providers` and
  `/auth/signin/{provider}/start|callback` become `/sign-in-providers[/{provider}/authorization|callback]`;
  `/auth/signin-pending[/decline]` becomes `GET /pending-sign-up`, `POST …/accept` and `POST …/decline`;
  `/auth/sign-up` becomes `/sign-ups`; `/auth/resend-verification` becomes `/verification-emails`;
  `/auth/verify-email` becomes `/email-verifications`; `/auth/forgot-password` and
  `/auth/reset-password` become `/password-resets` and `PUT /password`; `/me/email-change`,
  `/auth/confirm-email-change` and `/auth/undo-email-change` become `/me/email-changes`,
  `/email-change-confirmations` and `/email-change-reversals`; `/auth/signin-not-me` becomes
  `/linked-identity-revocations`; `/me/delete` and `/me/delete/link` become `DELETE /me` and
  `/me/deletion-links`; `/me/identities/link` becomes `/me/identity-links`;
  `/me/passkeys/registration[/finish]` becomes `/me/passkey-challenge` and `POST /me/passkeys`;
  `/me/passkeys/check[/finish]` becomes `/me/passkey-check-challenge` and `/me/passkey-checks`;
  `/me/second-factor/disable` becomes `DELETE /me/second-factor`; `/me/sign-out-everywhere` becomes
  `DELETE /me/sessions`; `/me/signup-survey` becomes `/me/sign-up-survey-answers`; `/signup-items`
  becomes `/sign-up-items`; `PUT /me/optional-consents/{key}` accepts and `DELETE` withdraws.
- `/staff` and Enterprise staff: `/staff/auth/login|logout|second-factor` become
  `/staff/session[/second-factor]`; `/staff/auth/activation/inspect|start|confirm` become
  `/staff/activation-lookups`, `/staff/activations` and `/staff/activation-confirmations`;
  `PUT …/queues/{name}/pause|resume` becomes `POST …/queues/{queueName}/pause|resume`;
  `/staff/signup-items/order` becomes `/staff/sign-up-item-order`; `signup-items` and `signup-survey`
  become `sign-up-items` and `sign-up-survey`; `POST /staff/me/password` becomes `PUT`;
  `/staff/instance/sign-up` and `/telemetry` gain their `GET`.
- `/forms`: `/forms/submit` becomes `/forms/submissions`; `/forms/audience` becomes
  `/forms/audience-grants` and `/forms/audience-refusals`. `/collect` and `/service` keep their paths.
- Console pages: `broadcasts/<channel>/$broadcastId/edit|report` becomes
  `<channel>-broadcasts/$broadcastId/edit|report`; `contacts/import` becomes `contacts/imports/new`;
  `settings/data-sources/platforms/$platform/$inputId` becomes `…/platforms/$platform/inputs/$inputId`;
  `settings/data-sources/connect-store/$providerId` becomes `settings/data-sources/stores/new` with
  the Provider as a search parameter; `login`, `login/second-factor` and `console/login` become
  `sign-in`, `sign-in/second-factor` and `console/sign-in`; `signin-not-me`, `signin-pending` and
  `signup-survey` become `sign-in-not-me`, `sign-up/pending` and `sign-up/survey`;
  `console/signup-items…` becomes `console/sign-up-items…`. `rules/new`, `segments/new` and
  `templates/new` stay (ADR 0305).

Operation names follow the new paths (`connections_pause`, `connections_resume`), and the MCP tools
projected from `/api` (ADR 0016) are renamed with them.

### Checks

Switched on as the last step: `check:openapi` fails a path parameter named `id`, a query parameter
named `email`, `address`, `phone` or `token`, an operation with more than one 2xx response, and, in
the external ruleset, a `PUT` other than the one allowed form: it sets a value that can be absent, a
sub-resource whose last path segment is static (not a `{param}`) and whose path also has `GET` and
`DELETE`. A `PUT` on a path that ends in a parameter (a resource addressed by its id) fails. The
rules are in `vacuum.urls.yaml` and `vacuum.external.yaml`; the two custom ones (one 2xx response,
the `PUT` form) are functions in `vacuum-functions/`, the rest vacuum's built-in ones, and
`mise/testdata/url-rules.openapi.json` holds one violation per rule for
`mise/scripts/check-openapi-urls.test.ts`;
the check task refuses `@sharedRoute` under `typespec/`. A verb or pseudo-id segment and a
hand-written `@route` without its reason are left to review, since a check would be a guess.

## Considered Options

- **`QUERY` for lookups**: right by RFC 10008, but TypeSpec and ogen do not emit it yet; `POST` on a
  noun until they do.
- **A check for verb and pseudo-id segments**: rejected, a check would be a guess; review holds them.
- **Keeping old paths as aliases or redirects**: rejected, the project is greenfield.

## Consequences

- The order of authority for `/api` stays ADR 0222's: the IETF documents, then Stripe's practice, then
  Zalando's guidelines. Stripe confirms the transition form (`POST /v1/payment_intents/{id}/confirm`,
  `/cancel`, `/capture`).
- Every caller changes with its path: handlers, the Node SDK, the MCP projection, the console, the
  end-to-end suite and the documentation site.
- The paths in links already sent in mail keep theirs (ADR 0036); `/collect` and `/service` keep theirs.

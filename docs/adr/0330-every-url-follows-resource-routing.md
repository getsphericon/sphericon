---
# prettier-ignore
build: [3376, 3377, 3378, 3379, 3380, 3381, 3382, 3383, 3384, 3385, 3386, 3387, 3388, 3389, 3390, 3391]
---

# Every URL follows resource routing

## Context

An integrator cannot predict a URL from the thing it acts on. A pause is `POST …/set-pause` with a
boolean, a delete is `POST …/delete`, a clear-all is `DELETE …/all`, a deleted Workspace lives under
`/workspaces/deleted`, one URL is several operations chosen by a body field or by "exactly one of",
some answer two success statuses, a person's address rides in a query string where proxies and traces
log it, one resource is `{id}` at one level and `{contactId}` at the next, and sign-in is spelled
`login`, `signin` and `sign-up` side by side. About 160 operations use TypeSpec's resource routing,
the rest hand-written `@route` paths, and nothing checks either. Decided in getsphericon/sphericon#3374.

## Decision

Every contract (`/api`, the console's `/ui`, the Staff console's `/ui-staff`, Enterprise staff, `/service`, `/forms`) and every console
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
  `/api` updates with `PATCH` (ADR 0222), `/ui` with `PUT` (ADR 0206). The one `PUT` on `/api`
  sets a value that can be absent, a sub-resource such as a Connection's order subscription or a
  Broadcast's segment; a resource addressed by its id is never replaced there.
- **A calculation** that stores nothing is `POST` on the noun it computes and answers `200`
  (an **HTTP step preview**, a **Firing preview**, an email preview, a sending window forecast).
- **A relation is a child of its owner**; an identity is never a query parameter of a flat path.
- **No personal data in a URL** (RFC 9110 section 17.9): an address or a phone number travels in a
  body; a lookup by Destination is `POST` on a noun (the `QUERY` method, RFC 10008, waits for
  TypeSpec and ogen). A token appears in a path only on a link a browser follows from a mail or a
  one-time download: the confirmation, preference, invitation and join links and the CSV export's and
  Contact import report's downloads, which stay on `/ui` and keep their paths (ADR 0036).
- **Singletons** are readable and writable at one address; a settings singleton serves one form of the
  console, never a whole screen, since a screen holds several forms with their own Save, permission
  and history (ADR 0305, ADR 0297).
- **Parameter names and depth**: every resource is `{<singular>Id}` wherever it appears, set by its
  `@key`; a number that orders the children of one parent keeps a name that says so
  (`{segmentVersionNumber}`, ADR 0344). Below the tenant prefix (`/workspaces/{workspaceId}` on `/ui`) a path holds at most one
  parent collection; a child with a globally unique id is also addressed on its own, its list staying
  under the parent. This applies to the contracts; a console page's URL follows the Settings
  navigation and its breadcrumbs.
- **Auth is a session resource** on `/ui` and `/ui-staff`: sign-in creates the session, sign-out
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
- **`/ui` and `/api` share the grammar, not the tail**: `/ui` paths are chosen on their own under
  the same rules, and its bodies stay those of ADRs 0206 and 0305. Broadcasts are per Channel on both,
  as `…/<channel>-broadcasts/{broadcastId}`.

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

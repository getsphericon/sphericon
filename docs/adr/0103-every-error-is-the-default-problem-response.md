---
status: accepted
---

# Every error is the default Problem response

> **Amended by [[0344-the-external-api-finishes-resource-routing]]:** on `/api`, every operation also
> declares `429`, and `412` and `428` where it takes `If-Match`, each with the one problem body.

> **Amended by [[0332-the-site-contract-follows-the-task]].**
> The site keeps one default error response and gives it a form-ready JSON body.

> **Amended by [[0222-the-external-api-follows-http-standards-then-stripes-practice]]:** every problem carries a `code`
> from one catalog, and its field errors are a list of `{ pointer, code, detail }`; a 429 carries
> `RateLimit` and `RateLimit-Policy` in place of `X-RateLimit-*`.

> **Amended by [[0148-a-request-body-is-a-closed-object]]:**
> a property a request body does not declare is a decoding error, a 400 naming its path.

Each operation of the contract listed its error answers one status at a time (`| BadRequestProblem
| NotFoundProblem | UnprocessableEntityProblem …`, about 1,100 of them), and ogen made each listed
status a member of a per-operation sum type (`SiteContactsGetRes`). The Go side used none of those
members: a handler returned the module's error and the server's error handler wrote the problem
(review rule 15), so every handler wrapped its success in the sum (`return &res, nil`) and every
test unwrapped it again (`res.(*siteapi.SiteContactResource)`, close to 900 times). The generated
packages carried a type, an encoder and a decoder per listed status. The lists were also not the
truth: any operation could answer a 401, a 429 or a 500 it did not list.

## Decisions

- **Every operation declares one error response, `Problem`, as its `default`** (`common/errors.tsp`:
  an `@error` model with no status code, its body the one `ProblemDetails`). A refused removal's
  `usedBy` and a refused User deletion's `workspaces` are optional members of that body, not
  models of their own. No operation lists an error status.
- **ogen reduces it to one error type per surface** (`ogen.yml`, `convenient_errors: on`, which
  fails the generation when an operation lacks the response). A handler returns its success type
  and an error, or only an error when it answers no body; a client returns the same.
- **The answer is decided once, in `internal/problem`**, for every surface: each surface's
  Handler `NewError` calls `problem.Site`, `problem.External` and their kin, which map the error to
  a status and the site's `ProblemDetails` (`problem.Of`) and convert it to the surface's own type
  (goverter, `internal/problem/mapping`). The server's error handler, which ogen still calls for a
  request it cannot decode, answers through the same `problem.Of`. An answer no refusal kind gives
  (the 402 of a missing Enterprise license) is a `problem.Error` the handler returns.
- **A refusal's kind is its status, and its code is carried apart.** A module's sentinel
  (`validation.RefusalError`) has one kind per status (refused 422, not found 404, conflict 409,
  denied 403, unauthorized 401, an invalid reference 400, incomplete 428, unlicensed 402) and may be
  marked with a code (`Coded`), what a client tells apart within a status (`revision_changed` among
  the 409s). The codes are the contract's `ProblemCode` enum, which `tools/scopegen` generates into
  the kernel (`validation.Code`), so a module names no surface's type and a code the contract lacks
  does not compile. `internal/api/problem` derives the status from the kind and copies the code, in
  one place.
- **The rate limit headers are not in the contract.** A 429 still carries `Retry-After` and the
  `X-RateLimit-*` headers, and its body `retryAfter`; the `default` response cannot declare headers
  every other answer lacks.

## Consequences

- The OpenAPI documents no longer say which statuses an operation answers; the operations'
  descriptions say it where a client must branch (a 409 of a refused removal), and the problem's
  `status` and `code` say it on the wire. The TypeScript clients type every error as
  `ProblemDetails`, as `src/utils/apiErrors.ts` already read them.
- `tsp compile` checks that every operation returns `| Problem` (`@everyOperationDeclares("problem")`
  on each surface whose server is generated here) instead of its 400.
- A test reads a refusal with `testhelper.SiteRefusal` (and its kin), which checks the status and
  returns the problem.

## Considered options

- **A helper that unwraps the sum in tests, contract unchanged.** It removed the test lines and
  left the handlers' wrapping, the generated types and the lists that were not the truth.
- **Listing the statuses beside `default`.** ogen keeps a sum member for each listed status, so the
  sum types came back.

# Every error is the default Problem response

Each operation of the contract listed its error answers one status at a time (`| BadRequestProblem
| NotFoundProblem | UnprocessableEntityProblem …`, about 1,100 of them), and ogen made each listed
status a member of a per-operation sum type (`SiteContactsGetRes`). The Go side used none of those
members: a handler returned the module's error and the server's error handler wrote the problem
(review rule 15), so every handler wrapped its success in the sum (`return &res, nil`) and every
test unwrapped it again (`res.(*siteapi.SiteContactResource)`, close to 900 times). The generated
packages carried a type, an encoder and a decoder per listed status. The lists were also not the
truth: any operation could answer a 401, a 429 or a 500 it did not list.

## Decisions

- **Every operation declares its surface's one error response as its `default`**: an `@error` model with no
  status code. Each surface owns the body ([[0331-each-surface-owns-its-transport-contract]]): `/api` answers
  Problem Details with a `code` from one catalog and field errors as a list of `{ pointer, code, detail }`
  ([[0222-the-external-api-follows-http-standards-then-stripes-practice]]), and `/site` a JSON the console's
  form takes as it is ([[0332-the-site-contract-follows-the-task]]). A refused removal's `usedBy` and a refused
  User deletion's `workspaces` are optional members of that body, not models of their own.
- **No operation lists an error status by hand.** On `/api` the compiler adds the statuses a client handles
  apart, each with the one problem body: `429` on every operation, `412` and `428` where it takes `If-Match`
  ([[0344-the-external-api-finishes-resource-routing]]). An SDK gets a class or a case for a declared status
  only. The server is generated from a contract without them, so its handlers keep the one error.
- **ogen reduces it to one error type per surface** (`ogen.yml`, `convenient_errors: on`, which
  fails the generation when an operation lacks the response). A handler returns its success type
  and an error, or only an error when it answers no body; a client returns the same.
- **The answer is decided once, in one package**, for every surface: it maps the error to a status, a code and a
  detail, and each surface's `NewError` converts that to its own type. The server's error handler, which ogen
  still calls for a request it cannot decode, answers through the same package. A property a request body does
  not declare is such a request: a 400 that names its path ([[0148-a-request-body-is-a-closed-object]]). An
  answer no refusal kind gives is an error the handler returns.
- **A refusal's kind is its status, and its code is carried apart.** A module's sentinel
  (`validation.RefusalError`) has one kind per status (a refused input 400, not found 404, conflict 409, denied
  403, unauthorized 401 and their kin) and may be marked with a code (`Coded`), what a client tells apart within
  a status (`postal_address_required` among the 409s). The codes are the contract's `ProblemCode` enum, which
  `tools/scopegen` generates into the kernel (`validation.Code`), so a module names no surface's type and a code
  the contract lacks does not compile.
- **A 429 carries `Retry-After`, `RateLimit` and `RateLimit-Policy`** (ADR 0222).

## Consequences

- But for the statuses derived on `/api`, the OpenAPI documents do not say which statuses an operation answers;
  the operations' descriptions say it where a client must branch (a 409 of a refused removal), and the status
  and `code` say it on the wire.
- `tsp compile` checks that every operation returns its surface's error (`@everyOperationDeclares("problem")`).
- A test reads a refusal with `testhelper.SiteRefusal` (and its kin), which checks the status and
  returns the problem.

## Considered options

- **A helper that unwraps the sum in tests, contract unchanged.** It removed the test lines and
  left the handlers' wrapping, the generated types and the lists that were not the truth.
- **Listing the statuses beside `default`.** ogen keeps a sum member for each listed status, so the sum types
  came back. Beside `default`, a list kept by hand also drifts from the code (ADR 0344).

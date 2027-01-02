# Codegen pipeline

The diagram, goverter and the generated-versus-hand-written rules. The list of generated files,
never edited by hand, is [`.gitattributes`](../../.gitattributes) (`linguist-generated`).

```
typespec/{site,external,collect,forms,staff,telemetry}   ──tsp compile──▶  openapi/*.openapi.json
  openapi/site      ──ogen──▶ gen/site       (Go server)
  openapi/site      ──Orval──▶ src/generated/site-orval (Fetch, React Query, Zod and MSW)
  openapi/site      ──Orval──▶ libs/email-editor/editor/src/generated (EmailBlock and MessageStyle with their value types)
  openapi/external  ──ogen──▶ gen/external    (Go server, `ogen.external.yml`; its document embedded as `externalapi.SpecJSON`, which MCP projects)
  openapi/external  ──ogen, Kiota, Orval──▶ the server SDKs, each in its own repository, from the contract of a release (ADR 0385); `check:sdks` runs the generators here
  openapi/collect   ──ogen──▶ gen/collect     (Go server)  ──Orval──▶ packages/analytics/src/generated/collect (Fetch client and models)
  openapi/forms     ──ogen──▶ gen/forms      (Go server)   ──Orval──▶ packages/analytics/src/generated/forms (Fetch client and models)
  openapi/staff  ──ogen──▶ gen/staff    (Go server, core)  ──Orval──▶ src/generated/staff-orval (TS client + react-query + zod)
  openapi/telemetry ──ogen──▶ gen/telemetry   (Go client only, `ogen.telemetry.yml`; its document embedded as `telemetryapi.SpecJSON`, checked by `internal/telemetryschema`)
src/routes/**       ──tsr generate──▶ src/edition/routeTree.gen.ts   (TanStack Router file-based route tree)
src/edition/routeTree.gen.ts (`FileRoutesByTo`)  ──tools/pagegen──▶ internal/kernel/pagelinks/pages_gen.go (a link function per page of the app, named after its path, which the Instance's mails and redirects call)
internal/kernel/paths (server-rendered pages linked from the SPA) ──tools/pagegen──▶ src/generated/serverPages.ts
ent/schema/*.go     ──entc──▶ ent/*           (Go ORM)
ent/schema/*.go + ent/template/*.tmpl  ──entc + internal/entgen──▶ ent/scoped/*.go (the scoped client, a package above ent: `scoped.New(client, ws)`), ent/author.go and ent/versioned.go (what its entities read back: `Record`, `LiveVersion`), ent/kinds.go (the manifest of kinds), ent/roles.go (the manifest of roles), ent/stateform.go, ent/revision.go, ent/unchanged.go (ent.IfChanged, the condition the Revision hook puts on an update)
ent + gen/{site,external,staff}  ──goverter (tools/goverter)──▶ internal/api/{site,external,staff}/resources/converter_gen.go
refusal members + each surface’s gen/* ──goverter──▶ the surface’s error mapping package (Problem Details)
gen/{site,external,staff,collect} request bodies  ──goverter──▶ internal/api/{site,external,staff,collect}/resources/inputs_gen.go  (`Inputs`: bodies to module inputs, updates as internal/kernel/patch fields)
openapi/external (`x-required-scopes` per operation, from `@requiresScopes`) ──tools/scopegen──▶ internal/api/external/external_scopes_gen.go (`ExternalOperationScopes`)
openapi/external (`x-required-permissions` from `@requiresPermissions`, optional per operation: what an Agent connection's User must hold) ──tools/scopegen──▶ internal/api/external/external_permissions_gen.go (`ExternalOperationPermissions`)
openapi/site (`x-required-permissions`, `x-allowed-while-withheld`, `x-required-organization-role` per operation, from `@requiresPermissions`, `@allowedWhileWithheld`, `@requiresOrganizationRole`) ──tools/scopegen──▶ internal/api/site/access_gen.go (`operationAccess`)
openapi/staff (`x-required-permissions` per operation that takes the Staff cookie, from `@requiresStaffPermissions`, `#[]` for any signed-in Staff member; ADR 0230) ──tools/scopegen──▶ internal/api/staff/permissions_gen.go (`permissions`, read by the surface's security handler through `staffmembers.RequireOperation`)
openapi/site (`x-grant-permissions` on each grantable scope enum, from `@grantable` and `@grantedWith`) ──tools/scopegen──▶ internal/domain/identity/memberships/grant_permissions_gen.go (`GrantPermissions`)
openapi/site (`Permission` enum) ──tools/scopegen──▶ internal/domain/identity/memberships/permissions_gen.go (`Permission` and its `Perm…` constants)
openapi/external (`Effect` enum) ──tools/scopegen──▶ internal/mcpserver/effect_gen.go (the effect of each MCP tool)
tmp/core (`AuditAction` enum, typespec/core) ──tools/scopegen──▶ internal/vocabulary/auditaction/actions_gen.go (`Action`, its constants and the `Actions` list)
openapi/external (`ApiTokenScope` enum) ──tools/scopegen──▶ internal/domain/identity/apitokens/scopes_gen.go (`Scope`, its constants and the `Scopes` vocabulary)
openapi/site (`GrantableScope`, `SendScope`, `SetupScope`, `PersonalScope` enums) ──tools/scopegen──▶ internal/kernel/tokenscope/user_scopes_gen.go (each type, its constants and its list, so a core package never imports gen/site for them)
openapi/* (the request fields: every request body's properties and every operation's parameters) ──tools/scopegen──▶ internal/kernel/fieldname/fieldnames_gen.go (a constant per json name, which a refusal of a field is reported under; ast-grep `refused-field-is-a-constant`)
openapi/external (`deprecated` and `x-sunset` per operation, from `#deprecated` and `@sunset`) ──tools/scopegen──▶ internal/server/external_deprecations_gen.go (`externalDeprecations`: the days each deprecated operation answers as its `Deprecation` and `Sunset` headers, ADR 0222)
openapi/{site,staff} (`x-rate-limit` per operation, from `@rateLimited`) ──tools/scopegen──▶ internal/infra/ratelimit/{site,staff}_limits_gen.go (the ServeMux pattern of each limited operation and its `RouteLimit`)
openapi/site (the path of every GET operation) ──tools/scopegen──▶ internal/kernel/sitelinks/links_gen.go (a link function per operation a browser follows, such as a download or a provider's callback)
openapi/site (`SiteOnsiteFormDevice`, `FormVisitKind`, `SiteOnsiteFormPriority`, `SiteOnsiteFormCloseFrequency`, `SiteOnsiteFormURLMatch` enums) ──tools/scopegen──▶ internal/vocabulary/onsiteformdef/rules_gen.go (each type, its constants and its list, which the stored rules of an On-site form are read through)
openapi/external (`ErasureIdentifierKind`, `ErasureRequesterKind` enums) ──tools/scopegen──▶ internal/infra/events/contactevents/erasure_kinds_gen.go (each type and its constants, which the contact.erased event and its webhook payload carry)
typespec/core (`SystemEventAction` enum) ──tools/scopegen──▶ internal/vocabulary/systemevent/actions_gen.go (an untyped constant per System event action and the `Actions` list, which the bus registry and the ent schema's retention predicate name); the files are `scopegen.Tables`
typespec/core for Go, openapi/site for the frontend (`SystemHistoryEvent` variants and `x-system-event` policies) ──scopegen + generate-system-events.ts──▶ internal/vocabulary/systemevent/catalogue_gen.go and src/generated/systemEvents.ts (the action, Channel, filter and Erasure decisions read by Go and the frontend)
typespec/core for Go, openapi/site for the frontend (`ReservedActionPrefix` enum, the namespaces a customer's Event action may not start with) ──tools/scopegen / Orval──▶ internal/vocabulary/systemevent/reserved_gen.go and `ReservedActionPrefix` in src/generated/site-orval/models.ts (read by `ReservedAction` and `isCustomerEventAction`)
typespec/core (`ProblemCode` enum) ──tools/scopegen──▶ internal/kernel/validation/codes_gen.go (`Code`, a constant per problem code and the `Codes` list: the code a module marks its refusal with, `RefusalError.Coded`, which each surface maps to its own error code)
openapi/collect (`x-statuses`) ──tools/scopegen──▶ internal/api/collect/collecterror/status_gen.go (the generic Problem Code for each status published to trackers)
typespec/core (`x-statuses` on the `ProblemCode` enum, from `@problemStatuses`, `@status` and `@generic`) ──tools/scopegen──▶ internal/api/problem/response/status_gen.go (`statusCodes`: the generic code of each HTTP status; the one place a code's status is stated is the contract)
openapi/site (the Condition's vocabulary: `ConditionCombinator`, `ContactAttribute` and the operator enums; the discriminators of each place's entry union, each leaf's test union and the property source union) ──tools/scopegen──▶ internal/vocabulary/conditiontree/{combinator,attribute,operators,kinds}_gen.go (a type, its constants and its list per enum, and what each place and leaf admits, which `internal/domain/contacts/condition` decodes a stored Condition by)
openapi/*.openapi.json (every bound of what a client sends: the ones `boundgen.Bounds` lists, with their lengths, ranges, item counts, patterns and defaults, and the ones `boundgen.TransportOnly` names as never reaching a write; generation fails on any other) ──tools/boundgen──▶ internal/kernel/bounds/<owner>bounds/bounds_gen.go (a constant per bound and the owner that checks it, in the package of the group's first owner, ADR 0107, ADR 0264) and packages/analytics/src/bounds.gen.ts (the bounds the tracker owns, which cannot import zod)
fixtures/*.yml (`# fixture: Name` rows)  ──tools/fixturegen──▶ internal/fixtures/catalog_gen.go (named test constants)
github.com/AfterShip/email-verifier (the version go.mod pins: its disposable domains and role accounts)  ──tools/addresslistgen──▶ internal/kernel/addresscheck/lists_gen.go (the lists as string constants, made sets on the first check; the binary does not link the library, whose init fills a sync.Map on every run)
internal/kernel/i18n/locales/en.json  ──tools/i18ngen──▶ internal/kernel/i18n/ids_gen.go (one i18n.ID per message: a call can only name a message the catalog has)
config (`config.Environment`: `env` and `envDefault` tags, field doc comments)  ──envdoc (go generate ./config)──▶ docs/configuration.md (the configuration reference the docs site copies)
Go interfaces (`mise run generate:mocks` task list)  ──moq──▶ <pkg>/mocks_gen_test.go (test mocks; add an interface to the task list)
```

- **`internal/entgen` holds the rules of ent generation.** `ent/entc.go` is a thin main that runs
  `entgen.Hook` on the graph it generates: the hook classifies every entity once, by the marker each
  mixin declares in its `Annotations()` (`ent/schema/kinds.go`: Workspace-owned, archivable,
  discardable, Versioned, with a revision) and by its structure (a singleton is a whole unique index
  on `workspace_id` alone), decodes each annotation into its `ent/schema` type once, and checks the
  graph against every rule, failing the generation with all the problems at once; then it hands the
  templates of `ent/template` the classification's funcs, which have no side effects. A kind is never
  found by a column name. It does not import the generated `ent` package, so generation never depends
  on its previous output compiling.
- **The scoped client is a package of its own, `ent/scoped`**, above `ent`: Go compiles a package whole, and
  the two together took a fifth more memory than `ent` alone. A template named `scoped/<file>`
  (`ent/template/scoped/<file>.tmpl`) writes `ent/scoped/<file>.go` and names ent's types as `ent.<Type>`;
  what is a method of ent's own types (`VersionState`, `LiveVersion`, `Record`) stays in a template of
  package `ent` (`versioned.tmpl`, `author.tmpl`). `ent` never imports `ent/scoped`.
- **The scoped client keeps a write as a recipe** (`ent/template/scoped/scoped.tmpl`, ADR 0017). A wrapper
  (`<N>ScopedCreate`, `<N>ScopedUpdateOne`, `<N>ScopedDelete`, …) holds its predicates and what its
  setters set, and builds the ent builder only when the write runs, on the client of the scope it runs
  on, so that client's hooks apply from the start. Every write of an entity goes through its one
  `write<N>`: for an audited entity (ADR 0022) under an audited scope it joins or opens the
  transaction that carries the entries, reads the rows before, runs the write on that transaction's
  client, reads them after and records one entry per row whose audited fields changed (every row, for
  a Versioned definition's move: an edit of its draft changes only the version rows). The same write of an
  entity with `Authored` fields records the scope's Author in its author table when it creates a row or
  changes one of those fields (`ent/template/scoped/author.tmpl`, ADR 0132); an entity marked
  `AuthoredThrough` records it in the table of the entity its edges reach (a version on its owner, a
  version's Trigger event through the version). A template never
  touches ent's unexported fields: an ent upgrade can neither break the build there nor move a write
  out of its transaction (`TestAnAuditedWriteRunsInTheTransactionItsOpenerOpens` commits on a real
  database to catch it, for the create, updates and deletes of the registry). The verbs of an
  entity's writes are `entgen.Verbs`, by its kind: the wrappers and the Versioned definitions'
  store name a verb through the `verb` func, which fails the generation on one the entity has not
  (`TestEachKindHasTheVerbsOfItsWrites`), and the registry's `AuditActions` lists them. With the
  explicit ones (`events.ExplicitAuditActions`) they are the core's `AuditAction` enum
  (`TestAuditActionsAreWhatTheServerRecords`), from which each surface's converter maps its own, so a
  contract that lacks an action fails `generate`.
- **The manifest of kinds** (`ent/kinds.go`, `ent.Kinds`): per entity, its table and whether it is
  Workspace-owned, archivable, discardable, Versioned, with a revision and a singleton. The
  migration generator reads the Workspace-owned tables from it (`internal/infra/devdb/tenantkeys.go`),
  its owner keys (`ent.OwnerKeys`, from `schema.OwnerKey` on an edge, ADR 0250) too,
  the Revision hook the types with a revision (`internal/app/entclient`), and the scoped client's
  registry (`scoped.ScopedEntities`) carries each entity's kind and wrapper type, which the tests of
  `internal/scopedclient` choose their entities by.
- **The manifest of roles** (constants of `ent` and, for the scoped client's types, of `ent/scoped`, read by the analyzers of `tools/analyzers` through
  `go/types`): `TypeOf_<Type>` and `EntityOf_<Type>` for every exported type (what it is and the
  entity it belongs to), `RoleOf_<Type>_<Method>` (`RoleRead`, `RoleStart`, `RoleStep` or `RoleNone`)
  for every exported method a template emits and for the reads and writes ent's own methods start, and
  `SetsState_`/`ClearsState_<Type>_<Method>` for the update and upsert methods that write a machine or
  latch field. The vocabulary of both packages (`RoleStart`, `TypeWrapper`, …) and the form of a state field
  (`StateForm<Entity><Field>`) are `ent`'s alone. `ent/template/roles.tmpl` declares ent's own types (`ent/roles.go`) and `stateform.tmpl`
  their state writes; every other template declares its constants beside the type or method it emits.
  The roles of ent's own methods are the list `roles.tmpl` keeps of the reads and writes ent generates
  (the client's `Create`…`DeleteOneID`, `Query`, `Get`, an edge's `Query<Edge>`, an entity's `Update`, a
  create's `OnConflict`): after an ent upgrade that adds such a method, add it there. A template
  that adds an exported method adds its role beside it: nothing else tells the analyzers of it.
- **goverter** also maps request bodies → module inputs (`Inputs` in each surface's
  `resources/inputs.go`): an update becomes the module's patch (`internal/kernel/patch`: an absent key
  keeps, null clears, a value sets). Its extends only bind this surface's Opt types to the shared
  helpers of `internal/kernel/convert`.
- **goverter** maps ent entities → ogen resource DTOs. The `Converter` interface and its
  `// goverter:extend` helpers (ids, timestamps, optionals) are hand-written in
  each package's `resources.go`; the impl (`ConverterImpl`) is generated. Adding a DTO
  field that has no source mapping fails generation — that completeness check is the point.
  A list of resources is a list method of the `Converter` (`ContactsToResources(source
  []*ent.Contact) []…`) marked `// goverter:useEmptyOnNil:slice`, so no rows answer `[]`, never
  null; a handler does not wrap the single-item method in `lo.Map` or a loop (ast-grep rule
  `no-hand-mapped-list`). A paged list response is a page method of the `Converter` from the
  module's page (`ContactsListPage(source pagination.Page[*ent.Contact]) *…ContactsListOK`, also
  `useEmptyOnNil:slice`), named after the response, so the handler returns it and writes no
  envelope (ast-grep rule `no-hand-paged-response`). Every list pages by number (ADR 0342); a cursor
  belongs to a `/service` feed and to the `/ui-staff` job list. A feed read after a cursor is the same: the
  module builds a `pagination.CursorPage` with `pagination.Cursor(rows, limit, cursor, cursorOf)`
  from the limit+1 rows it read, and the page method (`UserFeedPage(source
  pagination.CursorPage[…]) *…UserFeedPage`) maps its items, `NextCursor` and `HasMore`; the rule
  also refuses a literal with a `NextCursor:` or `HasMore:` key. Items the handler maps itself (an
  extra per item) go through the page's `Map`/`MapErr` first and the method, taking a
  page of resources, is marked `goverter:skipCopySameType`; an unpaginated list is
  `pagination.Whole(items)`. `annotate:unmapped` writes a
  `// Field: ignore` line into the generated code for each field the converter leaves to the
  handler. The extends' bodies are the generic helpers of `internal/kernel/convert` (`Opt`, `Nil`, `OptVia`, …),
  which hold the absent-or-null rule once for every surface.
- **Enums go member by member.** `mise run generate:goverter` runs our build of goverter
  (`tools/goverter`), which adds the `value` transformer (`internal/goverterenum`): members match by
  value, as ent and the contracts name them differently. Each pair of enums is a method in the
  converter's Enums block, `// goverter:enum:transform value`; goverter then refuses a member with
  no counterpart until the method maps it (`goverter:enum:map DecisionShown @panic`). A nested enum
  field never takes a method's own transform, and goverter casts an enum whose package the
  converter's file does not import (it sees the package through ent's export data, without its
  constants), so the method is what makes the check happen. No enum
  is cast to another in a converter or handler package or in `internal/api/problem` (the refusals); an optional enum goes through `convert.OptVia` (response) or
  `convert.PtrVia` (request) and the enum method.

- **ogen's options are its features, each with its reason in the config** (`ogen.yml` for the
  server surfaces, `ogen.external.yml` for /api, `ogen.telemetry.yml`).
  `naming/camel_initialisms` gives a camelCase name Go's initialisms (`workspaceId` is
  `WorkspaceID`, `Automations_dryRunHttpStep` is `AutomationsDryRunHTTPStepOperation`);
  `internal/scopegen` names an operation's constant by the same rule (`scopegen.OgenName`), and the
  build fails where the two disagree. `server/response/validation` checks every answer against the
  contract before it is written, so a handler cannot answer what the contract forbids; the error
  goes through the Handler's `NewError` like any other. `client/request/options` and
  `client/editors` give a client per-request options and request and response editors, which the
  tests edit the wire through and the Go SDK sets `Sphericon-Version` through. The SDK and the
  Telemetry client also check a request against the contract before sending it; the surfaces'
  clients do not, since they are the tests', which send what the server must refuse.
  `server/spec` (`spec_source: raw`) embeds /api's and the Telemetry document as written.

- **Each surface owns its TypeSpec transport declarations.** Models, enums and validation scalars
  live under the owning surface alongside its operations. The shared TypeSpec library implements
  decorators and holds System event policy values. `check:surface-boundaries` resolves references and rejects cross-surface dependencies
  even when the declarations have identical shapes (ADR 0331).

- **An Edition generates its own contracts** (ADR 0400) with the core's generators. The core's generators
  read `openapi/` alone. A bound the core checks on a write is declared by a contract of the core (a Hold's by
  the `/ui` resource that shows it), and an Edition's contract must repeat its values; a field only an
  Edition's contracts take is named by hand in `internal/kernel/fieldname`.

- **Core vocabulary has a separate TypeSpec entrypoint.** `generate:scopes` compiles
  `typespec/core` into a temporary OpenAPI document for scopegen. Only the properties used by
  filters or Erasure belong there. The Site and External variants opt into an action's policy
  from `typespec/lib/system-event-policies.tsp` and supply their own history payloads. A
  surface may expose a subset of actions, Channels, uses and filters. It must preserve filter
  types, Erasure rules and reserved namespaces. Add a refusal reason in `typespec/core/refusals.tsp` and decide how each
  surface represents it. Collect maps unrecognized reasons to the generic status or field code.

- **Every operation declares one default error response for its surface.** The Site uses
  `SiteErrorResponse` (`typespec/site/errors.tsp`, ADR 0332). HTTP supplies the status. Its JSON
  body supplies form field names and messages directly, with an optional form-wide message and
  codes or structured details that Site workflows use. The external API and the other Problem
  Details surfaces each declare `Problem` under their own `transport/errors.tsp`. Their field
  errors use JSON Pointers. ogen uses `convenient_errors: on` (`ogen.yml`) to generate one error
  type for each surface. The handler returns its success type and an error. The surface maps
  classified errors to its contract through its `NewError` and middleware writers. In tests,
  use `testhelper.SiteRefusal` or the helper for the surface under test. Every success response of
  /api declares the optional `RateLimit` and `RateLimit-Policy` headers and the `Sphericon-Version`
  one (`ApiResponseHeaders`, which spreads `RateLimitHeaders` and `ApiVersionHeader`;
  `@everyOperationDeclares("rateLimitHeaders")`, ADR 0222). The published contract, the SDKs and that check
  keep them, but the server's ogen types do not: `mise run generate:ogen` builds `gen/external` from the
  contract through `openapi/ogen-server.jq`, which drops these headers, `Idempotent-Replayed` and the `412`, `428` and `429` responses (ADR 0344; the headers each has one
  writer, the middleware or the Idempotency-Key replay, never a handler; the statuses are written by `NewError`), so no converter or handler maps
  them and an answer with no other header is the bare `T` (an empty success is `error` alone). The other surfaces declare none of the three. An operation of /api that does not
  return `| ApiProblem` (the `Problem` with the version header, which the check accepts as the
  `Problem`) fails `tsp compile` (`@everyOperationDeclares("problem")` on every surface but
  the Telemetry report's, whose client alone is generated here), and ogen fails without the
  `default` response; a status code listed beside it would bring a per-operation sum type back.

- **An opaque JSON object is a shared model, never an inline `Record<unknown>`.** A field whose
  members the contract leaves open is `JsonObject` (custom fields, properties, params, a diff), in
  `common/scalars.tsp`. ogen then emits one
  Go type per surface (`JSONObject`, `OptNilJSONObject`, …), so one converter extend per type
  serves every field; an inline record would get a type, and an extend, of its own per field.

- **Each API surface owns its transport models** (ADR 0331). Declare the resource, input and
  error DTOs in the surface that uses them, even when another surface has the same fields. A
  connector maps the shared Go operation's result to its own surface. Use
  `mise run check:surface-boundaries` to check TypeSpec model dependencies and Go driver imports.
  Retire an exception by removing the dependency and then deleting its matching entry. See the
  [Topics reference](topics-reference.md) for the browser generator split and its verification.

- **Contract decorators** (ADR 0069): every `x-*` extension a Go reader depends on is written by
  a typed decorator, never by a raw `@extension`, which `tsp compile` refuses for these keys.

  | Decorator                                                                                                                                 | Extension                      | Declared in                        |
  | ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------ | ---------------------------------- |
  | `@requiresPermissions(#[Permission.…])`                                                                                                   | `x-required-permissions`       | `common/permissions.tsp`           |
  | `@requiresScopes(#[ApiTokenScope.…])`                                                                                                     | `x-required-scopes`            | `common/scopes.tsp`                |
  | `@grantable` on an enum, `@grantedWith(Permission.…)` on a member                                                                         | `x-grant-permissions`          | `common/scopes.tsp`                |
  | `@problemStatuses` on ProblemCode, `@status(<HTTP status>)` and `@generic` on a member                                                    | `x-statuses`                   | `lib/main.tsp`                     |
  | `@allowedWhileWithheld`                                                                                                                   | `x-allowed-while-withheld`     | `lib/main.tsp`                     |
  | `@requiresOrganizationRole(OrganizationRole.…)`                                                                                           | `x-required-organization-role` | `transport/organization-roles.tsp` |
  | `@ofDeletedWorkspace`                                                                                                                     | `x-of-deleted-workspace`       | `lib/main.tsp`                     |
  | `@rateLimited("login" \| "forgot_password" \| "signup" \| "human")` on an operation                                                       | `x-rate-limit`                 | `lib/main.tsp`                     |
  | `@sunset(#{ deprecated, sunset })` on a `#deprecated` operation                                                                           | `x-sunset`                     | `lib/main.tsp`                     |
  | `@untrusted`                                                                                                                              | `x-untrusted`                  | `lib/main.tsp`                     |
  | `@contactAddress` on a property of a System event                                                                                         | `x-contact-address`            | `lib/main.tsp`                     |
  | `@effect(Effect.…)`                                                                                                                       | `x-effect`                     | `external/effect.tsp`              |
  | `@effect("read")` on a Site or Staff POST                                                                                                 | `x-effect`                     | `lib/frontend.tsp`                 |
  | `@mcp(#{ hidden?, name? })`                                                                                                               | `x-mcp`                        | `lib/main.tsp`                     |
  | `@everyOperationDeclares("scopes" \| "workspacePermissions" \| "problem" \| "effect" \| "frontendReads" \| "pagination", …)` on a surface | (a check)                      | `lib/main.tsp`                     |

  A decorator typed by a contract enum is declared beside it; `lib/decorators.ts` implements them
  all and checks, in `$onValidate`, what each surface's operations must declare. `tools/scopegen`
  writes a row per operation from the OpenAPI document and keeps, as the last guard, only the
  checks without which a row would open an operation: a missing scope or Permission, and
  Permissions on a `/ui` operation of no Workspace. A withheld mark outside a Workspace lets
  nothing through, so only `tsp compile` refuses it. The OpenAPI output is what a raw `@extension`
  wrote. A new extension a Go reader depends on gets a decorator here, a fixture under
  `typespec/lib/testdata/` (`// expect-next-line: <code>` marks a statement that must fail) and a
  case in `decorators.test.ts`; `mise run test:typespec` runs them.

- **A credential is marked `@secret`**, which the OpenAPI documents write as `format: password`: a
  property, a parameter or a response header whose value is a credential or carries one (an
  Invitation's link, a `Set-Cookie` that holds a session). What the value is decides, not its name:
  when in doubt, it is a credential if whoever holds it can act or read as somebody else, which a
  Join link does not give (the person joins as themselves). A signed value is not an encrypted one,
  and is judged by what its payload holds: the sign-in flow's cookie carries an Invitation's token.
  A scalar carries the mark too (`SigningSecret`), and the items of a list or the values of a map
  need one (`RecoveryCode`, `ProviderSecret`). No map mixes credentials with plain values: of the
  fields a Provider's manifest describes, the ones its schema marks `writeOnly` go in `secrets`
  (`ProviderSecrets`), beside the plain `values`, and the server refuses a field sent in the other
  map (ADR 0307). No check finds an unmarked credential, and the mark redacts nothing in logs or
  traces.

- **A request body is a closed object** (ADR 0148). `@closedRequestBodies` on a surface's
  namespace (/ui, /api, /ui-staff) makes `$onValidate` close every model
  reachable from its request bodies, through properties, arrays, unions and a spread body:
  `additionalProperties: false`, from which ogen generates a decoder that refuses an unexpected
  field. The closing is appended to each model's decorators, so
  the copy versioning makes of /api's types is closed too. A map whose keys are data (`JsonObject`, a
  WebAuthn response) is declared `@openMap` and left open; any other map, an
  anonymous model and a model in an `extends` chain in a request body fail the compile, as none can
  be closed, and so does a raw `@extension("additionalProperties", …)` anywhere: whether a model
  takes an unknown property is decided by these two decorators alone. Responses, `/collect`,
  `/service` and the telemetry report are not closed, and a closed model a response also reaches
  fails the compile (`closed-in-response`): one schema would close the response too. Such a shape
  is a template instantiated twice, the response's model
  under its plain name and the request's as `…Input` (`ConditionOf<Node>`), a model and its
  `…Input` declared each on its own when the two differ (`EmailStep`, `EmailStepInput`), or `model
  XInput is X` for a leaf; a test that edits what it read and sends it back goes through
  the wire with `testhelper.Resend`. A `/ui` update takes the resource as read (ADR 0206):
  `@takesTheRead(Read)` on its input adds every member of the read the input does not declare (the
  id, the timestamps, what the server derives), optional and of any value (`unknown`, so no
  response model enters the closed body), and the server ignores them; a member the read lacks is
  still refused. The update of a resource the frontend reads and edits whole carries it; a member
  whose read value the update does not take (a `null` the read gives) is its area's contract change. The server
  answers an undeclared property with a 400 whose field errors name its path, an array's item by
  its index in brackets (`content.subjct`, `condition.entries[1].name`, ADR 0206). ogen's errors name the keys only, so
  `internal/api/problem/items.go` finds each item by decoding the body again with its arrays cut,
  with the request types `response.Middleware[H]` reads off the surface's `Handler`. Its fixture is
  `typespec/lib/testdata/bodies.tsp`.

- **Descriptions say what happens, not which code does it.** `$onValidate` also refuses a
  description (a doc comment, `@doc`, `@summary`, `@returns`/`@returnsDoc`, `@errors`/`@errorsDoc`)
  that names the code behind the contract: the words module, package or use case, a Go identifier
  such as `emailaddress.Parse`, a Go path or file (`internal/…`, `lookup.go`). Such a
  description goes stale when the code moves; it says what happens to the value instead, in the
  words of `GLOSSARY.md`. Its fixture is `typespec/lib/testdata/descriptions.tsp`.

- `mise run generate` — full cycle: typespec → openapi → backend (ent + ogen) → fixture catalog → configuration reference → frontend → i18n types → format.
- Partial regens, the smallest that covers the change: `generate:ent` after an `ent/schema` or
  `ent/template` edit (seconds; then `db:migration` for the migration), `generate:goverter [-- <package>]`
  after a Converter edit, `generate:ogen` after an OpenAPI change, `generate:typespec`,
  `generate:openapi`; `generate:backend` is the three Go ones. `generate:ent` runs Go with
  its json v2 experiment off (with it on, entc writes `jsontext.Value` for `json.RawMessage`, which
  `check:generated` then reports), so call it, not `go run entc.go` by hand. The other generators run
  under Go's defaults, so that they take `ent` from the build cache. A
  generated file is regenerated that way, never edited by hand.
- A renamed ent field or enum member also breaks the `// goverter:map`, `enum:map` and `ignore`
  directives that name it, and no type check reads a comment: run `generate:goverter` right after
  `generate:ent`, before the slower generators, so a stale directive fails in minutes.

### What is generated vs hand-written

The generated files are the ones [`.gitattributes`](../../.gitattributes) marks
`linguist-generated` (GitHub collapses them in diffs and leaves them out of the language stats).
All but the OpenAPI documents carry a header (`// Code generated … DO NOT EDIT.`, or
`// @ts-nocheck` on the frontend).
`check:generated-marks` (`mise/scripts/check-generated.ts`, part of `mise run check`) fails on a file with
the header that no pattern marks and on a pattern that matches no file. Generated code lives in
dedicated dirs (`gen/`, `ent/`, `openapi/`, the `generated/` dirs); `internal/` is
hand-written but for the `*_gen.go` and `*_gen_test.go` files and the tracker scripts `t.js`, `display.js` and `solver.js` of
`internal/server/assets/`. `generate` does not build those three: `mise run build:tracker` does, and
`mise run check:tracker`, which CI runs on every pull request, fails when a committed one differs from its build.

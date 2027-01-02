# Coding standards

How the repo does things: mechanics, tools and conventions. The rules a change is reviewed against
are in `REVIEW.md`: read it too, and do not restate a rule here. How the repo is
built, run and generated is in `AGENTS.md`; the vocabulary is in `GLOSSARY.md`.

## Code shape

- **Getting data is separate from using it.** Read the value into a named variable on its own
  line, then use it: never an assertion, argument or condition that holds a query, a call chain or
  a computation. In production code, read the rows before the condition or return that uses them.
  A test that fails then shows which step produced the wrong value. In Go tests,
  `read-before-go-assertion` flags a helper that takes `t` inside an assertion.
- **Tests select the entities they expect.** Across Go, frontend and SDK tests, select
  a record by its identity and check its fields. For a list, compare the returned records or IDs
  with the expected collection, preserving order when significant. For deletion, look up the
  deleted identity and check the missing result. For requests to an outside party, compare the
  requests its stub received (review rule 11). A row count, collection length, call count or
  before/after delta cannot establish which entity changed. The same rule applies to a quantity saved in a variable
  or returned by a helper. A count returned as the operation's public result, such as a Segment's
  audience size, may itself be asserted, against the figure the fixtures give, over the test's own
  fixture scope (review rule 11). A fuzz target has no
  expected entity, so a bound on the size of what the input produced is a property it may assert.
  The `no-go-quantity-assertions` and `no-ts-quantity-assertions` rules enforce these checks.
  In Go, `weakassert` reads what those rules cannot see by syntax: a testify `Greater`,
  `GreaterOrEqual`, `Less` or `LessOrEqual` whose operand is named like a count (`Count`, `Total`, `Len`:
  `page.TotalItems`, `sentCount`), and an `Equal` of a difference of such values (`after - before`). A bound
  or a delta that is the fact under test carries `// weak assert: <why>` on the line above or trailing.
- **Tests are in English**, across Go, frontend and SDK tests: names, data, expected text and
  comments. A test of another language reads the text it expects from that language's translation
  (`locales/es/translation.json`), it never spells it out, and one language stands for them all. A
  test of characters outside ASCII takes an accented Latin letter or a symbol (`é`, `bücher.example`, `☃`).
  A Go test reads that translation with `i18n.TIn(i18n.Spanish, …)`. `tests-are-in-english` and
  `go-tests-are-in-english` (ast-grep) refuse Cyrillic in the frontend's tests and in Go's.
- **A test joins no URL by hand.** A request goes through the generated client; any other address comes from
  `paths`, `pagelinks`, `sitelinks` or `apilinks` through `applink`, and a link in a message is read with
  `testhelper.LinkTo` or `TextLinkTo`. On the frontend a page's address is `routePath(route, params)`, with
  `withSearch` for its search, and an operation's the generated `get…Url`.
- **A test joins no JSON by hand.** A request and an answer are the generated types; a body no contract describes
  (a customer's HTTP template, a Provider's answer) is marshaled from a Go value, a raw string property is
  `testhelper.JSONString`, and a body is decoded before it is compared (`testhelper.JSONValuesOf` reads one key at
  any depth). Only a test of the exact bytes compares a string.
  A body that differs from a built one is built with the difference, or changed with `testhelper.EditJSON`: a
  `strings.Replace` that finds nothing changes nothing, and the test goes on with the wrong body.
- **A test names the error it expects**: `ErrorIs` for a sentinel, `ErrorAs` for a type, `ErrorContains` for
  the words that tell this refusal from another. A bare `Error` passes on any failure, a broken fixture's
  too. Where any error is the fact (whatever a closed database answers), it carries `// weak assert: <why>`
  (`weakassert`).
- **No error is dropped silently, and `_ =` is not a way to drop one** (`errcheck` runs with
  `check-blank`). Handle it; for the step after the work is done (closing a connection, shutting
  a server down, removing a temporary file) call `internal/kernel/cleanup`, which logs it. The functions
  whose error nobody can act on (terminal output, a response body that was only read, the rollback
  of a committed transaction) are listed with their reason under `errcheck` in `.golangci.yml`.
- **An error is the standard library's: `fmt.Errorf("<operation>: %w", err)`, `errors.Is`,
  `errors.AsType` and `errors.Join`; no error library.** The wrap prefix names the operation, which is
  all a log line needs: a stack taken where the error is wrapped is not where it arose, so it would
  need a wrap at every source (ent, pgx, river) to help. A caller that branches takes a sentinel
  (it only matches a condition) or a typed error (it needs the data), such as
  `validation.FieldsError` for a form a domain module refused.
- **Handle absence before converting a pointer to an interface.** A nil
  `*validation.FieldsError` returned as an `error` makes `err != nil` true. Follow
  [`validation.Labels.Fields`](internal/kernel/validation/fields.go) and return `nil` explicitly
  on success. Callers can then use the usual error check.
- **A link the Instance hands out is built from the route it leads to, never joined from strings.**
  A page of the app is the generated function of `internal/kernel/pagelinks` (from
  `src/edition/routeTree.gen.ts`); an operation of `/ui` is the generated function of
  `internal/kernel/sitelinks` (from the contract); a route the server registers on a `ServeMux` is
  an `applink.Endpoint`, whose `Pattern` registers the handler and whose `Link` builds the link (the
  link surface and the hooks are in `paths`).
  `Link.On` makes a link absolute on an `origin.Origin`, which the configuration parses once.
- **Narrowing an integer to the contract's `int32` goes through `narrow.Int32`**
  (`internal/kernel/narrow`), which caps at the bounds instead of wrapping.
- **A change to a field in an Audit entry's diff is `events.Change(from, to)` or
  `events.Became(to)`, or `events.ChangeOf(from, to)` for an optional field (a nil pointer is no
  value)**, keyed by the ent field constant (`membership.FieldRole`), or by a named constant when no
  column holds the value (`workspaces.DiffDeleted`), never a literal (ast-grep
  `audit-diff-key-is-a-constant`).

## Go package design

- **Trace a blocked import to the field, type or call that needs it (rule 5).** When Go reports
  a cycle or easement rejects an import, check the parameter and result types too. If the caller
  already knows the required value or can obtain it in the same transaction, pass the value.
  [Workspace creation](internal/usecase/workspaceview/creation.go) reads the starting Send cap
  and passes it in `memberships.CreateWorkspaceInput.SendCap`. The lookup stays out of
  `memberships`, which still checks that the creator is Verified.
- **Isolate the step that needs both packages (rule 5).** A Template's
  [lint check](internal/domain/content/emailtemplates/emailtemplates.go) already reads the Brand
  kit. Having `brandkits` call `emailtemplates` to create starter Templates on the first save would
  close the cycle. The [`brandkitsaving` use case](internal/usecase/brandkitsaving/brandkitsaving.go)
  coordinates both writes in one transaction. Use the
  [placement criteria](docs/architecture/use-cases.md#operation-placement-and-call-contract)
  to decide who owns the operation.
- **Before extracting a helper, ask what must change together (rule 6).** A change to Email case
  applies to every stored address, so they all go through
  [`emailaddress.Parse`](internal/vocabulary/emailaddress/emailaddress.go). Two functions that convert
  domains to ASCII can have independent rules. `Parse` uses `idna.Lookup` for the domain in an
  address. [`domainname.Normalize`](internal/vocabulary/domainname/domainname.go) uses
  `idna.Registration` to check a domain for registration (ADR 0244).
- **Review the exports from the caller's side.** After moving an operation, run `go doc -all` on
  each affected package, for example `go doc -all ./internal/usecase/brandkitsaving`. Check which
  production callers still need each exported step. When the last outside caller moves into the
  package, unexport the step and test it through the operation (rule 11). Both `Save` and
  `RecreateStarterTemplates` use the private helper `createStarters`.
- **Give a value type a defined zero value.** When a type represents a closed set of states, keep
  the representation private and expose operations that produce the valid states.
  [`patch.Field`](internal/kernel/patch/patch.go) uses the zero value to keep the stored field.
  `Set` supplies a replacement and `Clear` explicitly removes it.

## Performance changes

- **Measure the operation the change is meant to improve.** Record the workload and the metric
  that matters at that scale. Compare before and after under the same conditions. If a benchmark
  measures a helper, use its cost and call volume to explain the expected effect on the
  operation.

## Project checks

Two kinds of check run in `mise run check`, chosen by what the rule needs (`REVIEW.md`).

- **Syntax only: an ast-grep rule** (`ast-grep/rules`, tests in `ast-grep/tests`, run by `mise run check:ast`).
  `ast-grep test` gives its cases no path, so a rule's `files` and `ignores` are tested by a path
  test, `ast-grep/path-tests/<rule>.json`: one piece of code, the paths where the rule must flag it
  and the paths where it must pass. `mise/scripts/check-ast-paths.ts` writes the code at each path
  in a scratch tree and scans it, from `check:ast`.
- **Needs Go types: an analyzer of our own** (`tools/analyzers`, its own Go module). It is a
  `go/analysis` analyzer compiled into golangci-lint by `golangci-lint custom` (`.custom-gcl.yml`,
  `mise run build:lint` -> `.bin/custom-gcl`) and enabled as the linter `sphericon` in `.golangci.yml`.
  `check:go`, CI and the heavy-command wrapper all run that build, never a stock `golangci-lint`.
  The `golang.org/x/tools` and `plugin-module-register` versions in `tools/analyzers/go.mod` must be
  the ones the pinned golangci-lint uses (`build:lint` builds the golangci-lint of `mise.lock`);
  `mise run check:lint-pins` fails otherwise and prints the command that fixes it.
- **Message contract.** A finding begins with the rule number and ends with how to fix it:
  `rule <n>: <what is wrong>; fix: <what to do instead>`. Build it with `rule.Message(n, what, fix)`
  (`tools/analyzers/rule`), never by hand.
- **A check is on at once.** Run it over the repository and fix every finding in the same change; there
  is no baseline of known violations and no ignore list.
- **A finding is fixed, not silenced, whatever the linter.** Fix the code; configure a rule's own
  options when it has them. A linter's config turns a rule off only where it cannot apply, scoped
  to the paths it concerns, with the reason beside it: the exclusions of `.golangci.yml`, an
  ast-grep rule's `ignores`, `oxlint.config.ts` (`react/react-in-jsx-scope` under the automatic JSX
  runtime), `_typos.toml`, `lychee.toml`, `.betterleaks.toml`, `knip.ts`. Where a rule is wrong for
  one line (an index key on a list only read, in the server's order, where two items may be alike),
  that line alone opts out with the linter's own comment and says why; never a whole file. Where
  the linter can tell, an opt-out that silences nothing fails the check.

  | Linter        | One line opts out                                                 | A stale opt-out fails                      |
  | ------------- | ----------------------------------------------------------------- | ------------------------------------------ |
  | oxlint        | `// oxlint-disable-next-line <rule> -- <why>`                     | `reportUnusedDisableDirectives`            |
  | golangci-lint | `//nolint:<linter> // <why>`                                      | `nolintlint` (it also requires both parts) |
  | ast-grep      | `// ast-grep-ignore: <rule>`, under a comment that says why       | `--error=unused-suppression` (`check:ast`) |
  | Squawk        | `-- squawk-ignore <rule>` on the line before, under a comment why | not checked (`ent/schema/AGENTS.md`)       |
  | check:copies  | `// contractcopy-ignore-next-line -- <why>`                       | the check itself                           |

- **The Edition is checked by the same analyzers.** `tools/analyzers` also knows the packages of an Edition,
  a module of its own under the import path `…/sphericon/ee` (ADR 0400), by the roots `tools/analyzers/tier`
  names. The paths below are the core's.
- **Rule 1, `handmapper`.** A function that takes an ent entity and returns a type of a `gen/*` package
  must map through a goverter converter (it calls a `...Converter`/`...ConverterImpl` method, directly or
  through a package function that does) or be registered in the converter (`goverter:extend`, or named in
  a `goverter:map ... | helper` line). Add the mapping to the surface's `Converter` instead; test files are not checked.
  Whatever a function takes, a composite literal of a type of these packages whose elements copy a field of an ent entity
  (directly, through a conversion or a helper call, or through a loaded edge: a handler that loops over the rows a
  module returned) is a finding in the handler packages (`/collect` too) and `internal/server`; a
  value handed to a converter method, and a fact decided from a field (`u.PasswordHash != ""`), are not. Make it a
  `Converter` method (a list method for a slice), with a value the row does not hold as a `goverter:map ... | helper`
  or a `goverter:context` argument.
  The input direction is checked too: a struct literal of a module input (a struct named `...Input` of a package
  of the domain or the use case tier, `tier.IsCore`) in a handler package (`/ui`, `/api`, `/ui-staff`) is a finding. Add a method to the surface's `Inputs` (`resources/inputs.go`) and call it; a field the request does not carry (the actor) is a `goverter:ignore` with
  its reason, assigned by the handler after the call, and a value of the request outside the mapped part (a
  batch's flag on each of its Events) is a `goverter:context` argument.
  A response converter (a `goverter:converter` interface not named `...Inputs`) takes no `goverter:ignore` on any
  method (ADR 0239): goverter's check that every field is mapped then covers every resource; map the field with
  `goverter:map` (a helper, or a `goverter:context` argument for a value the row lacks). Only the input converters
  (`Inputs`, `StaffInputs`) keep it.
- **Rule 6, `check:copies` (`tools/contractcopy`, in `check`).** It reads the generated `*.openapi.json` of `openapi/`
  and fails on a hand-written copy of its values: a Go list, `case` list or TypeScript array (its
  spreads aside) or union of literals, or a TypeScript file's top-level string constants together, that
  restates an enum (all of its values, or three or more that are a quarter of a larger one),
  the `value`s of a TypeScript list of options (a Select's `data`) that restate an enum, a TypeScript
  `MAX_*`/`MIN_*`/`DEFAULT_*` constant, a `min`/`max`/`minLength`/`maxLength` (a prop or a key) or a
  request's `query: { pageSize }` equal to a declared length, range or default, a TypeScript
  interface, object type or `z.object` whose fields are exactly those of a contract schema (two or
  more; a `z.object` whose every field reads a generated `z…` schema is derived and passes), and a fixture scope (`fixtures/*.yml`, which cannot import Go) the contract does not
  declare. A shape is taken from the generated type (`Pick`, `Omit`, an indexed access), a bound from the
  generated zod (`maxPageSize`, `maxLengthOf`, `maxItemsOf` in `src/utils/bounds.ts`), or, in a package
  that cannot import zod (the tracker), from the constants `tools/boundgen` writes for it. There is no
  baseline file, and a copy has no marker: a list that is the contract's takes its values from the
  generated constants, and a display order is a rank map keyed by the generated type. A number that
  only equals one the contract declares (a sidebar's width in pixels) opts its line out (the table
  above). Typed Go `const` blocks are domain vocabulary and are not read. Tests use the generated constants
  (`externalapi.APITokenScope…`, `tokenscope.…`) or the generated zod (`zSiteMembershipRole.options`), not
  string lists.
  It also compiles the TypeSpec itself (`typespec/lib/enumcopies.ts`, since the generated OpenAPI
  cannot tell a spread from a copy): the compiler records the member a spread came from, and an `enum`
  whose hand-written members (those with no such record) repeat every member of another enum of four
  or more, with the same names and values, is a finding on the later one; `...Other` belongs there. A
  closed pair or triple that happens to agree is no copy.
- **Rule 5, `foreignrefusal` (analyzer, ADR 0107).** A module refuses in its own words: a reference
  to another package's refusal sentinel (a package-level `*validation.RefusalError`) outside
  `errors.Is` is a finding, the kernel's `validation` sentinels included, since an owner calls the
  kernel's rule function instead. An owner's subpackages (its `<module>unchecked` operations) speak
  for it, and tests are not read. A refusal a caller needs from the owner is a function of the owner
  (`users.RefuseSoleOwner`, `users.RequireVerified`); an adapter of another module's flow reports a
  verdict or a plain signal error the flow words itself (`login.Verdict`, `login.ErrNoChallenge`).
- **Rule 5, the contract's bounds in Go (`tools/boundgen`, ADR 0107).** A bound the contract declares on the
  input of a domain write (a length, a range, an item count, a pattern, a default) is checked by its owner
  against a constant generated into a package of its owner under `internal/kernel/bounds` (`contactbounds`, ADR 0264): a line of `boundgen.Bounds` names the bound,
  where the contract declares it and its owner, the ent entity whose table holds the field or the package
  that owns it when no column does. The owner checks every write through the kernel's
  `validation.Length`, `Range`, `Min`, `Items`, `MinItems` and `Pattern`; there is no Go copy of a bound, so
  `check:copies` reads no Go constant. Every bound of every OpenAPI document on
  what a client sends (a request body, a parameter, the schemas they reach) is accounted for: a line of
  `boundgen.Bounds` (lines that share a name are one bound declared in several places, such as a field
  of the site and the external input) or of `boundgen.TransportOnly`, which names a bound no write meets
  (a parameter of a read, the form of an identifier ogen parses, a report the Instance only sends) and
  says why. `mise run generate` fails and names every bound neither list accounts for, and every
  `TransportOnly` line whose bound the contract no longer declares. A write that gains a bounded field,
  or a bound the contract gains, adds its line to one of the lists.
- **Rule 6, `one-way-to-record-audit` (ast-grep).** An explicit Audit entry (one no audited write of the
  scoped client produces) is recorded only by `events.Bus.RecordAuditIn(ctx, in, entry)`, in the bus
  transaction `in` is bound to, that of the change: a call of `RecordAudit` on any receiver is a finding.
  The generated wrappers reach the same rule through `scoped.AuditPublisher`; `ent/` and `gen/` are not read.
- **Rule 5, `no-deferred-lookup-in-a-provider` (ast-grep, ADR 0102).** A provider of `internal/app`
  calls no `do.Invoke` or `do.MustInvoke` (nor their `Named`, `As` and `Struct` forms) inside a
  function literal nested in it, whatever injector or scope it reads: it looks up while it builds,
  and two modules that need each other are composed in a module or a use case above both. A provider
  here is a function that takes a `do.Injector`, a literal or a named one.
- **Rule 6, `one-csv-writer` (ast-grep).** Every CSV the app writes goes through
  `internal/kernel/csvfile` (ADR 0138), which begins the file with a UTF-8 BOM and writes a cell a
  spreadsheet would run (beginning with `=`, `+`, `-`, `@`, a tab or a carriage return) with a leading
  apostrophe: `csvfile.NewWriter` over the response a driver streams, or `csvfile.Chunks` for a module
  that yields its file (ADR 0111). A `csv.NewWriter` anywhere else is a finding; a test, which may build
  a CSV to read in, is not read.
- **Rule 6, `withdrawn-credit-through-the-predicate`, `per-recipient-from-counted-credits` and
  `per-recipient-sum-selects-counted-credits` (ast-grep).** Which credits a Revenue per recipient
  counts is one predicate, `countsPerRecipient`
  in `internal/domain/contacts/orders/perrecipient.go` (ADR 0191): a credit whose message's tracking a
  default withdrew counts in no per-recipient amount, and stays in the attributed revenue. The first
  rule refuses a read or a write of the credit's mark (`CreditedTrackingWithdrawnAt…`) outside that
  file and `MarkCreditsWithdrawn` (`attribution.go`); the second refuses a non-empty
  `orders.Counted`, `orders.PerRecipient` or `orders.MessageAmount` literal outside that file and the
  Orders module's tests, and any naming of `orders.Counted` outside the module, so every
  per-recipient amount, a cohort's and a Step's included, is summed there through
  `perRecipientAmounts`, the one sum, grouped by the key its caller chooses (an id column, or the
  credit's version and Step); the third refuses a sum in that file whose
  `ordermovement.HasOrderWith` leaves `countsPerRecipient()` out.
- **Rule 6, `checkRevenuePerRecipient` (TypeSpec) and `revenue-per-recipient-value` (ast-grep).** A
  Revenue per recipient is one model in the contract and has one reader on screen (ADR 0191). The
  contract check (`typespec/lib/decorators.ts`, run by `tsp compile`) refuses a property named for a
  per-recipient figure (`perRecipientName`) whose type is not the `RevenuePerRecipient` model, or
  the model or null, so no surface ships a bare number; the ast-grep rule refuses a read of such a
  figure's `value` in `src/` outside `RevenuePerRecipientFigure`, which formats it in the Reporting
  currency, shows a dash for null and says while the figure still accrues. Both read the same
  words, which a test of `typespec/lib` keeps in step.
- **Rule 7, a state is moved by a conditional write.** Each state-shaped field in `ent/schema` carries `schema.Machine()`, `schema.Latch()` or `schema.Attribute(reason)`, a `schema.State` (`ent/schema/state.go`, ADR 0109); the generation (`internal/entgen`) fails on a `_at` field, an enum named `status`, `state`, `<x>_status` or `<x>_state` or a bool without one, and on a machine not named after the state it tracks (an enum `<x>_state`, a moment `<x>_at`, never a bool; ADR 0243). It generates the machine and latch fields into `ent/stateform.go`, with the methods of the update and upsert builders that set or clear each (`SetsState_<Type>_<Method>`, `ClearsState_<Type>_<Method>`, the manifest of roles), and the analyzer `statemoment` reads them, never a method's name: a machine field is set or cleared only inside the `Write` of a `lifecycle.Storage{...}` literal, with a `.Where(...)` on the state it leaves (a machine constructor takes the `lifecycle.Storage` from its caller, as `newMachine` of `secondfactors` does), and a latch only inside the closure passed to `lifecycle.Latch`, conditioned on `<Field>IsNil()`, and never cleared. A lost race is `lifecycle.ErrInvalidTransition`, which the caller handles. A refusal of the state is named in the table, beside its condition (`lifecycle.Refusing(m).Unless(refused, refusal)`, or `Ignore(trigger, Refuse(refusal))` for a trigger the state has no move for, ADR 0208), and a module checks nothing the table decides; work that must run before the write decides by firing the table over a write that stores nothing (`lifecycle.Decide`). The machines move to it one module at a time: a new machine starts there, an older one moves when its module is next changed. Creation, the generated `ent` package and test code (the harness included) are not checked.
- **Rule 10, `testwrites`.** A call that starts a create, an update or a delete through ent (`Create`,
  `CreateBulk`, `MapCreateBulk`, `Update`, `UpdateOne`, `UpdateOneID`, `Delete`, `DeleteOne`, `DeleteOneID` of
  the raw client, a transaction's client or a scoped wrapper, or an entity's own `Update`: a method the manifest
  of roles gives the role Start and that returns a create, an update or a delete builder), and a call of an
  exported `Create*` of a domain or use case package, in a
  `_test.go` file needs
  `// test writes: <why the write is the operation under test>` on the line above its statement or trailing on
  its line; an empty reason is still a finding, there is no baseline file, and generated files (moq's mocks) are skipped.
  So does a write by any other path a test does not exercise as its own: a function of a domain or use case
  package other than the test's own that writes rows, an API operation other than a GET of a generated client
  (`gen/`) made from a test other than that API's handler's (`Servers` in `tools/analyzers/testwrites`; a client of a
  server outside this repository, `Outside` there, is no API of ours), and a
  helper of the harness that writes rows. Whether a function writes is a fact the analyzer derives: its body
  starts an ent write, carries one on through an interface of the scoped client (a method of `scoped.VersionedStore` the
  manifest gives the role Step, such as `CompareAndSwap`), builds a request other than a GET, or calls,
  statically, a function that writes; any other call through an interface or a function value is not
  followed, and is setup all the same (rule 10). A write through the test's own package or its own API
  made in a test function (`TestXxx`, `BenchmarkXxx`, `FuzzXxx`, `ExampleXxx`, its closures included) is
  not read, since a test exercises its own package: it too stays only when it is the operation under
  test, which the reviewer checks. The same write in a helper of the test file needs the reason, which
  says why every caller checks it.
  What counts as the operation under test is rule 10; any other test takes its rows, in the state it needs,
  from `fixtures/` (add a row, `docs/agents/go-tests.md`). The test harness (`internal/testhelper`) is read like a
  test: a helper writes a row only when that write is what its caller checks, and names that reason, and
  the test that calls it names its own.
- **Rule 11, `weakassert`.** In a `_test.go` file, a testify `assert` or `require` `Greater`, `GreaterOrEqual`,
  `Less` or `LessOrEqual` (and their `f` forms) with an operand named like a count (a call, field or variable
  whose name has the word `Count`, `Total` or `Len`), or an `Equal` or `EqualValues` with a difference
  (`after - before`) of such values, needs `// weak assert: <why a bound or a delta is the fact under test>` on
  the line above its statement or trailing on its line; an empty reason is still a finding. `len(...)` and a
  query's `Count` are `no-go-quantity-assertions`'s (ast-grep), and a fuzz target is not read. An `Error` or
  `Errorf`, which any failure passes, needs the same comment with why no particular error is the fact, or
  becomes `ErrorIs`, `ErrorAs` or `ErrorContains`.
- **Rule 10, `onerequest`.** In a `_test.go` file of a handler listed in `packages`
  (`tools/analyzers/onerequest`), a test sends one request through a generated client, and each of its subtests
  one; those its parent sends outside of subtests count for every subtest. A request in a helper of the package or
  of the harness, in a closure or in a loop counts too; the functions of a table are alternatives, one per case. A
  request built by hand over `net/http` is not read. Where the sequence is itself the rule under test (the second
  use of a spent link), the comment of the test function says why: `// request sequence: <why>`; an empty reason is
  still a finding. A handler joins `packages` in the change that gives its tests this shape.
- **Rule 5, `entityaccess`.** Only the owner writes a table (ADR 0102): `owners` in
  `tools/analyzers/entityaccess` names, for every ent entity, the package that owns its table, and a write
  to the entity from any other package is a finding, as is a write to an entity the map does not name (a
  new entity names its owner in the change that adds it; a test of the analyzer fails when the map and
  `ent/schema` differ or an owner's directory is gone, so a moved package updates the map). A write is a
  call of a method the manifest of roles says starts one: a mutation of the raw
  client, a transaction or the scoped wrappers, an upsert, a soft-delete move or a Versioned definition's
  `<N>VersionedStore` and its moves, counted once per receiver chain; a generic function instantiated with a type
  whose kind builds a write writes that type's entity where it is instantiated. The one writer besides the owner is the
  Workspace erase (`internal/usecase/workspacedeletion`, ADR 0110), which may delete or purge a
  Workspace-owned table's rows through its scoped wrapper and write nothing else. The moves of `scoped.VersionedStore` are not
  read as writes: the store is the owner's `<N>VersionedStore`, which counts in the owner, handed to `internal/domain/orchestration/versioneddefinition`. The owner
  rule does not read `ent/`, test files or `internal/testhelper` (test code); the raw-client rule below does. The fix of a finding is a
  function of the owner that makes the write, which the writer calls. An entry point (a driver of
  `tools/analyzers/tier`) does not write through ent at all: there every write is a finding worded for the
  entry point. The HTTP handlers (`tier.IsHandler`: `internal/api/site`, `external`, `collect`, `staff`,
  `oauth`, `tracking`, `hooks` and `tlsask`) do not read through ent either: a method whose role
  starts a read (a `Get`, a `Query…` method, the scoped client's `Workspace`) there is a finding, and the read is a function of the
  module that owns the entity; the other entry points may read. Nor does a handler there open a transaction
  (a method of the events bus whose callback is handed the transaction's client or a scope on it, the
  `Within…` methods): the module it calls does. The wiring, the router in
  `internal/server` included, is no entry point. The helpers the analyzers share about the generated
  package are in `tools/analyzers/entx`, which reads the manifest of roles the generator declares in
  `ent` (what each type is and the entity it belongs to, the role of each method, the state field an
  update writes; `docs/agents/codegen.md` says what it holds and how it is kept complete). A new
  generated method gets its role in the change that adds it.
  The same ownership map checks reads (ADR 0194). A domain package reads entities of its context
  and lower contexts, including infrastructure tables. Infrastructure reads its own tables. The
  Workspace row is readable at every tier. The core reaches Edition data through an Edition port.
  Workspace erase may name Workspace-owned entities of either edition when removing their rows.
  A read includes use of an entity client, query, select or group-by builder, traversal, eager
  load, predicate, ordering, field or table constant, or entity-package enum type. A signature may
  accept or return a row. The order check skips generated files and test code.
- **Rule 18, `entityaccess` (the raw client).** A Workspace-owned entity is reached through the
  `*scoped.Scoped` of its Workspace, or, where the code has no Workspace up front, through a
  `*scoped.Unscoped` (ADR 0242): a selector of one on an `*ent.Client` or an `*ent.Tx` is a finding in
  every package of the module, test code included, but the generated `ent` and `ent/scoped`. The entities are
  the manifest of kinds `ent.Kinds`, read through `entx` by a package fact of the declaring package,
  so a file that reaches `env.DB.Contact` without importing `ent` is read too, and a new entity is
  covered with nothing to declare. `*scoped.Unscoped` is built only by the wiring, the job runner, the
  bus (`events.Bus.UnscopedIn`) and the test harness (`testhelper.UnscopedOf`, `env.Unscoped`), as
  easement's `scoped.NewUnscoped` item says; a function that reaches across Workspaces takes it as its
  scope argument or from its constructor, and the packages that hold the type are the list of
  `docs/architecture/workspace-scoping.md`.
- **Rule 18, `entityupdate`.** A loaded entity carries the raw client, so its `Update()` writes past the
  Workspace scope (ADR 0017): a method that starts a write on a type the manifest calls an entity is a
  finding in every package of the module, test code and `ent/schema` included, but the generated
  `ent` package itself. Update by id through the scoped client instead: `s.Tag().UpdateOneID(id)`.
- **Rule 5, `argument-limit` (revive, ADR 0338).** Go functions and methods may take at most six
  parameters, including constructors and the context and scope. The limit covers
  `internal/testhelper` and skips `_test.go` files. Revive counts named parameters on function
  and method declarations. Review covers unnamed parameters and function literals.
- **Rule 5, `callshape`.** An operation is called one way: a use case's (ADR 0104) and a domain
  module's (ADR 0167). In a package of the use case tier (`internal/usecase`) or the domain
  tier (`internal/domain`), test files not read, the analyzer refuses, on an exported
  operation (a method that takes a `context.Context`): more than two results, a second result that is
  not `error`, named results, a `[]error` result, more than two arguments after `ctx` and the scope
  (`*scoped.Scoped`, `*scoped.WorkspaceLocked`, `*scoped.DestinationLocked`, `*scoped.Unscoped` or `*ent.Client`), a `now` argument, a `func() time.Time`
  argument and a client argument: a type with a method that takes a context, an `*http.Client` or an
  `*ent.Client` past the scope's slot (an entity or another type of the generated `ent` package is no
  client; a write through an entity is rule 18's). It refuses a constructor `New…` that takes
  functional options. A use case package may export several role types (ADR 0338). Its only
  exported functions are constructors. `New<Role>` returns `*Role` alone, and `New` may return
  `*UseCase` alone. The analyzer refuses an exported type with operations and no constructor
  and a method on a role that returns a role pointer as a builder. The result and argument
  rules above apply to every exported method of a role (a read of `time.Now` is forbidigo's,
  below). In the domain tier it refuses an exported function that takes a context
  (a constructor `New…` and a function without one are allowed) and an
  exported type with operations that no `New` or `New<Type>` returns as `*Type` alone; a module may
  have several such types. The fix is the shape the ADRs state: a dependency, a client or the clock is
  a parameter of the constructor, a third or an optional argument goes into a typed `XInput`, two
  values into a named result struct, and what became of a batch's items into `batch.Result`
  (`internal/kernel/batch`); an unchecked subpackage, a plan and its apply, and a `<module>use`
  reader take the shapes of docs/architecture/modules.md (Shapes under the call contract). An
  `io.Writer` is `nowriter`'s.
- **Rule 5, `nowriter`.** The domain and the use case tiers write to no `io.Writer` (ADR 0104, ADR 0111).
  In a package under `internal/domain` or `internal/usecase` (test files are
  not read) the analyzer refuses an `io.Writer` parameter of a function, a method, a function literal or
  a function type, and a struct field that holds one. The fix is a value or an iterator (`iter.Seq2`) the
  module or the use case returns: the command line prints a report (`internal/commandline`), and an HTTP
  handler streams an export.
- **Rule 5, `coreport`.** A port of the core has an outside party, the Edition or several
  implementations behind it (ADR 0195). In every package of the module, the wiring and the Edition
  included (test and generated files are not read), the analyzer refuses a conversion of a type of the
  domain or the use case tier to a named interface of those tiers declared in another package: a call
  argument, a return, an assignment, a value spec (`var _ I = (*T)(nil)`), a struct field, an element,
  key or value of a composite literal, a channel send and an explicit conversion `I(v)`. It allows an
  interface of the core filled by a type of an Edition, a sealed interface (one with an unexported method),
  and the interfaces several modules implement, which `shared` in `tools/analyzers/coreport` lists, each
  with its reason; a new entry there is a decision, not a fix. The fix is one of ADR 0102's moves: the
  module imports the one it asked through the port, a shared piece moves below both, or a use case
  composes the two above.
- **The tiers are stated once.** Which packages are the wiring, the drivers, the use cases and the
  domain is `tools/analyzers/tier`, which every analyzer above reads; its test checks it against the
  rows of `layers` in `easement.yml`, so a new driver or a moved tier changes both.
- **Rule 5, `driverops`.** A driver function calls one operation of the core (ADR 0111). The drivers
  are those of `tools/analyzers/tier`: the packages under `internal/api`, `internal/mcpserver`,
  `internal/jobs` and `internal/commandline`, not the wiring (`internal/server`,
  `internal/app`, `cmd/sphericon`); an operation is a call into a package of the domain or the use case tier
  that takes a `context.Context`, so reading the actor or the scope and mapping to and from the contract
  are none. The count follows the
  function's control flow: one operation on each branch of a `switch` is one per run, while two on
  one path, or one in a loop, are a finding. A function of the driver package that the driver calls
  counts its operations at the call site, so a helper hides none, and a function literal (a command's
  action, a consumer) is a driver function of its own. Test files are not read, and a package whose
  control-flow graphs are missing fails the run instead of passing unread. The fix is in the core:
  the composition moves into the domain module that owns its rule, or into a use case when it spans
  several, and the driver makes that one call.
- **Rule 5, `driverops` (the driver read rule).** A driver reads no table: a job scopes to the Workspace its args
  name (ADR 0017), and the module it calls reads the row in that scope. A call of a method the manifest of roles
  says starts a read (a `Get`, a `Query`, an edge such as `QueryWorkspace`) in a driver other than an HTTP handler
  is a finding, one per read chain; the handlers' reads are `entityaccess`'s. The fix is a function of
  the domain module that owns the rows, or a use case, which the driver calls with the row's id.
- **Rule 5, `contextapi`.** A domain package's API names no entity of a higher context (ADR 0102,
  ADR 0194). An exported function, method, variable, field (an embedded one included), interface method
  or type of a package under `internal/domain` whose parameters, results, fields or
  underlying type name an `ent` type (the entity, its edges, its query or client) is a finding when the
  owner of that entity (`owners` in `tools/analyzers/entityaccess`) sits in a context above the
  package's, in the order of `layers` in `easement.yml` (`tools/analyzers/tier`). The Workspace, which
  identity owns, and an entity owned outside the domain (the infrastructure's) never are. What is
  unexported and the test files are not read. The fix is the one of ADR 0102: take the neutral values
  the module needs and let the higher context map its row to them, or compose the two in a use case.
- **Rule 19, `closedenum`.** The closed enums are the list in `tools/analyzers/closedenum`. A `switch` whose tag is of such a type has no `default` clause and names
  every member (a constant of the type its package declares) in its cases; a map literal keyed by it
  lists every member (an empty literal is a map to fill, not a table), a literal of a named map type
  keyed by it too. Such an enum keeps its members in one `closedset.Order` (`internal/vocabulary/closedset`),
  a map literal of each member's place, from which its `Values` (the ent enum column), its full list
  and a report's `closedset.Counts` are read; it never keeps a hand-written slice the lint cannot
  check. A type declared from the enum
  (`type Medium channels.Channel`, or from such a type) is the enum too, in any package: the analyzer
  exports a fact on it where it is declared. A member is matched by its constant value, so a converted
  member names it. `exhaustive`'s `default-signifies-exhaustive` still holds for every other enum;
  this rule takes the default away for the listed ones, which `exhaustive` cannot do per type.
  Generated files are not read (goverter checks an enum mapping when it runs), nor are test files.
  The fix of a `default` is a case per member it caught, each doing what the default did (an empty
  case with a comment that says so when that is the code after the switch), and a value outside the
  set (a zero value) handled after the switch; a table that applies to some members only is a
  function with a full switch, not a padded map.
- **Rule 21, `no-channel-literal-condition` (ast-grep).** A `channel`, a `kind`, or a `.channel` or
  `.kind` of any value compared by `===`, `!==`, `==` or `!=` with `'email'`, `'sms'`,
  `'telegram'` or `'whatsapp'` is a finding when the comparison is the condition of an `if` or a ternary, reached
  through parentheses, `!`, `&&` and `||`. Like `closedenum`, it does not enter a call or a
  function literal in the condition, and a comparison in a ternary's branch, a `switch` case or a
  callback is not read: a predicate that picks the Integrations of one Channel
  (`src/pages/contacts/TelegramSection.tsx`, the Contact's Telegram card) selects and does not
  branch. Not read: a Channel's own folder (`src/pages/broadcasts/email/`, `sms/`, `telegram/`,
  `whatsapp/`),
  `src/components/conditions/` (a condition's `kind` names a Contact field, not a Channel), tests
  and generated code. A new Channel adds its contract value to the rule's literals and its folder
  to the `ignores` and the path test.
- **Rule 6, `check:providers` and `adapter-import-is-wiring` (ADR 0335).** Production code reads
  external Provider behavior from the catalog. Concrete adapter imports belong to the integrations
  module and the test harness. The source check reads the bundled catalog and checks Go,
  configuration, TypeSpec, frontend and translations before CI generates the contracts. Keep
  Channel behavior in the Channel vocabulary and take Provider settings, endpoints and setup
  copy from the adapter. Tests and fixtures may name Providers.
- **Rule 15, `no-common-refusal-in-handlers` (ast-grep).** A handler in `internal/api/site`,
  `internal/api/external` or `internal/api/staff` names no `validation.RefusalError`,
  `validation.FieldsError` or `validation.Message` and nothing of `liveuse`, and never spells `"workspace not found"`: it returns
  the module's error, and `internal/api/problem` (the surface's `NewError`) answers a module's sentinel refusal
  by its kind, which is the status alone (`validation.NotFound` 404, `validation.Refuse` 400,
  `validation.Conflict` 409, `validation.Denied` 403, `validation.Unauthorized` 401,
  `validation.InvalidReference` 400 (a mailed link that does not stand, a pending sign-up that is
  gone, a cursor never handed out), `validation.Incomplete` 428, `validation.Unlicensed` 402 (a
  capability the License does not include), `validation.Unprocessable` 422 (an `Idempotency-Key` kept for
  another request, ADR 0222: the one 422 there is)), with the code the sentinel is marked with
  (`.Coded(validation.CodeRevisionChanged)`; `validation.Code` is generated from the contract's
  `ProblemCode` enum, the error catalog, which `internal/api/problem/catalog.go` describes) as `code`
  (the kind's generic code where it has none), the message as `detail` and, for a sentinel that names a
  field (`validation.RefuseField`, `validation.ConflictField`, or a sentinel made `On` a field),
  under its field), a `*validation.FieldsError` (a form a module refused) with 400, every field in the problem's `errors` list as `{ pointer, code, detail }` and its `Detail` as
  `detail` (the one failure, or the refused fields in the order the module reported them, each by
  the label the module's `validation.Labels` gives it or else by its json name), an `*liveuse.Error` with 409 and `usedBy`, an `*users.DeletionRefusedError` with 400
  and the Workspaces the User solely owns, content `emailrender` cannot render with 400, and
  `workspaces.ErrNotFound` (an unknown Workspace or one the caller is not a member of) with
  a 404. A sentinel one context answers differently from another is two sentinels of the module,
  one per context, never a mapping in the handler.
- **Rule 15, `no-hand-written-problem-in-handlers` (ast-grep).** A handler in `internal/api/**`
  builds no `ProblemDetails` or `ProblemDetailsStatusCode` literal of any contract
  (`siteapi`, `externalapi`, `collectapi`, `staffapi`) and no
  `response.Error`: every operation answers a refusal with the contract's one `Problem` (its
  `default` response), the handler returns the module's sentinel as its error, and the surface's
  `NewError` answers it through `internal/api/problem`, which the rule does not cover: it is where
  the problems are written. It has no handler file in its `ignores`: an expired link is
  the `Gone` kind (410), and no answer is kept by hand: a refusal only the handler knows is a
  sentinel it declares. A batch
  that reports each item inside a 200 words a failed item with `validation.Shown`.
- **Rule 15, `access-is-a-permission-go` and `access-is-a-permission-tsx` (ast-grep).** No code compares
  a Role: in Go, `==`/`!=` or a `case` with `RoleOwner`/`RoleAdmin`/`RoleMember` of any package
  (`membership`, `entmembership`, `invitation`), and `RoleEQ`/`RoleNEQ`/`RoleIn`/`RoleNotIn` of a
  Membership or an Invitation in a query; in TypeScript, a `role` or `.role`
  compared with `'owner'`/`'admin'`/`'member'`. Access asks `memberships.Allows`/`Require`/`HoldersOf`
  or `can(workspace, …)`; a Role fact that is not access calls the Role functions of
  `internal/domain/identity/memberships/role.go`. Only that file and the Permission table
  (`internal/domain/identity/memberships/permissions.go`) are not read, with tests and
  generated code. Setting a Role is not a comparison.
- **Rule 20, `remote-image-loads-on-click` (ast-grep).** A JSX `src` or `srcSet` that reads a
  Contact's `avatar`, and any `srcDoc`, is a finding outside the two components that load such
  content only after a click: `RemoteAvatar` (a Contact's avatar) and `MessageFrame` (a message's
  HTML, its remote content blocked by a Content Security Policy until the Member shows it), both in
  `src/components`. The rule's names are held to the contract by `check:copies`
  (`internal/contractcopy`, `CheckImages`): every field the site or staff contract marks
  `x-untrusted` that is an `ImageUrl` or named as an image is in the rule's names, or in its
  `metadata.memberWritten` when only a Member writes it (a Telegram image, the Brand kit's logo).
- **Rule 17, `page-test-checks-accessibility` (ast-grep).** A frontend test file that mounts a route
  (`routeMount`, or `renderEditor` for the automation editor) or finds a dialog by its role, and never
  calls `expectAccessible()` (`src/test/expectAccessible.ts`), is a finding. The helper runs axe-core
  over the document against WCAG 2.x A and AA in the light scheme, then its color rule again in the
  dark one, and fails the test with each violation's scheme, rule, impact and element. A violation is fixed in the component through Mantine props or markup; color
  contrast is left out, as the colors are Mantine's defaults; a rule the check leaves out is listed in the helper with its reason, and a test has no
  opt-out of its own.
- **Rule 17, `code-block-is-focusable` (ast-grep) and the `useDataGrid` import (oxlint).** A region
  that scrolls takes keyboard focus once, in its component: a block of code is `CodeBlock`, a
  table's rows take the focus in Mantine's data grid, and Mantine's own `Table.ScrollContainer` takes
  it from the theme. A bare Mantine `Code block` is an ast-grep finding. A table is `DataTable`
  (`src/components`), which declares what a click on its rows does: importing `useDataGrid` from
  `@mantine/data-grid` anywhere but its wrapper is refused by oxlint's `no-restricted-imports`.
- **Adding an analyzer.** (1) Create `tools/analyzers/<name>/` with `Analyzer` (see `nowriter`) and report
  through `rule.Message`. (2) Add the
  analyzer to `BuildAnalyzers` in `tools/analyzers/plugin.go`. (3) `mise run check:go` rebuilds the linter and
  runs it over the repository: watch it report a violation you wrote for it, take that out, then fix everything it finds.

## Database

- **Raw SQL needs its reason (rule 4, analyzer `rawsql`).** A statement run as text (`ExecContext`,
  `QueryContext`, `QueryRowContext`, `Exec`, `Query`, `QueryRow` on `database/sql`) or a raw fragment
  in an ent query (`sql.P`, `ExprFunc`, `Expr`, `ExprP`, `Raw`, or SQL text glued with `+` from a
  string literal and handed to `sql.As`, `Selector.Select` or another function of ent's `sql`
  package) carries `// raw sql: <why ent cannot express it>` on the line above it or its statement,
  or trailing. The advisory lock and the Postgres version are written once, in
  `internal/infra/postgres` (`LockTx`, `ServerMajor`); call those. A filtered count is
  `aggregates.CountTrue` or `CountEQ`, or `CountMatching` over an ent predicate, so one statement
  counts several cuts of the same rows.
- **Plain tables only: no database functions, triggers, stored procedures, views or CHECK
  constraints.** The schema is tables, columns, keys (primary, unique, foreign), `NOT NULL` and
  indexes. A rule about a column's values (an enum's set, a normalised form, which columns a kind
  of row owns, a range) is checked in Go, by the ent enum or the domain module that writes the row
  (ADR 0107). Logic that must run on every write (a change log, a counter, a derived row) lives in
  Go: an ent hook (like `internal/domain/identity/workspacefeed` or
  `internal/domain/sending/trackinghostchanges`) or the domain module, inside the same transaction.

## Go tests

- **An API test is one request, then checks in the database.** The model is `TestSiteContactsUpdate`
  (`internal/api/site/contacts_test.go`): the fixtures hold the starting state, an actor sends one request
  through the generated client, and the assertions follow. What a write changed is read from the database through
  the ent client (`scoped.New(env.DB, id)`), never with a second request: a `Get` or a `List` after the write tests
  another operation too. The response is asserted for what it says itself: what a read returns, a refusal, a
  warning. The request is the generated DTO, filled by a `fake<Name>Form(faker)` function of the package
  (`forms_test.go`) from `gofakeit.New(1)`, the same data on every run; the test sets by hand only the fields it
  is about and compares the others with the form it sent. A variable is named for what it holds: `params` goes
  into the URL, `form` is the body. A missing starting state gets fixture rows (review rule 10), and every API
  test has this shape.
- **A test checks the product's logic**: the positive scenarios first, then the corner cases (nothing found,
  a padded address, a page boundary among equal times). A refusal is tested where it is itself a rule of the
  product: a Permission, another Workspace, a taken address. What the generated code decides (a malformed
  field, a missing id) is covered by the contract. Cases that differ only in data are one table, a request each.
- **An API test asserts with a small set**: `require.NoError`, `Equal`, `Empty`, `True`, `False`, `Contains`,
  `ElementsMatch` and `testhelper.SiteRefusal`. `Equal` compares the type too, so a number is written in the
  type of its field (`int32(3)`); `EqualValues` converts, and hides a field that changed its type.
- **A value is compared as a value, and a JSON document with `JSONEq`.** An Audit entry's `Diff` is a map already
  (`events.Change`, `events.Became`), and so are an Event's `Properties`; a generated type is written as that type,
  and a property left as raw JSON is read with `testhelper.JSONValue`: none of them is marshalled to be compared. `JSONEq` is for a whole document: a
  stored one (ADR 0169), a definition read back as its author wrote it (a Condition, a Trigger, Steps), a request's
  model against the response's, which are different types, and a body read as it was written, where a typed decoder
  would skip a field that must not be there.
- **Tests use the ent client or river's own API for data (rule 4)**: `env.DB` for the entities of no
  Workspace and `env.Unscoped` for Workspace-owned rows of any Workspace (a transaction's is
  `testhelper.UnscopedOf(tx)`), or the Workspace's `scoped.New(env.DB, id)`. What a publish
  left is read the same way: its Event rows through ent (`env.StoredEvents`) and its event jobs
  through river (`env.QueuedEnvelopes`, `env.EventJobs`), and the queued jobs are worked through
  river's test executor (`env.PerformEnqueuedJobs`).
  `forbidigo` in `.golangci.yml` rejects `*sql.DB` `Exec`/`Query`/`QueryRow` in `_test.go` files.
  Inject faults with ent hooks/interceptors, never DDL or triggers.
- **Tests never clean up by hand, and never reset state at their start.** A test that needs a real
  commit (a river runtime, a read beside a write in flight) takes `testhelper.Setup(t,
  testhelper.Committed())`, the Instance over a clone of the process's baseline database; a test
  below the Instance (a whole app, a migration, a raw pool) takes `testhelper.RealDB`,
  `RealDBURL`, `EmptyDBURL` or `AbsentDBURL` (such a clone, an empty database, or one not created
  yet). Each is dropped when the test ends; every other test rides the transaction `dbcleaner`
  hands out, which rolls back. A `t.Cleanup` that
  deletes rows, a purge or a reset at the top of a test means a test is committing outside its
  transaction: fix that test.
- **No `time.Sleep`, anywhere.** A sleep is a guess about how long something takes: it makes a test
  slow where it guesses high and flaky where it guesses low, and in code it hides a missing signal.
  Wait on the condition (a channel, `assert.Eventually`, a returned handle), and write the logic so
  it can be tested without waiting: a decision that needs elapsed time takes a clock, one that
  needs a run of events is a small pure type fed those events. A test that must move time inside a
  `testing/synctest` bubble calls `synctest.Sleep(d)`, which advances the bubble's fake clock
  and returns at once. `forbidigo` rejects `time.Sleep` everywhere.
- **The Instance reads one clock, `app.Clock`.** A module, use case, handler or worker that reads
  the time takes the clock as a required argument (no "nil is `time.Now`" fallback, which lets a
  forgotten wiring read the wall clock unseen), and a package function takes the time from its
  caller. `forbidigo` rejects `time.Now`, `time.Since` and `time.Until` outside tests, the harness,
  the fixtures, `tools/seed` and `ent/schema`. The few files that keep the wall clock (the
  container that provides `app.Clock`, a measured duration, httprate's reset header, the doctor and
  the CLI's defaults) are excluded by path in `.golangci.yml`, each with its reason.
- **Pure logic gets property tests.** A function or small type that decides something from its
  inputs alone (a delay, a normalization, a counter of polls) is tested with `pgregory.net/rapid`:
  state the property that must hold for every input (bounds, idempotence, monotonicity, agreement
  with a simple model) and let the library search for a counterexample. Examples next to them stay
  for the cases that document a business rule. A counterexample rapid saves under `testdata/rapid`
  is committed as a regression.
- **Code that parses outside input has a fuzz target.** A parser or validator that takes bytes from
  an operator, an agent or the network (a document, a provider payload, a key) gets a `Fuzz…` test next
  to it that states what must hold for any input (no panic, a result or an error and never both, a
  refusal of a known kind), seeded from the real files. `mise run test:fuzz` runs the targets (the
  nightly workflow for minutes each); a crash is saved under `testdata/fuzz` and committed. The
  nightly uploads a failing target's corpus as the artifact `fuzz-corpus-<target>`: its new input
  goes into the package's `testdata/fuzz` with the fix.
- **A package that starts goroutines checks that its tests stop them.** It has a `main_test.go`
  with `goleak.VerifyTestMain`: a test that leaves a server, worker or subscriber running fails the
  package. A new package that starts goroutines gets the same file.
- **Tools for tests without branching (rule 14).** The ast-grep rule `no-branching-in-go-tests`
  refuses an `if`, `switch`, type switch or `select` in a `Test…`, `Benchmark…` or `Fuzz…` function
  and in a function literal that takes a `*testing.T`, `*testing.B`, `*testing.F` or `*rapid.T` (a
  subtest, the body `f.Fuzz` runs, a rapid property); a fake, a handler, a named helper and a method
  are not read, so a rapid state machine's actions, which are methods (`rapid.StateMachineActions`),
  may branch. State an error with `require.NoError` and a condition with an assertion; compare with
  what a specification function computes (`lowerCeiling` of `providerlimit`) rather than branch on
  the input. Filter and find with `lo.Filter`/`lo.Find`; wait
  on a channel with `testhelper.Receive`; logic that has to branch (a simulated clock, a pager, a
  conditional skip by build tag) goes into a helper function or a file with a build constraint,
  named for what it does. Split a table whose rows need different assertions into two tests.
- **A guard with real logic is tested as a pure type (rule 12).** When does a run of polls count as
  growth is a decision, tested on its inputs; the clock, the heap and the timer feeding it are not
  tested.
- **A changed rule is mutation-tested.** `mise run test:mutation` changes the lines a branch touched in
  the stateless packages, `eligibility` and `providerlimit` and runs each package's own tests on every
  change; CI requires it to pass. A mutant that lives is answered with a test of the boundary or the
  combination it moved; one that gives the same result for every input is marked on its line,
  `//nomutant:<type> <why no input tells them apart>`. The `gremlins` skill does that loop; here it
  runs gremlins only through the task, which waits for the heavy queue and prepares the test
  database: `mise run test:mutation -o <report>` for the change, and `mise run test:mutation --mutant
  <id> -o <report>` to prove one kill.

## Frontend

- **No custom CSS, but for a third-party component Mantine cannot style.** Style the frontend
  through Mantine — components, style props (`p`, `c`, `w`, responsive object syntax), the color
  system, the theme, and the configured breakpoints. Do not add `.css` files, inline
  `style={{…}}`, hardcoded colors, or CSS-in-JS (styled-components/emotion). The library
  stylesheets are imported in `src/main.tsx`.
  A look Mantine has no prop for is set once in `src/theme.tsx`, by the component's `extend` (its
  `defaultProps`, `styles`, or a `variant` of ours), so every screen has it; `styles` on a screen is
  a lint error.
  The one exception is a third-party component that takes no Mantine props and whose documentation
  styles it with a class (BlockNote's view of the message editor, ADR 0218; Tiptap's view
  in the Telegram text editor, whose `.ProseMirror` Mantine's RichTextEditor documents styling so): it gets a CSS module next
  to the one component that renders it, `src/components/<Component>.module.css` or the Email editor’s `libs/email-editor/editor/EmailBlocksEditor.module.css`, the way Mantine
  documents CSS modules, imported by name and typed by a sibling `<Component>.module.d.css.ts`. The module holds only what no Mantine prop and no variable of the library
  can set, with Mantine's CSS variables for colors and spacing, and the component is added to
  `allowedFor` of `react/forbid-component-props` in `oxlint.config.ts`; `check:css` refuses a
  stylesheet anywhere else.
  A third-party component can expect its host app to supply styles its own stylesheet leaves out:
  a CSS framework's utility classes in its markup, or that framework's reset. The framework does
  not come into the app for it. The component's module supplies what the markup uses, for that
  component only: each such class scoped under the component's own class
  (`.root :global(.<class>)`), with the values the component was designed with rather than
  Mantine's, and a reset reached through the component's documented styling hooks. The module
  says what it supplies and why, and the list is checked against the component's markup when the
  component is upgraded.
- **Theme sizes by name, not in pixels.** Spacing (`p`, `m`, `gap`), a component's `size`, `radius`,
  `shadow` and a font size take the theme's names (`xs`–`xl`), so they follow the theme: `gap="xs"`,
  not `gap={12}`; `<ActionIcon size="sm">`, not `size={20}`. `0` stays a number. A number is kept
  where the theme has no name for it: a spacing below `xs` (`gap={4}`), a content width or height
  (`maw={520}`, as Mantine's own examples write it), an icon's pixel size.
- **A weight is named, never a number.** Text that stands out (a name, the label of a group) is
  `<Text variant="strong">`, the theme's variant of its `medium` weight, the one of a button and of a
  field's label; `fw="bold"` is a large figure, the product's name, or a component with no variant of
  its own. A look the theme lacks becomes a variant there. Labels are in sentence case, never
  `tt="uppercase"`.
- **A control takes Mantine's default size, but where a table sets its own.** Inside the data
  grid's toolbar a control takes `size="grid-toolbar"`, the size of the grid's own search and
  filters; a button inside a table's cell takes `size="compact-sm"` and a select `size="xs"`, so the row
  keeps the grid's height. A secondary line of text (`<Text size="xs">`), and a link or badge inside it, keeps its
  smaller size: that is the text's hierarchy, not a control's size.
- **A menu or popover opened from a control at an edge aligns to that edge** (`position="bottom-end"`
  for one at the right, `bottom-start` at the left): it reads as the control's own and stays on
  screen. One in the open takes Mantine's centered default.
- **A pull request runs the whole frontend suite (rule 12).** `*.test.ts` files are logic and run
  in Node (the `logic` project of `vite.config.ts`); `*.test.tsx` files render pages in Chromium
  and are written only for a critical path. A logic test that needs a page (the MSW worker, the DOM,
  `src/i18n.ts`) is listed in `BROWSER_LOGIC` and runs with the UI tests. Both run on every pull
  request, sharded over three runners, without coverage (`test:frontend:shard`); the coverage
  floor in `vite.config.ts` is checked nightly. `mise run test:frontend` runs both locally with
  the floor, and `mise run test:frontend:logic` only the Node ones, in about a second.
  For assertions that prescribe the interface, follow the
  [cleanup plan](docs/agents/presentation-assertions.md).
- **A test has no branching (rule 14, `no-branching-in-ts-tests`).** No `if`, `switch` or `?:`
  anywhere inside a `test(...)` or `it(...)` call, the MSW handlers it installs included. A fake
  that answers after a change reads a variable the change's handler sets; one that answers by a
  request's parameter takes `answerOf(map, key)`, and one that answers attempts in order takes
  `inTurn(...)` (`src/test/answers.ts`): a request with no planned answer fails the test, never
  gets an empty fallback (`?? []`, `?.()`). A fake with rules of its own (a revision check) is
  `revisioned()` (`src/test/revisioned.ts`). A table whose rows need different steps is split.
- **A page or modal test checks accessibility (rule 17).** The test of each page and each modal calls
  `expectAccessible()` once the page or the dialog shows its data; the check and its rule are under
  "Project checks".
- **A setting shows its value; its form opens on demand.** A value people set once and rarely
  change (a retention window, a cap, a default) shows on the page as text with a pencil beside it
  that opens its form in a `Modal` (`docs/standards/ui.md`, "Settings"), never as an input and a
  save button that stay open. What stays open on a page is what the page is used for:
  a filter, a search, an editor.
- **Theming & responsiveness.** Light and dark color schemes are supported via
  `MantineProvider` (`defaultColorScheme="auto"`) + `ColorSchemeScript` in `index.html`;
  the UI must be responsive using Mantine primitives (responsive props,
  `visibleFrom`/`hiddenFrom`, `AppShell` breakpoints, `SimpleGrid` cols) — never custom CSS.

# Review rules

The concepts a change is reviewed against, the ones asked for again and again in review. This file
is the one home of every rule it lists: `CODING_STANDARDS.md` holds how the repo does things
(mechanics, tools, conventions) and does not restate a rule from here. A rule about a concrete type,
package or tool (`*scoped.Scoped`, `goleak`, how a name is spelled) belongs in `CODING_STANDARDS.md`
or `AGENTS.md`.

## Enforcement

- A check is turned on at once and the violations it finds are fixed, with no baseline of known
  violations.
- What a rule allows is written here and changes only here, in a change the owner asked for. A
  directory's `AGENTS.md`, `CODING_STANDARDS.md` and every other guide apply a rule as written and
  name it by number; the one exception to a rule is the marked reason its check reads
  (`// test writes:`, `// raw sql:`, `// weak assert:`), given call by call.
- A rule that needs Go types is checked by an analyzer of our own; one that needs only syntax, by an
  ast-grep rule. Which rules have a check, and how to add one, is in "Project checks" of
  `CODING_STANDARDS.md`: this file does not list them.
- When a confirmed review finding reveals a new class of violations, consider extending an
  existing check or adding a deterministic one. Cover either change with tests. If the distinction
  requires judgment, clarify the relevant rule or ADR when it leaves room for the mistake.
  Keep lasting guidance in the repository even if CodeRabbit saves a Learning. An isolated
  mistake alone does not warrant a new rule.
- A rule that code cannot check is left to the reviewer, who reads this catalog through the Standards
  axis of the `code-review` skill (`CODING_STANDARDS.md` and `AGENTS.md` both point here). A rule with a check is still reviewed: a check finds the form, a
  reviewer finds the intent.
- Every check's message and every review finding names its rule by number and title ("rule 6,
  Knowledge has one place") and says how to fix the violation.

## AUTO: automation over hand-rolling

1. **Use what can be generated.** An artifact that has a generator comes from it (ent → resource
   mappers, API client, zod, routes, mocks, the fixture catalog) and is never edited by hand.
2. **Look for a ready-made generator or library, or for a way to write one.** A hand-written construct
   that repeats (three or more places) or whose shape another artifact already defines is a sign to
   search for an existing generator or library; if there is none, to consider writing the generator.
   A library that is not in the project is proposed, not replaced by our own code silently.
3. **Ready-made over our own.** A concern a mature library or component covers uses it, adopted in the
   same change. If a library lacks a feature or has a bug, consider a PR to it before a wrapper or
   workaround; a workaround is temporary.
4. **No raw SQL.** Queries are built by ent or a query builder, in code and in tests alike. Raw SQL
   is allowed only where ent cannot express it, with the reason written next to it.

## Layers and boundaries

5. **Business logic is a layer of its own.** The drivers (handlers of every surface, MCP, jobs,
   event subscribers and the commands of the command line) only receive input, call one operation
   of a domain module or a use case and return the result; they hold no logic (ADR 0111). Each surface
   owns its transport contract and mappings (ADR 0331). A table's owner writes its rows (ADR 0102).
   Direct reads follow the order of the owner's context (ADR 0194). A domain module may join tables
   in its own context and below it. Infrastructure reads its own tables. Every tier may read the
   Workspace's tenant-root row. Use cases may read across contexts, and the core reaches Edition
   data through Edition ports. Workspace erase may remove Workspace-owned rows of either edition.
   HTTP handlers call the operation that owns a read. Which rows a
   read takes is the reader's choice, written at the call (`Query` the rows the owner keeps,
   `QueryWithArchived` and `QueryWithDiscarded` the archived or discarded ones as well).
   A write whose check needs a module its owner may not call is an unchecked operation of the
   owner's subpackage `<module>unchecked` (the owner's own for this rule), which only a use case
   imports, after the check (ADR 0110); the owner exports for it nothing that writes, and nothing
   else calls it but another unchecked operation that only a use case imports (a refusal's
   reach-back, `reachbackunchecked`, which composes the writes of several owners for the two use
   cases that run it). A domain module calls only the modules of its own context and of the contexts below it
   (`internal/domain/<context>`, ADR 0102); an operation that needs a module above is a use case. A use case is called
   one way (ADR 0104). A package can export several role types (ADR 0338). Each role's
   `New<Role>` takes every dependency and the clock and returns its pointer alone.
   `New` returning `*UseCase` is also valid. Each operation takes the context, the scope and at most
   two required arguments (the rest in a typed input, the actor among them). It returns one value
   or a named result, with errors of the shared taxonomy. A domain
   operation is called the same way (ADR 0167): a method of an exported type that a constructor `New…`
   builds from every dependency, its clients and the clock included.
   Every Go function and method, including constructors, has a limit of six parameters
   (ADR 0338). The context and scope count. The limit applies to `internal/testhelper` and skips
   `_test.go` files.
   Every exported write of a domain module normalises and checks all of its input itself (ADR 0107):
   no doc comment says "the caller has checked", and a driver checks no rule of a row. The contract's
   bounds reach the owner generated from the contract, never as a copy; the rules every owner shares
   (a name, an address in its Email case, a password) are the kernel's, and a refusal has one form.
   A module refuses in its own words, never with another module's refusal, which a caller only
   matches. A job ends on a refusal and retries on any other error, by that rule alone.
6. **Knowledge has one place.** A rule or a shape is stated once; no second copy of it elsewhere. For
   the API that place is TypeSpec, and none of the following is declared anywhere else: operations
   (path, method, name), request and response shapes, value constraints (length, range, format,
   pattern), enums and unions, error problems and which an operation returns, the auth scheme of a
   surface, query and header parameters, field and operation docs, the telemetry report schema, the
   Service credential scopes, the scopes an external operation requires, the Permissions a `/ui`
   operation requires and the Permission each grantable scope needs (ADR 0061). (The persistence
   shape is the ent schema, not TypeSpec.) The frontend’s independent error enums stay under the
   Site contract (ADR 0332).
7. **A state is stored as the shape its history needs.** Decided per field from the facts:
   1. If anyone needs to know when, why or by whom it changed, store the moment as `<x>_at` (plus a
      reason or actor column); a boolean cannot hold that.
   2. It is a state machine, with legal transitions declared in one place, when there are three or
      more states, or two with an enforced order, or a background job can race a user, or the move
      has side effects (a mail, a retry, a lease).
   3. A two-position toggle with one guarded write, where nobody asks when or why, stays a plain flag.
   4. A boolean that a background job flips on its own (`verified`, a webhook's `enabled`) is the real
      smell: it races with users and needs a timestamp and a conditional write.
   5. A setting the user chooses that does not change by itself (`is_default`) is an attribute, not a
      state.
   6. A one-way fact is a latch: a conditional write through `lifecycle` records it only while its
      moment is null, and a miss is `ErrInvalidTransition` (ADR 0109). It is never cleared. In
      particular, inviting an address whose Invitation was accepted creates a new Invitation.
   7. The schema says which (ADR 0109). Every field that ends in `_at`, every enum named `status`,
      `state`, `<x>_status` or `<x>_state` and every bool declares its form: a machine, written only
      by the compare-and-swap of its `lifecycle` table; a latch, written only through the
      `lifecycle` latch; or an attribute, with the reason no move depends on it (a moment that only
      records history, a setting its owner edits, the latest observation). A state with another name
      declares it too. A change to an archived row is an update conditioned on its not being
      archived, and a miss is the module's "archived" refusal; a lock is taken only where Live use
      needs it. A machine is named after the state it tracks (ADR 0243): an enum `<x>_state` in the
      schema and `<x>State` in the API, `<x>` naming what changes (`delivery_state`,
      `publication_state`); a moment `<x>_at`; never a bool. The generation refuses a machine named
      otherwise.
8. **The database holds keys and indexes, and no logic.** Primary, unique and foreign keys, `NOT NULL`
   and indexes yes; CHECK constraints, functions, triggers and views no. A rule about a column's
   values and logic that runs on every write live in Go. Every reference to a row is a foreign key
   with an explicit `ON DELETE` (`SET NULL` for a fact that outlives its target, `CASCADE` for a row
   that dies with it). A reference without a key is allowed only for a tombstone or a snapshot, with
   the reason written at the field.
   A column default (ent's `Default`, `entsql.Default`) is only a value every new row starts with
   whoever writes it and why: a counter's `0` (or `1` where it counts from one), an empty list or
   text, the moment of the insert. A value that means something (an initial state, a channel, a
   version, a period, a flag that turns behavior on) is set by the domain module's create in Go,
   never by a default.
   A violation is read by its class (ADR 0106). The owner of a table declares each of its unique
   constraints, by exact name, beside the writes: a refusal (its exported `Conflict` sentinel) or a
   fault with the reason no client can break it (`db.Declare`, `db.Refusal`, `db.Fault`). A write
   that may be refused runs through `Constraints.Write`, which reads the violation and holds a
   savepoint so the caller's transaction stays usable; no module inspects `pgconn` or
   `ent.IsConstraintError`. A foreign key violation is a fault, never caught. A write that is
   done when the row is already there says so in SQL (`ON CONFLICT ... DO NOTHING`), and no read
   before an insert looks for a duplicate: the constraint is the one check. A test in `internal/app`
   holds the declarations to the schema and to the owners of the tables.

## Data

9. **Deletion is a state, by class** (ADR 0049). A row is one of three kinds:
   1. Configuration without a history trail (Tag, Template, Webhook endpoint, Membership) is deleted
      physically; the Audit log is its trace.
   2. Configuration that history or live work depends on (Segment, Integration, Sending domain,
      Automation, Broadcast) is never removed while something live uses it, and is otherwise archived or
      discarded, by its kind (ADR 0100); such a row takes no part in new work.
   3. Facts (Event, Outbound message, Audit entry, Suppression) are never discarded, and those about a
      Contact are never deleted by age (ADR 0215). Only an Erasure (of a Contact, or of a Workspace once its
      deletion window ends), the deletion of a Visitor nobody identified after the period the Workspace sets, a refusal of Engagement tracking, whose reach-back deletes the opens and clicks
      recorded of the Destination's earlier messages (ADR 0120), and an Edition's Audit log
      retention remove them.

## Tests

10. **Test data comes only from fixtures.** A test creates, changes or deletes rows itself only when
    that write is the operation under test (a write through the client, the scoped wrapper, a module,
    an API or the bus). Apply this to each write in a sequence. If a fixture in the resulting
    state would test the same behavior, the write is setup, however realistic the sequence.
    Use the fixture. A shape the shared set cannot hold (an old schema for a migration, a
    generated volume) is solved by tooling for fixtures, not by an exception.
11. **A test asserts the result on a real database.** A stateless package (rule 23) is the exception:
    it is tested on values, without the database (ADR 0312). The operation around it keeps a test on
    the database for each outcome it applies, and a rule's combinations are tested in the stateless
    package, not again through the operation. How the app's own modules call each other is not a
    result: no test checks which of them was called, how often or with which arguments. What the app
    asks of an outside party (mail, a provider's HTTP, DNS, the person who approves an agent's call)
    is a result: a stub stands in for the party, and a test may compare the requests the stub
    received, or show that it received none. It compares the requests themselves, never their number.
    The facts asserted are business facts, not accidents: no row counts of a whole table or raw ids,
    and a figure or a list counts only the rows of the test's own fixture scope (a Workspace no other
    test adds to, or the rows the test names), never a total over the instance or a Workspace other
    tests share.
    An expected value is not computed by the code under test, and a test does not assert against the
    constant it protects; what the app sends out is tested as delivered (ADR 0430).
    A test is black-box: it sits in the package's `_test` package and goes through what the package
    exports, and no `export_test.go` opens the package's insides to it. The one exception is a lost
    race that only a hook can replay and that no production caller may reach: the Sign-up's lookup of an
    address (`internal/domain/identity/signup/export_test.go`), which the test of the second of two
    Sign-ups of one new address replaces. A command (`internal/commandline/commands`, `tools/<name>`) is a
    handler like an HTTP one: its logic lives in an internal package, which is tested, and the
    command has no tests.
12. **Tests cover our logic only.** A test exercises a decision the code makes and checks what came
    out, not the behavior of a library, how long something takes, how much memory it uses, a timeout
    firing on the wall clock, a runtime limit, or the machine and the process around the code. A
    test with only a library or component as its subject is deleted and none is added. No load,
    stress or soak test is written: no test repeats an action to provoke a race or a leak, or
    measures throughput. No test runs two writes at once to see which transaction waits, wins or
    deadlocks: what a write decides once another has committed is tested by making them in turn. A
    goroutine in a test only runs what blocks (a server, a worker, a call a stub holds). A UI test (a page rendered and clicked in a browser) is written only for a
    critical path; the logic behind a page is tested as logic, in a `*.test.ts` file. A migration
    that touches rows is our logic and is tested over rows (ADR 0047).
    In a browser test, name the behavior that a failure would break for the user. For example,
    exercise a deletion through the confirmation dialog and check that cancelling preserves the
    record. Assertions about button color, layout, icons, component choice, markup or incidental
    wording prescribe the interface and are prohibited. Using a control's accessible name to
    perform an action is fine. A rendered result can prove a decision, such as a filter returning
    the matching contact. Page and dialog tests also check accessibility under rule 17.
    A frontend test does not assert the absence of what a change removes from the interface (a
    control, a field, a column, a section or copy): the diff is the removal, and nothing in the code
    decides to leave it out. Delete the tests of the removed thing and add none in their place.
    Absence that the code decides, such as a control a role hides, is a decision and is tested.

## Process

13. **Fix the cause, not the symptom, whatever the size of the rework.** Change the contract, schema,
    module and callers instead of patching where the problem showed up.

## Test bodies

14. **A test has no branching.** No `if`, `switch`, `select` or loop over cases that chooses what to
    check, in a test body or its subtest closures: a branch lets a wrong run take the path that
    checks nothing. State the expectation on a value read beforehand; keep a table's rows as data
    (split a table whose rows need different assertions, give a row its expected value rather than a
    flag); logic that must branch goes into a named helper.

## Refusals

15. **Classify a refusal once and render it using the surface’s default error contract.** 400: the request could not
    be decoded (415 when its body is of a media type the operation does not take, the status ogen gives it), a module's rule refused the input itself whatever the subject's state, or it names a
    reference that is unknown or broken (a mailed link that does not stand, a pending sign-up, a
    feed cursor: `validation.InvalidReference`, code `invalid_reference`). 410: a signed link that
    was valid and aged out (`validation.Gone`, code `gone`, ADR 0240); a broken or forged link stays 400. 400 and 409 are told apart by cause (ADR 0109, ADR 0222). 409: the
    subject's current state refuses the request: it is in use, in the wrong state (a Broadcast past
    draft, the last Owner of a Workspace), its key is taken, or it lost a race. A taken key is the
    refusal its owner declares for the unique constraint (ADR 0106); an undeclared violation stays a
    500, with no fallback in `problem`. 401: no credential, or an invalid one (a sign-in that does not hold). 403: a
    valid credential without the scope or Permission, a step the caller did not prove, or an address
    not proven yet. 428: an input only this
    case needs is missing. 402: a capability the Instance's License does not include. 503: a service the request needs
    did not answer (`validation.Unavailable`, `KindUnavailable`, the bot check's vendor, ADR 0237): the
    request is refused, not let through, and the answer carries `Retry-After`. 422: an `Idempotency-Key` kept for another request (`validation.Unprocessable`, ADR 0222), the
    only 422. 404: not found, or a Workspace the caller is not a member of. A
    refusal's kind is its status and nothing else; what a client tells apart within a status is the
    code the refusal is marked with (`Coded`). The external API and the independent Problem
    Details surfaces use the error catalog's `ProblemCode`, with a generic code for the status
    when the refusal has none. Their refused fields use `{ pointer, code, detail }`. On the site,
    the HTTP response carries the status and the JSON body carries form-ready `fields`, with an
    optional `form` message. Include a site-owned code or structured details when the workflow
    uses them (ADR 0332). A handler returns the module's error and the surface renders it.
    The log holds the application's own faults and nothing of a customer's: a refusal, a provider's answer
    about an account, a DNS record gone from a customer's domain or data that cannot be read is told where the
    customer sees it and is logged at no level. A provider that did not answer is logged, since the fault
    may be ours, and so are a forged callback and a rate limit reached, which are signs of an attack.
    Every access decision is a Permission (ADR 0061): no code, server or client, decides access by
    comparing a Role.

## Surfaces

16. **The app covers every capability a User has, through a form** (ADR 0066). What a Workspace
    member can do through `/ui`, `/api` or MCP, and a Staff member through the Staff console, they
    can do in the app, in the same change that adds it. A value of known structure is edited in a
    form (generated from the schema when the schema is dynamic), never in a raw JSON editor; only
    text or code by nature (a template, an HTTP body, HTML source) may be a text editor. The
    Instance's configuration (files, environment variables) is outside the rule.
17. **A screen follows `docs/standards/ui.md`** (ADR 0091). How a delete is confirmed, when a form
    validates, what an empty list says and how a table loads come from the document, not from the
    nearest screen. A screen that departs from a rule says so in its pull request; a rule marked
    target is followed by every new screen even where the old ones are not yet brought in line.
    A screen overrides no library default (a component's behavior or look) and adds no behavior
    over a library to meet a rule.

For the Site Topics reference, check the [generated operations and review steps](docs/agents/topics-reference.md).
A rejected save puts matching field errors on the form and preserves the edits. A refusal of a
field-free action shows its reason once and uses the shared recovery and refresh behavior.
Site, external API and Staff each own their transport models and render their own errors.

## Isolation

18. **A Workspace's data is reached only through its scope** (ADR 0017). Every read and write of a
    Workspace-owned row goes through the scope of that Workspace, which confines the statement to it;
    a path with no Workspace up front says so in its signature, and the packages that hold such
    access are a closed list (ADR 0242). A row loaded through the scope is not written through the
    client it still carries: it is updated by id through the scope.

## Closed sets

19. **A decision over a closed set names every member.** Where the code decides something per member
    of a closed enum of the domain, it lists each member: a `switch` on it has no `default`, and a
    member a branch does not apply to is named in a case that says what happens to it (an error, a
    refusal, nothing); a table keyed by it lists every member. A new member is then added by adding
    it and following the build's errors, never by searching for the places that decide per member,
    and none of them takes it silently through a fallback. An `if` or `else if` that compares a
    Channel to one member with `==` or `!=` uses an exhaustive `switch` instead. The analyzer skips
    comparisons inside switch cases, in test files and in generated code.

## Untrusted content

20. **What someone outside the Workspace wrote reaches no one's server by being shown** (ADR 0132).
    An image whose URL a non-Member wrote (a Contact's avatar) loads only after a Member clicks, and
    a message's HTML is framed with its images, styles and fonts blocked until the Member shows
    them, so opening a page tells no stranger's server that a Member looked.

## Channels in the frontend

21. **Outside a Channel's own folder, the frontend does not branch on one Channel** (ADR 0210), the
    frontend's counterpart of rule 19. A ternary or an `if` whose condition compares a Channel (a
    `channel`, or the `kind` of a Channel-bearing value) with a Channel literal decides for one
    Channel and sends every other through the fall-through, where a new Channel lands unnoticed.
    Only a Channel's own folder (`src/pages/broadcasts/<channel>/`) compares freely, since its code
    is for that Channel alone. Elsewhere a value per Channel is a table typed as a full `Record` of
    the Channel, and a branch is a `switch` with a case per Channel and no `default`.

## Frontend decisions

22. **Remove the need for a branch before simplifying its expression** (ADR 0305).
    When a page has to combine several facts to decide what to do, review them in order.
    Can the model rule out an impossible state? Do independent tasks need separate routes?
    Does the decision belong to the server that validates the operation? Can the generated
    contract supply the value, validator or mutation? Does the library already handle it?
    Write only the remaining interaction logic in the frontend. Check where the decision
    lives and how many places must agree on it. Counting operators or moving the same
    condition into a helper cannot answer those questions.

## Domain rules

23. **A domain rule lives in a stateless package, and the operation around it is the shell** (ADR 0312).
    A rule that decides from its inputs alone (a policy, an order of observations, a classifier, a
    path choice) is an exported function or type of a stateless package of its context, named for
    the rule, never an unexported helper of a stateful package. A stateless package imports no
    context, ent, infrastructure, river or bus and reads no clock; a fact that costs a query comes
    in as a function the shell binds. The stateful operation gathers the facts, calls the rule and
    applies the result. A decision that turns on a write's outcome (a compare-and-swap won, a
    conflict, a provider's answer) stays in the shell beside the write, and set-based selection
    stays SQL.

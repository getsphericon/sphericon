# A domain module checks every input to its writes

[[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]] gives a domain module "the rules of
its own rows"; this says that no caller holds one of them for it.

## Context

Only the owner writes a table (ADR 0102, `entityaccess`). Yet several exported writes trusted their callers to
have checked what they are given, so a rule of the rows held only on the paths whose caller remembered it:

- **The caller held the owner's rule**, as "the caller has checked the name" in a doc comment.
- **The contract held the bound, and only HTTP saw it.** ogen applies the contract's constraints, and MCP goes
  through the same handlers, but the CLI, the jobs, the use cases and the other modules do not. They skipped the
  bounds, among them the Send cap and the form of a Contact's email.
- **Names were stored as they came**, untrimmed.
- **A schema validator answered the client** with ent's English text, such as
  `ent: validator failed for field "Segment.name"`.
- **A refusal had five forms, and the Email case was kept in four ways.**
- **The job runner held domain policy**, such as which errors end a Rule's Action as Failed.

## Decisions

- **Every exported write of a domain module normalises and checks all of its input itself.** No doc
  comment says "the caller has checked". A caller passes the raw value and gets the module's refusal.
- **The contract states a bound; the owner applies it.**
  - TypeSpec stays the one place a value's bound is written.
  - The bounds are generated into Go constants, in a package of the owner that writes the field
    ([[0264-a-bound-is-generated-into-a-package-of-its-owner]]).
  - The module that owns the field checks each write against them. No Go copy of a contract bound exists beside
    them.
  - On HTTP and MCP a value is checked twice, by ogen first, then by the module. Every other caller
    meets only the module's check.
- **One rule for a name.**
  - One TypeSpec scalar states a name's length.
  - Its generated rule in the kernel trims the name, refuses a blank one and applies the length.
  - Every owner of a named row (Tag, Segment, Rule, Automation, Template, Broadcast, Webhook endpoint,
    and the others the contract names) calls it on create and update.
- **An email address is a value of a type in its Email case**, `emailaddress.Address`
  ([[0244-an-email-address-is-a-typed-value-in-its-email-case-its-domain-in-ascii]]). A column of an address and
  every lookup by one take the type, so no owner can store or look up an address in another form.
- **A schema validator is a backstop.** ent's validators (`NotEmpty`, `MaxLen`) stay. One that fires means the
  module missed a check, so it is a fault (500), not an answer to the client.
- **One form of refusal: the `validation` constructors.**
  - These are `Refuse`, `RefuseField`, the `Conflict` ones and `Fields` for several fields at once.
  - No module has a refusal type of its own, a struct tag that restates a bound, or a refusal made with
    `errors.New`.
- **The job runner holds no domain rule.** Any `validation` refusal ends a job as its final outcome, and any
  other error retries it. This one rule replaces each job's list of errors that end it. Neither the runner nor
  the CLI repeats a check its module makes.
- **A hook is kept only where a write must move another module's log in its own transaction**, such as
  the Workspace and User feeds, the Tracking host log and the Usage peak.
  - `entclient` installs every one of them, an Edition's included, which it takes as a parameter.
  - Each hook records the change in whatever transaction it runs in, and refuses the change outside one
    ([[0241-every-transaction-is-ents-and-carries-what-the-application-needs]]).
- **Two checks hold the rule:**
  - An analyzer refuses a reference to another package's refusal sentinel outside `errors.Is`, so a
    module cannot refuse on another's behalf with the owner's own words.
  - The generation refuses a bound on what a client sends that names neither its owner nor a reason why no write
    meets it. The owner is the one of `entityaccess`'s ownership map; a bound with no column, such as the number
    of an http Action's headers, names its owner explicitly.

## Considered Options

- **Only ogen checks, as before.** Every path that is not HTTP stays unchecked, and each new driver
  (a job, a CLI command, a use case) would have to restate the contract.
- **Value rules live in the modules, and the contract omits them.** The contract would stop telling a
  client the bounds, against the contract-first pipeline (ADR 0016, ADR 0069).
- **An ent hook that keeps the Email case.** We did this and dropped it: with one writer per table, a hook
  duplicates the owner's write function. It also lives outside the module, in the wiring's list.
- **Struct-tag validation for every module.** The tags restate the contract's bounds by hand, which is
  what generation removes.

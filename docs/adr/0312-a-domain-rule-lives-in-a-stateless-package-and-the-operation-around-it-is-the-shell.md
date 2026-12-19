---
status: accepted
build: [3241, 3245, 3247, 3248, 3249, 3250, 3251, 3252]
---

# A domain rule lives in a stateless package, and the operation around it is the shell

> Extends [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]] with a kind of
> package inside a context, and [[0195-a-core-port-has-an-outside-party-the-edition-or-several-implementations-behind-it]]
> with how a rule takes a fact lazily. Amends review rule 11 and adds review rule 23. Builds on
> [[0311-every-enum-column-is-a-vocabulary-type]].

## Context

At `4c2073ed73` the domain tier is 96k lines, and 7.5% of them are in files that import none of
`context`, `ent`, river, `net/http` or `database/sql`. The use case tier has almost none. The bottom
tiers are the opposite: `libs` 100%, `internal/vocabulary` 96%, `internal/kernel` 80%, and none of
their tests opens a database. Of the domain's 415 test files, 308 run on the database, as do all 57
of the use cases'.

The rules themselves are mostly pure already. `overCap` and `placeFrees`, the retry policy,
`sendingwindow.Rule.Judge`, `consentstamps.later`, `confirmations.Stronger`, the entry checks of the
Automations, `broadcasts`' `spread` and the RFC 3463 classifiers of `callbackinterpretation` decide
from their arguments alone. They are unexported functions of stateful packages, and rule 11 keeps
every test in the package's `_test` package. So such a rule is tested only through the operation
around it, on the database, or not at all. The pacing property of `broadcasts` pays the database on
every rapid iteration to test `spread`. `users.DecideSignin`, `DecideJoin` (ADRs 0048, 0051) and
`consentrecords.Decide` are the exceptions: exported, and tested on values.

Four modules were read for a split (`outboundmessages`, `callbackinterpretation`, `automations` and
the consent modules). In each, the rules came out cleanly: about 400 of 7,000 lines, 100 of 357, 350
of 11,800 and 90. The operations around them did not. `Send`, `deliver`, `enroll`, `recordIn` and the
SMS delivery notice branch on the outcome of a write: a compare-and-swap won or lost, an
`ON CONFLICT` hit, a provider's answer. Wrapping such an operation in a facts-to-decision function
cuts the decision in two around the write, adds a mapping from ent rows, and leaves the operation no
clearer.

Some rules need a fact only on some branches, and the fact costs a query: `automations.arrive` reads
the Contact's calendar only for a Wait until and the sent message only for a wait on an open or a
click. It already takes both as functions the caller binds.

## Decisions

- **A domain rule that does not turn on the outcome of a write lives in a stateless package** of its
  context, exported and named for the rule it holds (`consentorder`, `sendpolicy`,
  `automations/entry`), with no suffix. A stateless package imports no `context`, generated `ent`
  or `gen`, infrastructure, river or bus, and reads no clock: the time is an argument. It imports the
  vocabulary, the kernel, libraries and other stateless packages. Easement holds the stateless
  packages as a component of their own with these bans.
- **The operation is the shell.** A package that reads, writes, publishes or queues is stateful,
  with a table of its own or without one (`callbackinterpretation`, `signup`). Its operation gathers
  the facts, calls the rule and applies the result. A decision that turns on a write's outcome stays
  in the shell, beside the write; a state field is still moved through `lifecycle` (ADR 0109).
- **A rule takes a costly fact as a function without a context**, `func() (T, error)`, which the
  shell binds and a test passes as a literal. The function's error is returned as it is. A rule
  declares no interface for a stateful module to fill: that would be a port of the core in front of
  the core (ADR 0195).
- **An algorithm over ports stays stateful.** `login`'s sign-in sequence over the User's and the
  Staff member's stores, `versioneddefinition` and `inbound.Adapter` keep the ports ADR 0195 lists;
  their pure parts move out like any rule. A port that turns a dependency around is still resolved by
  ADR 0102's moves.
- **Tests split along the same line** (rule 11). A stateless package is tested on values, without the
  database, its properties with rapid. The stateful operation keeps a test on the database for each
  outcome it applies; a rule's combinations are tested in the stateless package and not again
  through the operation.
- **Which rule must move is a review rule** (rule 23), not an analyzer: a static check cannot tell a
  domain rule from a field check inside a stateful package. The easement component checks only that
  a stateless package stays stateless.
- **A stateless package builds no event.** The payload types sit under `internal/infra/events`; the
  shell builds the event from what the rule returned.
- **Eligibility stays SQL.** Its layers select an audience as a set in the database; a Go copy of the
  rule would state it twice (rule 6).
- **The first wave moves**: `sendpolicy` (the retry policy, `overCap` and `placeFrees`, the kind
  policy, the sending window's decision); the callback classifiers, with `inbound` made stateless
  (`SMSRefusal` into the vocabulary, the facts apart from `Adapter`); `automations/entry`, which
  `pathpreview` calls too, with `arrive` and the wait paths over lazy facts; `consentorder`
  (`Later`, `Stronger`, the take-over of an API opt-out); `users.DecideSignin`, `DecideJoin` and
  `consentrecords.Decide`; `spread`, `bouncesLimitReached`, `dueAt`, `sendingwindow.Rule.Judge` and
  `holds.standingOf`. Other rules move when a change touches them.

## Considered options

- **A facts-to-decision function around every operation.** Rejected: the four splits found it cuts
  each write-dependent decision in two and adds types and mappings without making the operation
  clearer.
- **White-box tests for unexported rules.** Rejected: rule 11's black-box tests stay; a rule worth a
  test of its own is worth a name in a package's API.
- **A stateless package with ports.** Rejected: it would blur the line easement checks, and an
  interface filled by a stateful module is the port ADR 0195 forbids.

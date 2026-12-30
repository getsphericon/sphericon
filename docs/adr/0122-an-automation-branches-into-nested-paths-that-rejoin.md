---
build: [1545, 1558, 1559, 1560, 1561, 1562, 1563, 1565, 1566, 1567, 1568]
---

# An Automation branches into nested paths that rejoin

An Automation version held a linear array of Steps, and an Enrollment pointed at one of them. The
canvas drew a graph, but saving flattened it into a chain and dropped whatever was off it. A marketer
could not send people down different paths by their data or behaviour, which is what ROADMAP R12 asks
for, starting with an if/else on the existing Condition language.

Two shapes exist. A free graph of nodes and edges (Notifuse's journeys are one) lets any node lead
to any other, so whatever accepts one must reject dangling nodes and cycles. A structured tree,
like an `if` in code, has neither by construction.

## Decision

- **A Branch is a Step with nested sequences of Steps**: an ordered list of paths, each with a Condition, and a last
  path, `otherwise`; `yes` and `no` are the two-path case. They rejoin right after the Branch: an Enrollment that
  finishes any path goes on to the Step that follows it. A path may be empty, meaning "go on". Branches nest: a path
  may hold another Branch. How a path is chosen, and the other Steps that fork, a Split and a Wait for event, are in
  [[0124-an-automation-chooses-a-path-by-condition-by-weight-or-by-an-awaited-event]].
- **An End step finishes a path early**, ending the Enrollment as `completed`: the end the author
  designed, not an exit. A Step after an End in the same path is unreachable, and a save with one is
  refused; so is a path without a Condition.
- **Every Step has an id**, given when it is created and kept by every version of the Automation. Everything that
  names a Step names it by the id, never by its position: the Enrollment's current Step, the Outbound message's
  step, the send's idempotency key and the HTTP call's id, the report's figures per Step, the path a Branch chose
  and the engagement test below. Inserting a Step above changes none of them. Moving a Step preserves its id;
  copying it creates a new one. Report inputs and stored figures retain both the version and the Step id, unique
  within the Automation, so versions remain distinguishable even when a Step's content changes. Whole-Automation
  totals can sum the versions.
- **The Condition is the one language** of Segments and Rules: the Contact's fields, Custom fields,
  Tags and past Events, and the properties of the Event the Enrollment began with (its `event`
  copy), as a Rule reads its triggering Event; a property the Event lacks (or an Enrollment no Event began) fails the
  test. A Branch may also test the Event an earlier Wait for event arrived on
  ([[0136-a-wait-for-event-keeps-the-event-that-ended-it-for-later-steps]]).
- **It adds one test, on the Enrollment's own messages**: the message a given send Step sent to this Enrollment was
  opened (an email Step only), viewed (a Site message only,
  [[0363-a-site-message-records-a-view-and-a-click-and-only-the-click-starts-anything]]) or clicked (a Step whose
  Channel tracks clicks). It has three values: it is unknown when that message went out untracked (ADR 0120), when
  the Step was skipped, and when the Enrollment never passed that Step, as on the other path of an earlier Branch.
  Unknown passes through the tree by Kleene's rules, as `NULL` does in SQL: `AND` is false if any side is false,
  `OR` is true if any side is true, and `NOT` keeps unknown unknown, so "did not open" is unknown too, never true. A
  Condition that ends unknown takes the Branch's unknown path, which a Branch holding this test, or a test of
  engagement history ([[0123-engagement-history-is-unknown-for-an-untracked-destination]]), must have, or it cannot
  be published: otherwise everyone who refused tracking would be sent down "did not open" and get the resend. The
  test may name only a send Step that can come before the Branch, never one after it or inside its own paths, and a
  Step a test names cannot be removed. It is valid in a Branch only
  ([[0181-a-conditions-shape-is-typed-by-the-place-it-is-used]]).
- **A Branch is evaluated once, when the Enrollment reaches it**, on live data. The path it took is
  recorded on the Enrollment in the same transaction as the move, so a worker that restarts never
  evaluates it twice and the report reads what happened.
- **Entry on a Contact's data stays a Rule's job.** An Automation keeps one Trigger, an Event or a date
  ([[0126-an-automation-starts-on-a-date-and-waits-until-a-local-time]]). Its filter, as an exit's and the goal's,
  says which Event, never which Contact
  ([[0133-a-trigger-exit-or-goal-matches-an-event-by-its-action-and-properties]]). Entering only when a Condition on
  the Contact holds is a Rule with Trigger events, a Condition and the enroll action, which consumes no Enrollment
  when it does not match; a second mechanism on the Automation would say the same thing again.
- **Versions do not change**: an Enrollment stays on the version it began on (ADR 0065), Branches
  included. Exit and goal events end it wherever it stands.
- **The report shows each Branch's split**: how many Enrollments took each path. Each Step keeps its own figures,
  wherever it sits.
- **Limits count every path**: the version's limits on Steps (today the 10 HTTP steps) count the
  Steps of all paths; nesting has no limit of its own.

## Considered options

- **A free graph.** It allows merging paths anywhere and loops, at the cost of validating dangling
  nodes and cycles in every editor, in the contract and on Publish; the jumps it adds over nested
  blocks are rare and hard to follow.
- **An entry Condition on the Automation, checked before the Enrollment.** It duplicates a
  Rule that enrolls.
- **Two-valued engagement tests, untracked read as "not opened".** It would quietly resend to
  everyone who refused tracking.
- **Forbidding a test of a Step in a sibling path.** After two paths rejoin, "opened the email of
  the `yes` path" means something for those who took it; unknown already covers the rest.

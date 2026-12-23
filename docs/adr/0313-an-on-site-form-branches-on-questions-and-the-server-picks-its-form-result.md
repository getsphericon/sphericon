---
status: accepted
build: [3260, 3261, 3262, 3263, 3264, 3265, 3266]
terms: [Form result, Quiz]
---

# An On-site form branches on Questions, and the server picks its Form result

Amends ADRs 0094 and 0095. An On-site form has two fixed steps today, one that captures and one that
thanks. A Quiz asks questions, leads each visitor down a path by the answers and ends on a result
("this plan suits you"), with the email asked on the way. ADR 0084 measures on-site campaigns against
Drip's, whose quizzes pick an outcome by the combination of answers, with a default and no score; the
form and quiz builders read for it add points, partial answers and actions in the form.

> **Amended by [[0360-a-form-observation-is-dated-by-its-age-and-names-a-form-step]]:** `reached` is
> counted in a step rollup of its own beside the daily rollup, which gains no dimension.

## Decisions

- **A form is a graph of Form steps.** A Form step that holds a Question leads to the next one by its
  conditions on the answers, the first that matches winning, or to its default step. A Question offers
  one or several choices fixed at authoring; there is no free-text Question, since a condition on
  typed text cannot be checked reliably.
- **One Form step names the person, on every path to a Form result.** The Form submit happens there:
  its one `onsite_form.submitted` Event (ADR 0086) carries the answers, the path and the Form result's
  id. After it the visitor sees only the Form result. A Quiz that asks for no contact is not offered:
  without a Contact no Rule has anything to act on.
- **The server picks the path and the Form result.** It recomputes both from the answers against the
  version the visitor saw (ADR 0085), drops the answers of Questions off that path and ignores any
  result the browser names. A Form result is chosen like a Form step: the first matching condition on
  the answers, else the default.
- **No score.** Points per choice and results by score range go beyond Drip's quizzes; they wait for a
  need.
- **Answers are the Event's; a Custom field only when it is empty.** Every answer stays in the Event's
  properties. A Question mapped to a Custom field fills it under ADR 0086's rule, only when the known
  Contact's field is empty; a Rule overwrites it on a later Quiz when the author wants that.
- **The form still acts on nothing.** A Tag, an enrollment or a discount follow from a Rule over the
  Event's Form result or answers, as ADR 0086 has it.
- **A step funnel, as a figure.** The browser reports each Form step reached as a `reached`
  observation beside `shown`, `closed` and `clicked`, and the daily rollup of ADR 0095 gains the Form
  step as a dimension. It counts visitors who reached a step; it records no Event and touches no
  Contact. This replaces ADR 0095's "No step funnel yet".
- **Answers of a visitor who left are not kept.** Without a Form submit there is no record; a follow-up
  to an abandoned form is a Rule over `onsite_form.shown` without `onsite_form.submitted`.
- **Conditions read only this filling's answers.** A Form step or a block shown by a known Contact's
  attributes would need a per-Contact answer from the server or personal data in the cached public
  configuration, which ADR 0090 rules out.

## Considered options

- **Actions in a Form result** (apply a Tag, give a discount), as Drip's outcomes offer: rejected for
  the second action model ADR 0086 already declined.
- **Trusting the browser's path and result**: rejected. A Form submit is typed by anyone through the
  public collect key (ADR 0088); a version that cannot change is what lets the server recompute them.
- **Keeping every partial answer**, as several builders do: rejected. An anonymous visitor's answers
  would need a record the model does not have and would rest on Tracker consent (ADR 0296).

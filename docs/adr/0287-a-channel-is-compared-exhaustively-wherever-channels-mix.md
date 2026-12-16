---
status: accepted
build: [2871]
---

# A Channel is compared exhaustively wherever Channels mix

> Amends [[0210-a-broadcasts-pages-and-contract-are-per-channel]] (its listed exceptions: Automation
> steps, Integrations, Suppressions).

## Context

ADR 0210 splits a Broadcast's pages by Channel and forbids comparing a Channel with a literal outside a Channel's
folder. It left three places undecided. In each of them Channels do mix: an Automation holds Steps of several, the
Integrations and the Suppressions are lists over all.

## Decisions

- **No page and no contract of the three is split.** A Step and an Integration's config are unions discriminated
  by their own kind already.
- **The rule of ADR 0210 applies to them**: a value per Channel, or per kind, is a table typed as a full record,
  and a branch is a `switch` with no `default`.
- **The exceptions leave the static check.** A new Channel then fails to compile in every place that has to
  know it.

## Considered options

- **A page per Step kind.** A Step is edited beside the flow it belongs to.

---
status: accepted
build: [2889, 2890]
---

# An Automation's report is per Channel and per Step

> Applies [[0211-workspace-analytics-are-per-channel]] to the report of an Automation.

## Context

The report adds `delivered`, `bounced`, `complained` and `clicks` over every Channel the Automation sends on.
Telegram reports no delivery and SMS no bounce, so a sum moves with the mix of Channels and not with the
messages. A Step's figures say how many were sent and what they earned, and not whether anyone clicked.

## Decisions

- **Delivery and engagement are reported per Channel**, a block for each Channel the Automation has sent on, with
  the figures that Channel has and none that is null because of it.
- **And per send Step.** A Step has one Channel
  ([[0081-a-send-step-is-on-one-channel-and-a-skip-moves-on]]), so its figures are that
  Channel's: what was delivered and what failed, clicks, unsubscribes, and opens on email.
- **People and revenue stay whole**: the Enrollments' results, the credited Orders and the Revenue per recipient,
  which already has its part per Step.
- **No rate is pooled across Channels.**
- **A Step's figures are summed over the versions that had it, and listed per version beside the sum**, as its
  sent figures are. An edit resets nothing.
- **`/site`, `/api` and MCP have the same shape.**

## Considered options

- **Per Channel only.** It does not say which message works.
- **Per Step only.** A reader adds up the Steps to see whether a Channel is worth it.

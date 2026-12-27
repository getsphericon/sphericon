---
status: accepted
build: [3187]
---

# A WhatsApp number has a limit and a standing of its own under its Connection's

Amends [[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]] (an Integration has no
limit of its own; a refusing account holds every Integration through it).

## Context

ADR 0327 made the Provider limit and the account's standing the Connection's, and left a cap on one route
under its account's to wait for a need. WhatsApp is that need. Its Connection is the customer's Meta app,
and each Integration is one business phone number of it. Meta limits the two apart:

- **throughput**, in messages per second, belongs to each number;
- the **messaging limit**, in people reached per rolling 24 hours, belongs to the business portfolio and is
  shared by its numbers.

Its refusals differ in the same way. A revoked token stops every number of the app. A locked Messaging
account or an unpaid one stops its own numbers, and another number of the same app may belong to another
Messaging account.

## Decisions

- **An Integration may have a per-second limit of its own, under its Connection's.** It is the one the
  Provider reports for that route: a WhatsApp number's throughput. A send spends both, all or none, and a
  Broadcast is paced by the lower.
- **A number paced by its own limit is a sending account of its own**
  ([[0398-the-queue-holds-a-few-recipient-jobs-of-each-sending-account]]): it holds its own places and pace,
  so two numbers of one Connection each send at their own rate, together within the Connection's limits.
- **Nobody sets it by hand.** A user lowers the limit on the Connection, as ADR 0327 has it.
- **The 24-hour limit stays the Connection's alone.** The messaging limit is read with each number, and the
  Connection keeps the lowest one read.
- **A refusal is held by what it is about**, and the adapter says which:

  | Meta's code                 | About                                          | Holds                                           |
  | --------------------------- | ---------------------------------------------- | ----------------------------------------------- |
  | 0, 190, 10, 200             | the app's token and permissions                | the Connection, so every Integration through it |
  | 131005, 131031, 368, 131042 | the number, its Messaging account, its payment | that Integration alone                          |

  A number that is not connected at Meta holds its own Integration too. The reason is `provider_refused` in
  each case.

- **One Needs attention item per cause**: on the Connection for its refusal, on the Integration for its own.
- **A refusal is lifted where it stands**: the Connection's by new credentials, the Integration's by saving
  it again.
- **Every other Provider stays as ADR 0327 has it.** An adapter that reports no limit and no refusal for the
  route alone gives its Integrations neither.

## Considered options

- **The Connection's limit alone.** Numbers of one app would share the throughput of one number.
- **Both limits on the Integration.** Two numbers of one portfolio would each take the whole messaging limit
  and overrun it together.
- **Every refusal on the Connection.** One locked number would stop the others.

## Consequences

- Numbers of two portfolios behind one Connection share the lower messaging limit. A Connection per
  portfolio avoids it.
- Two numbers of one Messaging account each learn of its refusal from their own send or check.

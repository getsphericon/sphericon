---
status: accepted
build: done
---

# A large callback is recorded in several transactions

Amends [[0254-a-providers-inbound-callbacks-are-parsed-by-its-go-adapter]] (write before answering).

## Context

One callback may hold 5,000 facts, and they were all recorded in one transaction. A Delivery notice takes
several statements (the Contact and the message it names, its Event and the Suppression that follows, the
jobs of both), so 5,000 bounces took near the request's time limit on a loaded machine, and past it once.
A request that ran out of time kept nothing, and the Provider sent the same batch again, for ever. The
transaction also held a Destination lock for every address of the batch until it committed.

## Decision

- **A callback's facts are recorded 500 to a transaction**, each holding the Destination locks of its own
  notices. A callback of up to 500 facts is still recorded whole or not at all.
- **A callback that holds any inbound text is recorded whole, in one transaction, whatever its size.**
  An SMS update carries no time, so each try dates a STOP and a START by its own clock. With a STOP in
  one part and a START in a later one, a try cut off between them would leave the retry dating the START
  after the STOP, and lifting the opt-out, where in one transaction the two tie and the refusal stands
  ([[0154-consent-observations-apply-in-the-order-they-occurred]]).
- **A part that fails does not hold back the parts after it.** One fact can fail for minutes (a notice
  for a Test send still awaiting its provider receipt), and the refusals behind it must not wait. The
  remaining parts are written while the request has time, and the errors are answered together.
- **The answer is still given only when every fact is kept.** A failure answers as before, and the parts
  committed by then stay. The Provider sends the same batch again, and what was recorded is not recorded
  twice, by the receipts of its facts, so each try gets further.
- **What a batch of notices looks up is read once per transaction**: their Contacts, their messages and
  whether a Test send went to their addresses.

## Considered options

- **Reading in batches alone.** It saves about a tenth of the time of a first recording: the writes are
  what takes it.
- **Keeping the callback and recording it in a job.** It answers at once, but the kept batch holds
  addresses, which an Erasure would have to reach, for a table of its own.
- **One transaction with fewer statements.** It needs the Events, the journal and the jobs of a whole
  transaction written in batches by the bus, and its time still grows with the batch.

## Consequences

- A callback that failed partway is visible in part until its retry: some addresses are suppressed and
  others not yet.
- Once a part has committed, a signature that leaves the body out stays held to that body, though the
  request failed: the Provider's retry of the same body passes, another body under it does not.
- An acknowledgement to a Provider after a commit (a pressed Telegram button) follows the transaction
  that recorded the press.

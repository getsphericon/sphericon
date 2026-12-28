---
status: accepted
build: [2837, 2838]
---

# A Broadcast's review answers all that Schedule would say

> Amends [[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]]
> (what the review carries) and
> [[0149-a-broadcasts-audience-is-chosen-explicitly-and-counted-before-it-is-armed]] (the count is also in
> the review).

## Context

An agent preparing a Broadcast should learn what is wrong with it before it asks for the send. The
review operation is nearly that: it needs no right to send, shows the authors and the hosts, and refuses a
missing audience or an unverified From as Schedule does. The rest is spread out. The count of Recipients
comes from the Segment's preview or from Schedule's answer, the Content checks from the email lint, the
Send cap's warning from the console, and a missing postal address from the refusal itself.

One warning exists nowhere. A Sending domain that has sent little has no reputation, and a large first
send from it is filtered or deferred. Google and M3AAWG ask senders to raise a domain's volume gradually,
and none of them publishes a schedule. The app cannot tell a new domain from one that is warm in another
system.

## Decisions

- **The review carries what Schedule would answer now**: the count of Recipients, the Content checks'
  warnings, the Send cap's warning when the audience is larger than it lets out in a day (or, for a later
  start, when what goes before holds it back), and everything
  that would refuse the send.
- **Refusals are listed, not thrown.** A missing audience, an unverified From, no postal address, no
  Consent statement (ADR 0268) and an Integration that cannot send come back together, each with the code
  Schedule would refuse with. One call then shows all there is to fix. The review answers an error only
  when the Broadcast itself cannot be read.
- **It stays a read**: the scope that reads Broadcasts, no `mcp:send`, nothing stored. Schedule and Send
  keep every check of their own and do not require that the review was read.
- **The console's Schedule dialog reads the same review**, so a person and an agent see one answer.
- **The review takes a planned start**, so that a draft is warned of a maximum per 24 hours before it is
  scheduled. The Send cap and the Provider limit are judged at that time. Without it a draft is judged as if it started now and a scheduled Broadcast
  at its own time; a time in the past counts as now. It is read with the review and nothing is stored.
  A held Broadcast is not judged against the time, as before.
  The console names the time as its Schedule does (a local date and time on the Workspace's clock, or in
  each Recipient's zone), and the external API names an instant.
- **What goes before a planned start is sent from now until then.** The estimate walks from now, by the
  rule that decides ([[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]): what the sending
  Broadcasts have left goes from now, or from its due moment in a Local-time schedule; every scheduled
  Broadcast that starts earlier, however long before, goes from its own start with its estimated
  audience; and so do the messages of other accounts under the same Send cap or the same Connection's
  maximum. Only what has not gone by the planned start, and what still counts then, holds the Broadcast
  back. Needs attention judges a scheduled Broadcast the same way. An estimate from now, a review for
  now or a sending Broadcast's progress, takes the messages of other accounts to go at once.
- **A Broadcast within the Send cap's day is warned of the Send cap only for a start later than now**,
  when what goes before it under that cap holds it back at that start, as Needs attention says of it. One
  judged as starting now is not, whatever counts against the cap just then: a warning for now is about the
  size of the Broadcast, unless the Provider limit holds it back too.
- **A jump in a Sending domain's volume is a warning**: an email Broadcast of more than 1,000 Recipients,
  and more than twice the most its Sending domain sent in a day over the last 90 days. It advises starting
  with a smaller Segment. It never blocks.
- **The Provider limit of the Connection is warned of as the Send cap is**, here and in Needs attention:
  when what broadcasts may use of its maximum per 24 hours, less what is counted and what goes out
  through the same Connection before, does not let the Broadcast out at its start
  ([[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]). A Broadcast both limits hold back
  is warned of once, for the one that ends it later.
- **The rule covers a new domain, one gone quiet and a sudden jump alike.** 90 days without mail is when
  Spamhaus calls a domain cold. The factor of two and the 1,000 are our choice.

## Considered options

- **A flag on Schedule that stops before the send.** The check then lives in the call that sends: leave the
  flag out and the Broadcast goes. It would also need the right to send.
- **An automatic ramp of a new Sending domain.** A ceiling the Owner never asked for slows a domain that is
  already warm elsewhere, and no mailbox provider publishes the numbers to use. The warmup term of ADR
  0023 stays reserved.
- **Asking the Owner whether the domain is warm.** A warning that can be passed over needs no answer.

## Consequences

- Someone who moved a warm domain here is warned until the app has history of its own.
- The review runs a count of the audience, so it costs what the Segment's preview does.

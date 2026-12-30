# Delivery and engagement Events cover every send, and machine engagement is flagged, not dropped

Opens and clicks were recorded once per Broadcast recipient, only for Broadcasts, and counted whatever made the request;
delivery was inferred. A sender expects the full set (delivered, delayed, dropped, bounced, complained, opened, clicked,
unsubscribed) for every Outbound message: a Broadcast, an Automation step and, on request, a Transactional send. The names
of the Events are in [[0302-public-events-describe-changes-and-their-outcomes]].

## Decisions

- **The tracking token and the provider's message id name the Outbound message**, not the Broadcast recipient. Every
  surface is tracked the same way, and a Delivery notice is linked to its message by the provider's message id, which is
  stored with the send. There is no header or tag of our own.
- **Every open and click is an Event.** "First" and "unique" are derived.
- **`machine` is a flag on the Event**, set from the user-agent (a maintained library's list) and from the iCloud Private
  Relay egress ranges that Apple publishes. Apple publishes no list for Mail Privacy Protection itself, and the Private
  Relay list is known to be incomplete, so detection is a partial signal. Neither the address nor the user-agent is stored.
  There is no timing heuristic: its false positives cost more than it catches.
- **An open through a mailbox provider's display proxy is the person's.** Gmail and Yahoo load a message's images through
  a proxy to show it; the code lists these proxies. A click through one is a machine's.
- **A machine Event is kept, counts in no rate and starts nothing.** Kept, so that a wrong detection can be fixed later.
  Machine opens are counted beside the human ones, and an open figure says that its confidence is low
  ([[0189-an-open-figure-carries-low-confidence]]).
- **The Outbound message carries the results**: delivered, bounced, complained, and the first human open and click. It is
  the one record every surface has, and reading a stamp is faster than counting Events. The stamps follow the Events
  asynchronously and keep the earliest observation
  ([[0113-outbound-message-projections-follow-events-and-keep-the-earliest-observation]]). `email.delayed` and
  `email.dropped` are Events only.
- **An engagement rate is over the tracked Broadcast and Automation messages of one Channel**, one count per message, not
  per person, so it stays in [0, 1] ([[0211-workspace-analytics-are-per-channel]]). An Automation's own report counts
  every open and click.
- **An open, a click and an unsubscribe may start an Automation**, also when the message is the Automation's own. One
  active Enrollment at a time and the Entry policy bound the loop
  ([[0127-an-automation-may-enroll-a-contact-again-one-enrollment-at-a-time]]), and an author who does not want it filters
  the Trigger by what sent the message ([[0180-a-property-test-runs-in-postgres-as-one-sql-json-path]]).
- **A message is tracked only while its Destination's Engagement tracking consent allows it**
  ([[0120-engagement-tracking-is-consented-per-destination]]).
- **A Transactional send is tracked only when its request also asks for it** (`track`, off by default). It stays
  Transactional ([[0005-transactional-send-surface]]): no unsubscribe link, the same Suppression rules.

## Considered options

- **Drop machine Events**: the loss is permanent, and a wrong rule cannot be fixed.
- **Count from Events with no stamps**: every report would count Events on each read.
- **Stamps on the Broadcast recipient.** We did this and dropped it: an Automation's message has no recipient row.
- **Leave an Automation's own messages out of its Trigger.** We did this and dropped it: the Entry policy already bounds the
  loop.
- **A header or tag of our own to link a notice**: the provider's message id is already stored, and providers return it.

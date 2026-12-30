---
status: accepted
build: [4012, 4013, 4014, 4015, 4016, 4017, 4018, 4019, 4020, 4021, 4094, 4095, 4011, 4060]
---

# A Workspace keeps one list of Results, each credited to the last click on any Channel

Extends [[0064-revenue-is-read-from-order-events-and-credited-to-the-last-clicked-message]] and
[[0083-clicks-on-every-channel-and-attribution-across-them]] (their credit, of Orders alone, serves any Event the
Workspace names). Amends [[0192-a-splits-paths-are-compared-with-its-first-by-a-test-that-may-be-read-at-any-time]] and
[[0163-a-workspaces-control-group-receives-no-marketing]] (what their reports compare).

## Context

Reports say what a message led to only when that is an Order. A Workspace that works for trials, bookings or finished
lessons sees clicks and nothing after them. An Automation has a goal event, which answers another question: why an
Enrollment ended. It counts people who never clicked, and misses those who convert after the Enrollment ended. A Broadcast
has no goal at all.

A person gets messages on several Channels, from Broadcasts and Automations at once. A goal set on each of them would let
every one claim the same trial, and their sum would exceed the trials there were.

## Decision

- **A Workspace has one list of Results**, at most 20 and empty at first. A Result has a name and an Event matcher
  (ADR 0133). Every report on every Channel reads that list. No Broadcast or Automation has Results of its own. While it
  is empty the reports show Orders and Revenue as before, and the console suggests the goals of the Workspace's Automations.
- **The Owner and the Admins edit it**, as they do the Attribution window; every Member reads it.
- **A matcher may name any Event a goal may, except an Event about a message.** A click is what earns the credit, so it is
  never a Result.
- **A reply is no Result yet.** Most people reply without a click, so nearly every reply would be credited to nothing. It
  needs a rule of its own, a credit to the message replied to.
- **The credit is the Order's**: the Contact's last human click on any Channel inside the Attribution window, on a message
  of a Broadcast or an Automation. An open, a view, a read or a delivery earns nothing. A Result with no such click is
  counted for the Workspace and credited to nothing.
- **An order Event is a Result only as the shop's server reports it** (ADR 0355), and Order Completed takes the credit its
  Order has, so a report never credits the count to one message and the Revenue to another. An order Event of the tracker
  is no Result: a shop that sends both would count twice. Any other Event of the tracker may be one, as it may be a goal.
- **A cancelled or refunded Order keeps its Result**: the payment happened. Revenue shows what was taken back.
- **A Result carries no amount.** Revenue stays the sum of Orders, and a price put on a trial would mix with it.
- **The credit is found when the Event is recorded, and kept.** A later change of the Attribution window moves no credit,
  and a click that arrives late is not looked for.
- **An Event of an unknown Visitor counts for the Workspace, credited to nothing.** Once Identify gives it a Contact, the
  credit is looked for then, so a past day's figure may grow. A guest's Order stays uncredited, as before, and so does its
  Result.
- **An Event loaded as history is credited too**, as a Backfill's Order is. A Split still leaves it out (ADR 0192).
- **A new Result is credited for the past**, in the background, with the window of that moment. A change of its matcher
  credits the whole past anew, and the console warns before it is saved: one chart never holds two meanings. Who needs the
  old figures adds a second Result. The report says so while that runs. Removing a Result removes its credits and no Event.
- **A credit follows its message's tracking, as an Order's does**: a person's refusal removes it, and a Workspace default
  turned to no tracking leaves it in the count and out of the rate. Erasure removes the credits of the person's Events.
- **Reports show every Result; the rate counts messages.** Three lessons after one click are three Results. The rate is the
  share of tracked messages with at least one, so it stays within 100%.
- **Over a period, a count is by the Result's day and a rate by the message's.** A trial of 2 December after an email of
  30 November counts in December, as Revenue does, and raises November's rate. The Summary says which is which.
- **A page that shows one Result opens on the first of the list**, whose order the Owner and the Admins set; an
  Automation's report on the one with the matcher of its goal, if there is one.
- **`/site`, `/api` and MCP give the list and the same figures.** Changing the list there needs the same permission.
- **The goal event stays the reason an Enrollment ends**, shown among the outcomes. The main figure of an Automation's
  report is its credited Results, those after the Enrollment ended included.
- **A Split and the Control group compare every Result, by Events and not by credits**: a holdout has no clicks. The Events
  are read when the report is, so a new Result is compared at once, in earlier versions and ended periods too.
- **A Split gives, per path, the share of counted Enrollments with the Result within the Conversion window**, read as its goal
  rate is: from live Events that had their Contact when they were recorded. What an Identify links later is in the Summary
  and not here.
- **The Control group's report gives the share of Contacts with the Result in the period**, from the Events the Summary counts
  that have a Contact, loaded history by its own time included, as its Orders are read.
- **Only a Split's goal, click rate and Revenue per recipient are called significant** (ADR 0192). A Result shows its difference
  and interval with no verdict, since among 20 comparisons at 95% one is expected to pass by chance. In a Split its interval is
  at the level of the other figures, and it is not one of the comparisons that level is divided over: a longer list changes no
  verdict.
- **The Control group's report calls nothing significant**, Orders included: every figure has its difference and its interval,
  as ADR 0163 gave them.
- **The console shows the picked Result in a Split, and all of them in the Control group's report**, in the list's order. No
  figure is hidden for being close to another, such as Order Completed beside the share of Contacts with an Order. `/site`,
  `/api` and MCP give every Result in both.
- **A Broadcast's Split test picks no Winner by a Result.** The test ends after a fixed time, and Results may come days
  after the click. Its report shows them by Variant. A Result by Variant has no interval and no verdict: the only
  comparison of a Split test that says anything of significance is the one on its winner metric (ADR 0152).
- **An On-site form takes no credit** (ADR 0095). Its own figure stays Captured revenue.

## Consequences

- It is built in three parts: the list, the credit and the three reports (Summary, Broadcast, Automation); then the Split
  and the Control group; then the Workspace reports of `site` and mobile push.
- Recording an Event that matches a Result looks up one click. On 2.4 million Events a month that took about 0.3 ms, and a
  month's report over kept credits about 0.1 s.
- The Summary shows one Result at a time, with the Channels ranked by it.
- Web push, mobile push and `site` count in every report by the same rule.
- A credit says which message was clicked before the Result, not that it caused it. The Control group measures that.
- With Link identity tokens on (ADR 0160), a click makes an anonymous Visitor known, and a holdout has no clicks. A Result that
  the tracker reports is then found more often for those who got messages, and the difference reads too high. A Split's goal
  has this already. A Result the customer's server reports does not.

## Considered options

- **A goal on each Broadcast and Automation**, as Braze and Customer.io have: set again for every send, and several of them
  claim one Result.
- **Credit for an open or a delivery**: mail clients open messages by themselves, and a delivery shows no interest.
- **Credits found when a report is opened**: a change would need no recount, but a frequent Event took from 7 s to over
  40 s in the same measurement.
- **The goal event as the credited figure**: ending an Enrollment and crediting a message have different rules, and one
  number cannot follow both.
- **A verdict on Orders for the Control group**: its interval is made for one reading and the report is opened at any time, so
  a verdict needs another test, and a Workspace that sells nothing would still get none.
- **Only server Events in a comparison**, or a mark on each Visitor that a click made known: the first drops the Results of people
  who signed in themselves, the second adds a state to keep for one setting that is off by default.
- **The name Conversion**: the Conversion window is a Split's, and it credits nothing to a click.

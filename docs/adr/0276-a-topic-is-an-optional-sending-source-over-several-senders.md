---
status: accepted
build: [2849, 2850, 2852, 2853, 2854, 2855, 2856]
---

# A Topic is an optional Sending source over several senders

> Amends [[0001-send-eligibility-model]] (hand-authored Topics were refused as the consent unit; they are
> now an optional one), [[0012-bulk-sender-compliance-one-click-unsubscribe]] (the source a link carries),
> [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]] (what the page lists) and
> [[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]] (a series may have a Topic).

## Context

A person opts out of everything, of all Broadcasts, or of one Automation. Nothing stands for the subject
of the mail. Someone tired of promotions that five Automations send has to leave each of them, and a
sixth, published next month, writes to them again. The Automation is the Workspace's way of working; the
person knows what the mail is about.

ADR 0001 refused Topics because nobody wants to author consent categories before sending. That is a
reason against a required Topic, not against one a Workspace adds when it has several senders on a subject.

## Decisions

- **A Topic is a named entity of the Workspace and a kind of Sending source.** An Automation, a Broadcast
  series and a Broadcast each belong to one Topic or to none. With none, everything works as before.
- **Any opt-out that covers a message stops it.** A Broadcast is stopped by `everything`, `broadcasts`,
  its series and its Topic; an Automation's message by `everything`, its Topic and the Automation. So
  giving a Broadcast a Topic never reaches someone who left all Broadcasts.
- **A Topic can be added at any time, and not changed or removed once a message has gone out.** Adding
  one only narrows who is reached. Moving an Automation to another Topic would bring its mail back to a
  person who refused the first, and only the person lifts a refusal (ADR 0121). A sender given the wrong
  Topic is made again.
- **A message's link carries the Topic when its sender has one**: the one-click `POST` and the first
  action of the Preference page both opt out of the Topic. A message keeps the source it was sent under,
  so a link sent before the Topic was added still names the Automation or `broadcasts`.
- **An email opt-out of a Topic skips covered Steps in its Automations**, in active and later
  Enrollments. An Automation can configure an exit that matches the Topic opt-out and ends its own
  active Enrollments. A return restores eligibility for future sends subject to the other send
  checks. Skipped sends keep their outcomes (ADR 0127).
- **It is credited to the sender whose message provoked it**, as well as naming the Topic, so a Broadcast's
  or an Automation's report does not lose the unsubscribes a Topic takes.
- **A person receives a Topic until they leave it.** There is no Topic that a person has to join: an opt-out
  is what is recorded, never a subscription. An opt-out is of one Channel; on SMS and web push it stays
  Channel-wide, as ADR 0077 and ADR 0179 decide.
- **The Preference page nests**: everything, then each Topic, then the Automations and series of it that
  the Destination received from or left. A sender with no Topic has a line of its own. Every Topic that is
  not archived is listed, whether or not the person received from it: its name is written for them, so it
  publishes nothing internal, and they can leave a subject before the first message. While a Topic stands
  opted out, what is under it shows as covered and offers no return of its own.
- **A Topic is archived, never deleted**, so its opt-outs stay. An archived Topic takes no new sender and
  leaves the page, and its opt-outs go on stopping messages. It is not archived while an active Automation,
  an active series or a scheduled Broadcast belongs to it, and an Automation of an archived Topic is not
  activated. It can be restored. Its name may change at any time.
- **A Topic only subtracts.** It is no audience: a Segment has no condition on it (ADR 0213). It is seen
  where every Sending source is: on the Contact's page, in the Contacts filter, the CSV export and import,
  the API and webhooks.

## Considered options

- **A required Topic.** Every Automation would wait on a consent category before its first send, which is
  what ADR 0001 refused.
- **Several Topics on one sender.** A person who left one of two has not said what to do with the other.
- **Automations and series only.** Promotions go out as Broadcasts most of the time, so leaving the subject
  would leave the person receiving it.
- **Moving a sender, with its old Topic's opt-outs copied onto it.** It keeps the refusals but writes
  thousands of opt-outs no person made.
- **One-click opting out of the Automation alone.** The person presses it on a promotion and gets the next
  one from the Automation beside it, which is when they report spam.
- **Topics a person has to join.** It needs a record of subscriptions beside the record of refusals, and the
  Confirmation already holds consent to be mailed at all.

---
status: accepted
build: [3085, 3093, 3094, 3095, 3096, 3097, 3098, 3099]
---

# Public events describe changes and their outcomes

> **Amended by [[0363-a-site-message-records-a-view-and-a-click-and-only-the-click-starts-anything]]:**
> on `site`, `message.clicked` names its Presentation, and `site.viewed` is recorded beside it.

Applies [[0301-the-contract-defines-each-system-event-and-where-it-can-be-used]].
Amends ADRs 0053, 0079, 0083, 0123, 0153, 0185 and 0211 for common message actions,
0013 and 0077 for email Confirmation naming, 0133 for field references, 0138 for
Suppression provenance, 0165 and 0212 for Enrollment identity and outcomes and 0263 for
the registry's aliases.

## A message has one send outcome and can have many observations

A marketer can ask who clicked any message. A recipient server accepting email and a
person reading it remain different facts. Use the same action across Channels for the
same fact, with a required typed `channel` and a discriminated payload where the data
differs. A Channel-specific fact keeps its Channel name.

| Public action         | When recorded                          | Distinguishing properties                                                 |
| --------------------- | -------------------------------------- | ------------------------------------------------------------------------- |
| `message.sent`        | The provider accepted the logical send | Channel, Outbound message id, surface, provider reference where available |
| `message.skipped`     | A recipient was finally skipped        | Same send identity and a closed skip reason                               |
| `message.failed`      | The send failed permanently            | Same send identity and a failure kind                                     |
| `message.unconfirmed` | The handoff may have succeeded         | Same send identity and the reason the answer is unknown                   |
| `message.delivered`   | The Channel reported delivery          | Channel, observation time and correlation where known                     |
| `message.undelivered` | The Channel reported non-delivery      | The delivery references and its reason code                               |
| `message.clicked`     | A tracked link was followed            | Channel, Outbound message id, link or tap target and machine flag         |

- This replaces the Channel-prefixed sent, delivered, undelivered and clicked actions.
  Change every reader together, including reports, attribution, delivery projections,
  consent withdrawal, engagement tests, analytics, SDKs and webhook samples. Use one
  canonical action in every public surface. No aliases, dual publication or summed
  old and new counters. Keep each Channel's own denominators.
- Commit exactly one final send outcome with each logical Outbound message, including
  a final skip or failure before a provider call. Fence stale workers. Repeated claims,
  individual Bindings, Holds and Deferrals add no outcomes. One accepted Binding makes
  that logical send Sent (ADR 0079). An Unconfirmed handoff is never retried and a
  later report does not create a second send outcome (ADR 0245). A refusal before a
  message exists and a Test send have no such outcome. Keep test notices diagnostic.
- A notice can arrive out of order or without a correlated message. Deduplicate by
  upstream identity in its Integration. Keep distinct observations, including repeat
  human clicks. Preserve the first valid final delivery state and the earliest stamps
  under ADR 0113. Never infer delivery for Telegram or web push. Keep email delay,
  drop, bounce (including `bounceKind`), complaint, open and reply distinct. A
  `whatsapp.read` remains a read. The new Channels of ADRs 0079 and 0083 use the shared
  actions for facts they actually report.
- When known, include the sending surface and the Broadcast or Automation, its version,
  Step and Enrollment for an Automation message. Preserve the source a recipient left
  separately from the message that prompted it. No raw provider error or response body
  in an outcome. Keep controlled diagnostic details on the owning resource.

## How a name is formed

A receiver routes on the name alone, so a name says what happened to what, and one word
keeps one meaning across the catalogue.

- A name is `<object>.<what happened>`, and the verb is a past participle. A noun goes
  before the verb only when a part of the object changed or was reached:
  `contact.tagged`, but `contact.field_changed`, `contact.consent_superseded`,
  `automation.goal_reached` and `<channel>.engagement_tracking_granted`. The noun is plural
  only when one Event covers several things at once: `contact.opt_outs_carried`.
- A fact that every Channel can have is `message.*`. A fact of one Channel starts with
  the Channel's name. A consent decision and a message from the person are a Channel's own
  facts, though several Channels have their like, so `*.confirmed`, `*.unsubscribed`,
  `*.resubscribed`, `*.engagement_tracking_*` and `*.received` keep the Channel's name:
  the action alone says which permission or conversation it is.
- `received` is a message from the person, never one that reached them. `replied` is a
  reply tied to a message that was sent.
- `confirmed` is a new, provable consent. `resubscribed` is a refusal lifted. On SMS a
  return is always a START, which is a new consent, so it is `sms.confirmed` with
  `liftedRefusal`, and there is no `sms.resubscribed`.
- `email.delayed` keeps its word: a Deferral is a send that the app itself holds back.
- A skip reason is not a name of an Event, and still takes no word that means the
  opposite in one: a send without a needed Confirmation is Skipped with
  `no_confirmation`, while `message.unconfirmed` says that the provider gave no answer.

The operational names stay as they are: `suppression.*`, `needs_attention.*` and
`instance_activity.*`. `audit.entry` is the one name that is not a fact: it delivers a
record of the log. `instance_activity.*` is named as an exception: what follows the dot
names the thing that something happened to, such as `instance_activity.workspace_created`,
not a part of an activity.

## Identity, consent and forms

- `contact.created` carries Contact source. Only creation records it. Welcome after
  double opt-in uses `email.confirmed` with `provenance = double_opt_in`.
  `email.confirmed` replaces `marketing.confirmed`. Keep `sms.confirmed` separate
  so the action alone specifies which permission the person gave. Keep carried and
  grandfathered consent as history. A return to all email through fresh proof can
  record both the return and Confirmation. Only the latter establishes the proof.
- Keep a Channel's unsubscribe, return, Binding and engagement tracking decisions
  distinct. Use typed scope, source id where applicable, origin and observation time.
  SMS START records keyword Confirmation when it establishes consent. Include whether
  it lifted an existing refusal. Telegram binds a new chat or records the return when
  a refusal was lifted without a new Binding. A repeat changes nothing. A superseded
  observation and carried opt-outs are evidence only. A human reply can end the
  Enrollment that sent the message under ADR 0131. An auto-reply cannot.
- `contact.field_changed` covers changes to core profile attributes and Custom fields.
  Use a tagged field reference (core attribute or Custom field key), operation
  (set or cleared) and the typed new value when set. Emit once per actual difference.
  Keep initial Custom field assignments. Creation alone covers initial core data. No old values.
  Exclude alias keys, consent, Tags and derived values.
  Keep Tag addition and removal separate. Preserve silent imports and Merge semantics.
- Retain ADR 0265's exclusion of alias changes. A caller already holding a Contact id can
  refresh a profile through the API. This gives no notification of a
  replacement. No consumer warrants distributing old and new personal addresses. A claim, an Identify and a Visitor reassignment can mean different things
  on a shared device (ADR 0171). Keep those in tracking diagnostics. No generic
  `visitor.identified` or `contact.updated` Trigger. A deliberate Merge produces only
  `contact.merged` on the survivor, without replaying profile changes (ADR 0128).
- Apply ADRs 0086, 0095 and 0296 to forms. Name the form, displayed version, step and
  device. Count actual shows, dismissals before success, one accepted submission per
  filling and URL actions only. A deliberate response can count without Tracker consent.
  No visitor tracking or replay of denied activity, preview counts or message credit.
  The form's click and a message's click remain different actions.

## Pair every Enrollment with its outcome

`automation.enrolled` begins one Enrollment. Its only possible ends are
`automation.completed`, `automation.goal_reached`, `automation.exited` and
`automation.failed`. Every Event names the same opaque Enrollment id, Automation id and
version. A terminal Event includes the last Step id when applicable. The id of the
Event itself is for deduplication. It cannot pair the two Events. A raw Enrollment key
may hold personal data and stays out.

Distinguish a configured exit, deactivation, a direct exit, an Automation-scoped
Telegram link and a reply to this Enrollment.
Use a closed reason on exit, including the matching action when one decided it.
Deactivation stays one exit per active Enrollment. Failures carry a category without
response excerpts. Publish with the winning transition, even for immediate endings.
Consumers can receive the end first. A skipped entry, a retry and a skipped send
never manufacture an Enrollment end. Erasure removes the Enrollment silently. Merge
keeps ADR 0128's single public fact, so a conflict ends the Enrollment locally with reason
`merged` and produces no separate exit. No per-Step event stream. Keep Step diagnostics on the path.

## Operational subscriptions

A bounce is a message observation. A Suppression can follow a series of soft bounces,
a complaint, a manual decision or an Import, including for a Destination with no Contact.
The delivery reports alone cannot synchronize the registry.

- Offer `suppression.added` and `suppression.lifted` through explicit subscriptions.
  Emit on the effective transition under the Destination lock. Use a stable
  Suppression id for the pair and a fresh one after a lift. Repeated reports, hash
  maintenance, Erasure and duplicate requests emit nothing. Retain the provenance of
  a historical import locally without delivering it. A lift gives no marketing consent.
- Require Suppression management authority as well as webhook management to enable
  these deliveries. Include Channel, reason, origin, occurrence time and the id.
  A receiver needing an address must resolve it through an authorized read while the Suppression
  stands. Keep the pair by id even if a lift arrives first. A receiver reconciles
  against active Suppressions when a lookup is missing. No raw
  Destination, hash or provider diagnostic in the webhook. A synthetic sample reveals
  no real record. A successful lift and its addition must be relatable without an
  active Contact. The rows still supply consent history under ADR 0141.
- Keep Audit and Needs attention under their own opt-in policies. Do not mirror every
  internal lifecycle transition. A Broadcast pause and recovery already have the
  blocked-item contract of ADR 0187. Publishing an Automation belongs to administration.
  A failed Enrollment belongs to the individual Contact's journey.

Apply ADRs 0021, 0116, 0120 and 0215 to every new variant. Delete personal profile,
inbound, form and Enrollment detail on Erasure. Retain only explicitly anonymous delivery
and aggregate evidence. Strip Contact, Enrollment and device references from retained
facts. Never restore identifying data on replay. Preserve special downstream erasure
instructions separately from the anonymous `contact.erased` Event. Drop queued personal
deliveries on Erasure. Require a decision about each property before a variant ships.

## Check the boundaries

Pair the ends of two concurrent orders of one Contact, even when the second ends
first. Verify that a configured exit can start another flow and a deactivation cannot. Distinguish a failed Step,
a final message failure and a temporary Hold. Exercise a send accepted at just one
Binding, a timeout followed by a provider notice, and a provider notice with no
message. Test repeated Suppressions, lift followed by re-add, a historical import,
a Destination with no Contact and an unauthorized subscription.

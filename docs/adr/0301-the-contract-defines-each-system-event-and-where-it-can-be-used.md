---
build: [3085, 3087, 3088, 3089, 3090, 3091, 3092, 3095, 3096, 3097, 3099, 3173]
terms: [System event catalogue]
---

# The contract defines each System event and where it can be used

Extends ADRs 0069, 0181, 0222 and 0287. Amends ADRs 0054, 0133 and 0153 on action
selection and ADR 0263 on the relationship between a bus name and a public action.

The registry and webhook samples can agree perfectly while the console omits a welcome
Trigger and the API accepts a Trigger on an erased Contact. An action being recorded, an
action being offered for a purpose and a particular occurrence being allowed to act are
three different questions.

## One declaration per fact

- TypeSpec owns the **System event catalogue**. Model the public Event as a discriminated
  union. Each variant declares its literal action, typed properties, supported Channels
  where applicable, permitted uses, filterable properties, identity requirements, data
  allowed out through a webhook, and what survives Erasure. Distinguish absent, nullable
  and redacted values. Use the same property types in the Event and the webhook wherever
  the two expose the same data. Give each action a human label and group in the console.
- Keep the bus of ADRs 0101 and 0263. Each context owns its domain events and maps them to
  typed public variants in the transaction of the change. Several internal event types may
  project the same public action. A bus name has no public meaning. An internal observation
  needs no public variant. A public fact is recorded once even when several consumers want it.
  Preserve internal job and journal decoding under ADR 0263. Generate the public
  projection policy on the types in their owning contexts. Check erasure and webhook
  methods against it, including the case where several producers share an action.
  Keep private domain payloads separate from the generated public shapes.
- Use [TypeSpec discriminated unions](https://typespec.io/docs/standard-library/discriminated-types/)
  for shape and [OpenAPI extensions](https://typespec.io/docs/libraries/openapi/reference/decorators/)
  for policy the schema cannot express. Carry policy on named variant models. Reuse the
  existing TypeSpec validation, OpenAPI generation, scopegen, Go and TypeScript clients.
  Generate the action sets, channel sets and capability tables from those declarations.
  No separately maintained YAML registry, database catalogue or runtime schema service.
- An Event selection distinguishes a System action from a customer action explicitly.
  Generate a closed choice per use for System actions. Keep the customer arm open, with
  arbitrary properties. Reserve system and explicit webhook namespaces across every intake
  and matcher, including case and padding variants. Reject unknown reserved names and
  attempts to pass a System action as a customer action. Keep order actions and page views
  in the customer arm. Instance activity has its own reserved type and trusted writer in
  the Activity Workspace. Its ordinary Events follow ADR 0231, including the ordinary
  consumer checks. Correct the contrary contract comment.
- Offer every permitted built-in choice before the first occurrence, including in a new
  Workspace. Distinct recorded actions supply customer suggestions only. Give API clients,
  SDKs and MCP the same choices and property descriptions as the console. Check them on
  save and Publish. Keep the usual checks for permissions, Definition use and Workspace
  ownership. Reject an impossible choice at its field. Free text cannot bypass the policy.

## Consumer matrix

The following table gives the intended capabilities. Expand each row into an explicit
decision for each variant in the contract. A new action or use without a decision fails
generation. Keep the capability table for explicit subscriptions separate from
System events. Both contribute to the webhook union. A dash excludes that use.
History means the Workspace Event log, including
the Contact's activity when linked. Count means an Event test in a Condition. Rule means
a Trigger event of a Rule. Start, exit, goal and wait are distinct Automation uses.
Webhook means a live delivery. Explicit means only an endpoint naming that action receives it.

| Action                                                                                          | History | Count | Rule | Start | Exit | Goal | Wait             | Webhook  |
| ----------------------------------------------------------------------------------------------- | ------- | ----- | ---- | ----- | ---- | ---- | ---------------- | -------- |
| contact.created, contact.tagged, contact.untagged, contact.field_changed, contact.score_reached | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| contact.merged, contact.erased                                                                  | yes     | –     | –    | –     | –    | –    | –                | yes      |
| contact.opt_outs_carried, contact.consent_superseded                                            | yes     | –     | –    | –     | –    | –    | –                | yes      |
| message.sent, message.skipped, message.failed, message.unconfirmed                              | yes     | yes   | –    | –     | –    | –    | –                | yes      |
| message.delivered on email, email.delayed, email.dropped, email.bounced, email.complained       | yes     | yes   | –    | –     | –    | –    | –                | yes      |
| message.delivered on SMS and WhatsApp, message.undelivered on SMS and WhatsApp                  | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| message.clicked, email.opened, email.replied                                                    | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| site.viewed                                                                                     | yes     | yes   | –    | –     | –    | –    | own message only | yes      |
| email.auto_replied                                                                              | yes     | –     | –    | –     | –    | –    | –                | yes      |
| sms.received, telegram.received, telegram.bound, whatsapp.received                              | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| whatsapp.number_changed                                                                         | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| telegram.unbound                                                                                | yes     | yes   | –    | –     | –    | –    | –                | yes      |
| email.confirmed, sms.confirmed, whatsapp.confirmed                                              | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| email.unsubscribed, sms.unsubscribed, telegram.unsubscribed, whatsapp.unsubscribed              | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| email.resubscribed, telegram.resubscribed, whatsapp.resubscribed, whatsapp.read                 | yes     | yes   | yes  | –     | –    | –    | –                | yes      |
| email.engagement_tracking_granted, email.engagement_tracking_denied                             | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| sms.engagement_tracking_granted, sms.engagement_tracking_denied                                 | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| telegram.engagement_tracking_granted, telegram.engagement_tracking_denied                       | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| whatsapp.engagement_tracking_granted, whatsapp.engagement_tracking_denied                       | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| automation.enrolled, automation.completed, automation.goal_reached, automation.exited           | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| automation.failed                                                                               | yes     | yes   | –    | –     | –    | –    | –                | yes      |
| onsite_form.shown, onsite_form.closed, visit.started                                            | yes     | yes   | –    | –     | –    | –    | –                | yes      |
| onsite_form.submitted, onsite_form.clicked                                                      | yes     | yes   | yes  | yes   | yes  | yes  | yes              | yes      |
| suppression.added, suppression.lifted                                                           | –       | –     | –    | –     | –    | –    | –                | explicit |
| needs_attention.opened, needs_attention.resolved, audit.entry                                   | –       | –     | –    | –     | –    | –    | –                | explicit |

`site.viewed` is the first view of each Presentation of a Site message. It starts and ends nothing, since a view
is only a chance to see, and a Wait for event asks it of the Enrollment's own message alone
([[0363-a-site-message-records-a-view-and-a-click-and-only-the-click-starts-anything]]).

This includes accepted features awaiting their own implementation. A variant becomes
selectable with its producer. Add the permitted combinations for each new Channel with
its implementation. Every Channel must explicitly support or exclude each shared action.
Only a selection whose entire Channel set permits the use is valid. For instance a
delivery Trigger must select SMS. The server refuses an unrestricted delivery Trigger.
A click Trigger can match all supported Channels. A webhook selecting one Channel gets
only that Channel. The selection is structural, independent of a user-supplied property
filter and its Boolean logic. Freeze the selected Channels for an armed definition at
Publish. A new Channel
must never silently widen an armed send. In a saved Segment, store that explicit set
on save. The same selection must cover each property in a filter. For example, a field
available only on SMS requires narrowing to SMS first. Typed keys declared by a System
action replace the open-ended keys of ADR 0133 only on that action.

Delivery infrastructure and operational failures can otherwise initiate more sends on
every failure. Keep them available for investigation and reconciliation. A Contact losing
a Binding is a record, not a reaction: `telegram.unbound` carries a `via` of `moved`, the
chat proving to be another Contact's by a start link, or `gone`, Telegram no longer
reaching it, which carries the machine flag. Neither is the person's decision about
messaging, which `telegram.unsubscribed` records, and the Contact that gains a moved chat
gets `telegram.bound`. One row cannot permit a use for one cause and refuse it for
another, so the `via` describes the occurrence and does not gate it. SMS delivery
reports retain their role as reachability observations. A return to a source can drive
a Rule that checks the source and how the return happened. Lifting a refusal by API
gives no Confirmation and restores no Enrollment (ADRs 0121 and 0270). A form view
or close alone gives no reason to start messaging someone.

## Check the occurrence too

- A reaction requires a live Event linked to a Contact when recorded. A later Identify
  can change a count and never replays a Trigger. A Backfill and an Import marked as
  history supply counts but trigger nothing and reach no endpoint. An empty webhook
  filter receives every ordinary live Event and no explicit subscription. Keep the
  Audit license check, attention baseline and per-endpoint signing. Show subscriptions
  and permitted synthetic samples from the same contract. A test delivery reaches only
  the selected endpoint and never enters history or triggers a reaction.
- Machine observations are diagnostic. Preserve the machine flag for receivers. Exclude
  them from behavioral counts and reactions. Keep separate machine figures. A Test send notice never
  triggers customer activity. Apply
  tracking consent on collection and withdrawal. For a cross-Channel engagement count,
  an untracked Destination on any selected applicable Channel makes the count unknown
  in both directions, including negation (ADR 0123). A narrower explicit Channel choice
  narrows that check. Keep engagement out of Scores (ADR 0129).
- Keep Rule causation, Automation chain, cooldown and Enrollment key protections. Apply
  the send lock to starts, Rule Firings and wakeups, including deferred evaluations.
  An existing Enrollment can still exit or reach its goal under that lock.
  An administrative deactivation records exits for history, counts and webhooks only.
  Authoring permission alone cannot start another campaign by ending the first one. Keep the
  same guards in job dispatch, delayed reads and preview. A named Send step's wait
  still matches that exact Outbound message under ADR 0124. Check Send eligibility
  independently on every actual send. A match grants no consent.

## What fails before release

Generate typed property constructors and selectors. Use closed TypeSpec variants, exhaustive
Go switches checked by the existing lint rules and exhaustive TypeScript records. Reject
missing or duplicate actions, missing capability or Erasure choices, impossible Channel
pairs, incompatible property operators, and webhook payloads without a matching schema.
Check that each projected variant has a registered producer and that each opt-in type
has an explicit subscription. Check the generated files for drift. Compare exact sets
in tests, including picker options, translations and samples.

A type cannot prove a producer emits on the right transition. Exercise each transition,
a no-op, duplicate delivery, rollback, history, erased identity and forbidden consumers
through the real publication path. Include negative contract fixtures for an unknown
reserved action, an email delivery Trigger, a customer action impersonating a System
event and a missing policy when a Channel is added. Verify that a new Workspace can
choose email confirmation and form submission and can subscribe to complaints alone.

---
status: accepted
---

> **Amended by [[0155-a-whatsapp-user-id-is-a-second-key-of-the-phone-destination]]:** turning
> marketing messages off inside WhatsApp is a Channel stop, and on again lifts it.

> **Amended by [[0211-workspace-analytics-are-per-channel]]:** a `/start` or an unblock that lifts
> a Telegram opt-out without a new Binding records `telegram.resubscribed`; `sms.unsubscribed`,
> `telegram.unsubscribed`, `telegram.bound` and `telegram.resubscribed` are kept like
> `email.unsubscribed`.

# Consent on the new Channels

> **Amended by [[0302-public-events-describe-changes-and-their-outcomes]]**
> Email Confirmation uses `email.confirmed`. SMS Confirmation stays distinct.

> **Amended by [[0274-an-email-confirmation-follows-the-person-to-a-new-address-and-a-phones-does-not]]:**
> a Confirmation of a phone never follows its Contact to a new number, and the write that changes it warns.

> **Amended by [[0215-facts-are-never-deleted-by-age]]:** every Event is kept, so there is no evidentiary class: a consent Event is kept like any other.

> **Amended by [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]]:** besides
> a Test send to the number its author types, the non-marketing message the app sends on Telegram
> is the Preference page's fresh link, which the person asked for; on SMS the page sends none, so a
> Test send is the only one. Transactional stays email-only.

> **Amended by [[0179-a-web-push-binding-reaches-a-contact-only-by-proof]]:**
> on web push the reversal in the Channel is an explicit subscribe (`subscribeToPush()` from a click),
> observed as `web_push.resume_observed`; a report a page view makes lifts nothing.

> **Amended by [[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]:**
> a CSV import takes the same consent columns as the batch upsert, and may record the old
> platform's opt-outs and Suppressions.

> **Amended by #962:** on Telegram any `/start`, bare or with a Start token, lifts the Channel-wide
> opt-out (see "A reversal made in the Channel lifts it").
>
> **Amended by #1037:** an SMS Confirmation, `imported` or `keyword`, is recorded with an immutable
> `sms.confirmed` Event, never `marketing.confirmed`, which stays email's. An Automation trigger is
> an action with no property filter, so a welcome email's Automation on `marketing.confirmed` would
> otherwise enroll every Contact whose phone consented. `sms.confirmed` is consent proof, kept
> whatever its age (ADR 0019).
>
> **Amended by #1041:** on SMS the `{{ unsubscribe_url }}` link of a text is Channel-wide too
> (`everything`), like every other SMS opt-out, so no source-scoped opt-out exists on SMS. A START
> from a number no Contact has lifts its opt-out and records its `keyword` Confirmation, keyed by
> the number, without creating a Contact. An opt-out keeps how the person stopped (`via`) for the
> Contact card.
>
> **Amended by #1236:** a new SMS opt-out of a Contact's number records the `sms.unsubscribed`
> Event, as a Telegram stop records `telegram.unsubscribed`, with how the person stopped (`via`)
> and the number. A STOP from a number already opted out records none (ADR 0114, ADR 0115).

Send-eligibility (ADR 0013) has four layers keyed by (Channel, Destination): Suppression, an
`everything` Unsubscribe, a source Unsubscribe, and a Confirmation that only a Workspace requiring
confirmed opt-in asks for. That fits email. The research on the map issue
(getsphericon/sphericon#916) found that every new Channel needs a
positive opt-in, that a STOP revokes all of a sender's marketing on the Channel (FCC 26-67,
GDPR, WhatsApp policy), and that providers report both a person's choice and a dead address.

## Decisions

- **Where consent comes from.** On SMS and WhatsApp a Confirmation is always required, whatever the
  Workspace's confirmed-opt-in setting, which stays an email setting. On Telegram and web push the
  Binding is the opt-in: it exists only because the person started the bot or allowed
  notifications. On mobile push the external push service holds it (ADR 0074).
- **How an SMS or WhatsApp Confirmation is recorded.** Through the API or an import, as `imported`,
  carrying the consent wording, its source and the brand in the `sms.confirmed` Event, from the
  customer's server; or as `keyword`, from a START the person sends, which an On-site form prefills
  with a Start token (ADR 0088). sphericon runs no SMS double opt-in of its own: a customer who needs a code uses their own
  app or a verification service and reports the result.
- **An opt-out made in the Channel is Channel-wide.** A STOP keyword (in the languages sphericon
  supports), `/stop` and a blocked bot on Telegram, WhatsApp's marketing stop and an unsubscribe
  button become an Unsubscribe with the `everything` scope of that Channel, not of the message's
  Sending source. WhatsApp's split between marketing and utility is not modelled: everything
  sphericon sends there is marketing. A source-scoped opt-out exists on these Channels only as a
  link to the unsubscribe page that the author puts in the message.
- **A reversal made in the Channel lifts it.** START or UNSTOP, WhatsApp's resume and an unblocked
  bot lift the Unsubscribe; on Telegram any `/start` does too, a bare one or one with a Start token
  (ADR 0076: a bare `/start` still creates no Contact and no Binding, and from a Destination with
  no opt-out it records nothing); on SMS and WhatsApp a START also records a Confirmation with the
  provenance `keyword`, since the person asked to receive again.
- **A dead address is not an opt-out.** A web push 404 or 410 and a deactivated Telegram user remove
  the Binding (`<channel>.unbound`). An SMS number the provider reports as not existing is
  suppressed like a hard bounce. Ambiguous failures (WhatsApp `131026`, an operator refusing
  mass SMS, an unknown-state report) record nothing beyond the failed message. A mobile push
  service saying the person is not subscribed makes the message Skipped and is not recorded.
- **sphericon sends no compliance replies.** The confirmation of a STOP or a START is a provider's
  auto-reply where it has one (Twilio) and otherwise the customer's: the FCC rule allows one and
  does not require it. So no non-marketing message is sent on these Channels and Transactional
  stays email-only.
- **An opt-out that arrives outside the Channel** (an email saying "no more SMS") is recorded by
  hand in the app or through the API, for any Channel, as for email today.

## Consequences

- An SMS or WhatsApp audience starts empty until the customer asserts Confirmations.
- A STOP on one Sending source's message silences every Broadcast and Automation on that Channel.
- Eligibility is checked per message at send time, as it is for email, so an opt-out takes effect
  at once.

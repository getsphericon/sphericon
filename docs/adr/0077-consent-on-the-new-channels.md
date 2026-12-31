# Consent on the new Channels

Send-eligibility ([[0013-double-opt-in-confirmation]]) was made for email: Suppression, an `everything` Unsubscribe, a
source Unsubscribe, and a Confirmation asked for only in some cases. The research on the map issue
(getsphericon/sphericon#916) found that every new Channel needs a positive opt-in, that a STOP revokes all of a sender's
marketing on the Channel (FCC 26-67, GDPR, WhatsApp policy), and that providers report both a person's choice and a dead
address.

## Decisions

- **Where consent comes from.** On SMS and WhatsApp a Confirmation is always required, whatever the Workspace asks of its
  email. On Telegram and web push the Binding is the opt-in: it exists only because the person started the bot or allowed
  notifications. On mobile push the external push service holds it (ADR 0074).
- **How an SMS or WhatsApp Confirmation is recorded.** Through the API or a CSV import
  ([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]), as `imported`, with the
  consent wording, its source and the brand, from the customer's server; or as `keyword`, from a START the
  person sends, which an On-site form prefills with a Start token (ADR 0088). sphericon runs no SMS double
  opt-in of its own: a customer who needs a code uses their own app or a verification service and reports the
  result.
- **Each Channel's Confirmation has an Event of its own**: `sms.confirmed` and `whatsapp.confirmed` beside
  email's `email.confirmed`. The action alone then says which permission the person gave, so an Automation that
  welcomes people to email does not enroll everyone whose phone consented.
- **A phone's Confirmation stays with its number.** It never follows its Contact to a new one, and the write
  that changes the number warns
  ([[0274-an-email-confirmation-follows-the-person-to-a-new-address-and-a-phones-does-not]]).
- **An opt-out made in the Channel is Channel-wide.** A STOP keyword (in the languages sphericon supports),
  `/stop` and a blocked bot on Telegram, turning marketing messages off inside WhatsApp
  ([[0155-a-whatsapp-user-id-is-a-second-key-of-the-phone-destination]]) and an unsubscribe button become an
  Unsubscribe with the `everything` scope of that Channel, not of the message's Sending source. WhatsApp's split
  between marketing and utility is not modelled: everything sphericon sends there is marketing.
- **The link an author puts in a message is source-scoped on Telegram and WhatsApp, and Channel-wide on SMS and
  web push.** An SMS opt-out of any kind is of `everything`, so no source-scoped one exists there; web push
  follows it ([[0179-a-web-push-binding-reaches-a-contact-only-by-proof]]).
- **A reversal made in the Channel lifts the Channel-wide opt-out.**
  - On SMS and WhatsApp a START or UNSTOP lifts it and records a Confirmation with the provenance `keyword`,
    since the person asked to receive again. Without that Confirmation nothing could be sent: a stop withdraws
    the one that stood. On WhatsApp this includes START with a Start token and lifts every earlier
    source opt-out of the number as well, each by its own time (ADR 0154). Each lifted opt-out of a
    Contact records its own `whatsapp.resubscribed`. A recent Preference page link can lift one source
    but never the Channel stop and never records a Confirmation (ADR 0121).
  - Turning marketing messages on again inside WhatsApp lifts it too, but records no Confirmation: that control
    says nothing of consent. The source opt-outs stand.
  - On Telegram any `/start`, bare or with a Start token, and an unblocked bot lift it. A bare `/start` still
    creates no Contact and no Binding (ADR 0254), and from a Destination with no opt-out it records nothing. A
    return with no new Binding records `telegram.resubscribed` ([[0211-workspace-analytics-are-per-channel]]).
  - On web push it is an explicit subscribe from a click (`subscribeToPush()`). A report a page view makes lifts nothing
    ([[0179-a-web-push-binding-reaches-a-contact-only-by-proof]]).
- **A number no Contact has keeps its consent.** Its STOP and its START count, the START's `keyword`
  Confirmation is keyed by the number, and neither creates a Contact.
- **A new opt-out is an Event of the Contact** (`sms.unsubscribed`, `telegram.unsubscribed` and their like) with
  how the person stopped. A stop from a Destination already opted out records none (ADR 0114, ADR 0115).
- **A dead address is not an opt-out.** A web push 404 or 410 and a deactivated Telegram user remove the Binding
  (`<channel>.unbound`). An SMS number the provider reports as not existing is suppressed like a hard bounce. Ambiguous
  failures (WhatsApp `131026`, an operator refusing mass SMS, an unknown-state report) record nothing beyond the failed
  message. A mobile push service saying the person is not subscribed makes the message Skipped and is not recorded.
- **sphericon sends no compliance replies.** The confirmation of a STOP or a START is a provider's auto-reply
  where it has one (Twilio) and otherwise the customer's: the FCC rule allows one and does not require it.
  Transactional stays email-only. The only non-marketing messages on these Channels are a Test send to the
  number its author types (SMS and WhatsApp) and, on Telegram, the Preference page's fresh link, which the
  person asked for ([[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]]).
- **An opt-out that arrives outside the Channel** (an email saying "no more SMS") is recorded by hand in the app
  or through the API, for any Channel, as for email. An import may bring the old platform's opt-outs and
  Suppressions.

## Consequences

- An SMS or WhatsApp audience starts empty until the customer asserts Confirmations.
- A STOP on one Sending source's message silences every Broadcast and Automation on that Channel.
- Eligibility is checked per message at send time, as it is for email, so an opt-out takes effect at once.

## Considered options

- **One `marketing.confirmed` Event for every Channel.** We did this and dropped it: an Automation started by an
  action with no filter on its Channel would send its welcome email to everyone whose phone consented.

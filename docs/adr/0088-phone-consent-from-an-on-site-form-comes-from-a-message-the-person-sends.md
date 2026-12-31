---
build: [4454]
---

# Phone consent from an On-site form comes from a message the person sends

An On-site form (ADR 0085) posts through the tracker's public collect key, so a submit proves only
that some browser typed an address or a number. In the US the
seller carries the whole burden of proving consent, and consent typed by someone else is none; in
Germany double opt-in documents an email consent and proves nothing about a phone, and the DSK
rates SMS codes as weak evidence. The legal targets are the US and the EU. While charting, the map
(getsphericon/sphericon#948) allowed reopening ADR 0077 so that a form could check a phone with a
code sent through the customer's SMS Integration (getsphericon/sphericon#954).

## Decisions

- **No codes.** A form that makes the Instance send an SMS to any number typed in is the textbook
  SMS-pumping target (OWASP OAT-003), and Twilio, AWS and Braze bill the sender: the customer, and on
  a self-hosted Instance only the customer. A code is also a message before consent, which ADR 0077
  rules out. ADR 0077 stands: sphericon runs no SMS double opt-in of its own.
- **The phone writes first.** A form's SMS element opens an `sms:` link prefilled with
  `START <token>` on a phone, as Klaviyo's tap-to-text and Attentive's Two-Tap do, and shows the same
  as a QR code on a desktop. The token is a Start token (ADR 0254) issued to
  the current Visitor. Nothing is sent to the number before the person writes. The START records a
  Confirmation with the existing provenance `keyword` and lifts an opt-out, as ADR 0077 already has
  it; a provider that recognises START with trailing text also lifts its own block.
- **A valid token ties the number to whom it was issued.** The Confirmation is recorded on the (Channel,
  number) in any case. A token issued to a Contact gives it the number, when the Contact has no phone and
  no other Contact holds the number; if another Contact holds it, the message is that Contact's. What a
  token issued to a Visitor starts reaches a Contact only when a proven Identify hands the Visitor's
  Bindings over, as for a chat: a form posts through the public collect key, and a claim hands over
  nothing ([[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]]).
- **A phone field gives no consent.** A number typed into a form is only a Contact attribute (ADR
  0086).
- **The element names its Integration,** the Channel's default unless the author picks another; it
  must receive inbound messages. Publish is refused (409, ADR 0065) while that
  Integration is disabled, archived or receives no inbound messages. A customer whose provider
  cannot deliver inbound messages collects no SMS consent through forms.
- **The confirmation text after opt-in** that CTIA asks for is the provider's START auto-reply where
  it has one (Twilio's Advanced Opt-Out); otherwise the customer's welcome Automation triggered by
  `sms.confirmed` sends it, as a marketing message after consent. sphericon still sends no
  compliance replies (ADR 0077).
- **The exact disclosure is kept.** A form's `sms.confirmed` Event carries the form, its
  version and the disclosure text the person saw (CTIA, 10DLC, GDPR art. 7). The author writes it
  beside the button, from a default naming the brand, the frequency, carrier rates, STOP and HELP
  and a terms link, never bundled with the email consent.
- **A form that asks for an email sends the confirmation email** (ADR 0013) while the Workspace's marketing
  email needs a Verified address, which is the default
  ([[0428-marketing-email-goes-only-to-a-verified-address]]). With that switch off, it sends one only to an
  address that left everything. A form submit never lifts an `everything` Unsubscribe or a Suppression:
  returning through a form always takes the confirmation email.
- **SMS is the only Channel a form has a button for.** Meta delivers no marketing template to a US number, so
  WhatsApp consent from a US form could not be used. A web push or Telegram Binding of an anonymous Visitor
  reaches no Contact (ADR 0171, 0179), and a popup is shown to anonymous Visitors first. The customer's own page may
  still call `subscribeToPush()` or open the Telegram start link (ADR 0084).
- **Bots are slowed by proof-of-work.** Every Form submit carries an invisible proof-of-work solution
  (ALTCHA-style, verified in Go) beside the per-Workspace and per-IP collect limits. A honeypot and a minimum
  fill time answer a caught bot with success, and the limit on confirmation emails to one address also holds
  across the Instance
  ([[0315-a-form-submit-that-fails-a-bot-check-is-answered-with-success-and-recorded-as-spam]]). Hosted captchas
  need an account and registered hostnames, which a self-hosted Instance does not have. The challenge is part of
  the collect path, a contract under ADR 0036.

## Consequences

- The customer's disclosure and carrier registration need their own counsel.
- Whether Twilio and other providers treat `START <token>` as START is checked when the SMS
  element is specified.

# Transactional is a first-class send surface, binding templates by reference

sphericon supports **transactional email** as a third send surface alongside Broadcast and
Automation, so a customer can run marketing _and_ transactional sends through one service
rather than bolting on a SendGrid/Postmark. A **Transactional send** is an email to one
Destination, triggered by the customer's own application through the `/api` surface (password reset,
receipt, OTP): the app supplies the Destination, a referenced Template id, and per-call
variables, and the content is rendered at send time. A request may also name copies, a reply address
and files; the Message is still the one Destination's
([[0397-a-transactional-email-carries-copies-a-reply-address-and-files]]).

It composes with the existing send-eligibility model ([[0001-send-eligibility-model]]) rather
than bypassing it: a Transactional send carries **no Sending source**, so it skips Unsubscribe
(you cannot opt out of your own password reset), but it **still respects
Suppression**. A hard-bounced or complained Destination is never sent to, transactional or
not — Suppression remains the global hard floor on every send.

In practice the Transactional surface reaches an address that has opted out of marketing, which is what
mail the sender is legally required to send (a receipt, a notice of changed terms) needs, and it never
reaches a Suppressed one. Whether a message is of that kind, and how it is phased, is the sender's call.

**Transactional binds its Template by reference, not by copy.** This is the surprising part,
and it is the deliberate inverse of [[0003-templates-copied-not-referenced]]. Marketing sends
copy content at author time (sent content is immutable history). A Transactional send instead
references a Template by id and renders its _current_ content with per-call variables, so
fixing a typo in a receipt template instantly corrects every future receipt — without the
customer redeploying their app. The two binding models coexist, one per
surface, because the surfaces mean different things: marketing says "send _this_ text",
transactional says "send the _live_ template X with these data".

## Considered options

- **Don't support transactional; stay marketing-only.** Rejected: forces customers to run a
  second vendor for the highest-volume, most deliverability-sensitive mail, and splits their
  sending reputation and suppression state across two services. "One service for everything"
  is the product bet.
- **Transactional copies content like marketing.** Rejected: the whole value of a
  transactional template is that the customer's app sends `template_id + variables` and never
  has to redeploy to change wording; copy-at-configure-time defeats that.
- **Transactional gets its own opt-out / unsubscribe scope.** Rejected: transactional mail is
  by definition not marketing and not subject to marketing consent; modelling it as a Sending
  source would invite "unsubscribe from password resets". It carries no source and skips
  Unsubscribe by construction — but never skips Suppression.

## Consequences

- Deliverability facts unify: bounces/complaints from transactional sends feed the same
  Suppression registry, so reputation and do-not-send state are shared across all surfaces.
- A Sending domain that carries both kinds of mail at volume gets advice on its page; nothing is refused
  ([[0280-a-sending-domain-that-carries-both-kinds-of-mail-gets-advice]]).
- **The per-send record is the Outbound message** ([[0015-outbound-send-single-chokepoint]]), as on every
  surface, so Transactional sends are listed with the Workspace's other Messages and publish `email.sent`.
  Consistent with the by-reference rule, it stores only provenance and outcome, never the rendered content.
- **A Transactional send is synchronous** and takes an optional `Idempotency-Key`, kept by the external API
  for every operation that creates or acts (ADR 0222): a retry replays the recorded outcome instead of
  sending twice. A reversible hold on the Workspace or its Sending domain is returned to the client as a
  4xx, not recorded as a failed send.

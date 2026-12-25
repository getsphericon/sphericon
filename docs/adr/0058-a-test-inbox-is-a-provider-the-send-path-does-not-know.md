---
status: accepted
---

# A Test inbox is a provider the send path does not know

> **Amended by [[0319-the-app-has-no-code-for-a-particular-provider]]:** the Test inbox is a Built-in provider: a catalog entry with the Built-in
> flag, its page at `/settings/sending-providers/inbox` like any Provider's, and nothing in the app
> special-cases its kind. It can be set as default by hand like any Integration; only the
> automatic "the first sender becomes the default" skips it.

A Workspace cannot see what its mail will look like and do until a real provider and its DNS exist, and
the development stack and the end-to-end suite lean on an external Mailpit for the same need (ADR 0024).
We add a **Test inbox**: a third email provider of an Integration, beside `smtp` and `ses`, that sends
nothing outside and keeps each message as a **Captured message** the Workspace reads in the app and
through the API. It is chosen, set as default and rate-limited like any other Integration, and the
Outbound send path (ADR 0015) has no case of its own for it: no comparison of a provider's name, only
what its descriptor in the catalog says.

- **The gate follows a property, not a name.** A descriptor says whether the provider delivers outside.
  The Sending-domain gate (ADR 0010) and DKIM signing apply to providers that do, so a Workspace can send
  a Broadcast, an Automation step and a Transactional message through a Test inbox before any DNS exists.
  Nothing leaves, so a domain the Workspace does not own cannot be put in a From that reaches anyone.
- **The ceiling is the provider's own.** A Test inbox reports 200 messages per rolling 24 hours, the
  mechanism SES already uses (ADR 0023), equal to what it keeps; the rest are Deferred. A Workspace has at
  most one.
- **Content lives in one new place.** A Captured message holds the headers, parts and links, owned by the
  Workspace and the Integration, for 7 days and at most 200 per Workspace. An Outbound message still holds
  no rendered content. Erasure deletes the Captured messages of the erased Destinations and a Privacy
  request counts them.
- **It does what a delivery does.** A send through it yields a `delivered` Delivery notice. A message
  opened in the app is a real open and its links are the real tracker's, so open and click tracking can
  be tried end to end. No bounce or complaint is simulated.
- **The consent it yields stays with it.** The links of a Captured message work, so a double opt-in
  and a return from an opt-out can be tried end to end, and any member can follow them. What they
  record counts only for a send that is captured too. The sender's own word that it delivers outside
  decides, for the message that carried the link (the token says so) and for each send at send time.
  - A Confirmation given so is no Confirmation for a send that delivers outside, and a proof from a
    delivered message, or one collected with its evidence, replaces it. It never replaces another.
  - A return from an opt-out, of everything or of one source, keeps the Unsubscribe: it stands for
    every send that delivers outside. A new opt-out, made by any link or route, stops captured sends
    again too: narrowing is never limited.
  - An Engagement tracking grant given so tracks captured messages alone, and a refusal under it
    stands for every other.
  - A read that is no send counts none of it: Segment reach, subscribed counts, the Contact card's
    state. The Contact card, the Consent history, the export and the Events say that it was captured.
  - It moves no consent stamp (ADR 0154), and its Events are history: they start no Automation and
    reach no Webhook endpoint.
- **It is never chosen for anyone.** It is created by the Workspace on purpose, never becomes the default
  by itself, and every report of a send through it says "captured, not delivered". Any member reads and
  deletes Captured messages.
- **The System sender gets the same mode** (`inbox`), kept per Instance and shown to the Instance's
  owners; it is refused in production unless the Self-hoster asks for it, as the local relay is.

## Considered options

- **A shared Mailpit as part of the hosted offering.** One inbox for every customer leaks their mail to
  each other, and SMTP does not pass the HTTP load balancer.
- **A mode of the Workspace that overrides every Integration.** It would put a case in the send path and
  make "which Integration sent this" unanswerable.
- **Keep the Sending-domain gate for the Test inbox.** The first email would wait on DNS again, which is
  what the Test inbox exists to avoid.

## Consequences

- Mailpit leaves the end-to-end suite and the development stack once the Test inbox covers them, in
  three steps: the provider, the Captured message and the Workspace screens first; the System sender's
  mode and the Instance screen next; the end-to-end suite and the dev stack last, with a decision that
  replaces ADR 0024's choice of Mailpit.
- The end-to-end suite stays black-box through the public API: it reads Captured messages from the
  contract instead of an SMTP inbox.

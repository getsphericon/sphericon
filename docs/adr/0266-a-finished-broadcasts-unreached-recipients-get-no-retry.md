---
status: accepted
build: done
---

# A finished Broadcast's unreached Recipients get no Retry

> Supersedes [[0151-a-broadcasts-unreached-recipients-are-reached-by-a-retry]].

## Context

ADR 0151 gave a finished Broadcast a Retry: a new draft Broadcast linked to its source by
`retryOf`, whose audience is a third kind beside a Segment and all Contacts, namely the source's
Recipients with a Failed message and, after a Cancel, those left without one. A Broadcast was to
have at most one Retry, ever. None of it was built.

The open app builds what email platforms offer as a baseline. Prior art on the Retry, read in each
platform's documentation, and for the open source ones in their code, covered thirteen platforms:

- Five reach the unreached recipients inside the same send: Notifuse retries a broadcast's failed
  recipients in place, listmonk keeps failed sends to a paused campaign and picks them up on resume,
  Mautic re-sends a stopped email to the contacts without a send record, Customer.io retries a
  failed message one at a time, and Brevo resumes a suspended campaign. ADR 0151 rejected this form
  (a Recipient would have two messages and a final state would move back).
- Six leave it to the sender: a copy of the campaign and an audience built by hand (Mailchimp,
  Klaviyo, Braze, Iterable, MailerLite, Keila).
- Two document nothing for it (Drip, Kit).

No platform makes a new campaign linked to its source with the unreached audience filled in. The
Retry is not a baseline feature, and its parts that no platform has (the link, the bound audience,
one Retry for ever) were the ones that cost the most: a schema column unique over archived rows, a
third audience kind the audience operations refuse, and a closed list of 409 reasons.

The gap the Retry closed is also narrower than it looked. A Failed message is one never handed to
the provider, and the providers retry a soft bounce on their own, for hours to days. What is left is
a provider outage that outlasts the send's retries, revoked credentials, and a Cancel made to fix a
mistake.

## Decisions

- **There is no Retry.** No `Broadcasts.retry` operation, no `retryOf` or `retriedBy`, and a
  Broadcast's audience is a Segment or all Contacts, as ADR 0149 set it.
- **The Recipients a finished Broadcast did not reach are reached by a new Broadcast to a
  Segment**, as any follow-up to part of an audience is (ADR 0189). ADR 0153's event test can name
  the source Broadcast. The new Broadcast passes every check, the Frequency cap included, and has
  figures of its own.
- **A finished Broadcast keeps its state, its Recipients and its figures.** There is still no Pause
  and Resume (ADR 0150), and a Recipient still has one message (ADR 0046).
- ADR 0151's amendment of ADR 0143, which froze a cancelled Broadcast, ended with ADR 0143 (ADR
  0215).

## Consequences

- ADR 0151 is superseded. The ADRs that it amended or that cite the Retry (0135, 0149, 0150, 0152
  and 0157) carry a note.
- Glossary: **Retry** is removed, and the Broadcast and Cancel entries no longer name it.

## Rejected

- **Keeping the Retry as ADR 0151 decided it**: no platform offers it in that form, and the open app
  builds baseline features.
- **A retry inside the same send**: rejected by ADR 0151 for the reasons it gives; the platforms that
  do it are a minority.

---
status: accepted
build: [2232, 2233, 2234, 2235, 2236, 2238, 2239, 2240, 2242]
---

# A Channel state is one value, and opt-outs are seen through the Contact

> **Amended by [[0270-the-customers-server-lifts-only-the-opt-outs-it-recorded]]:**
> an opt-out recorded by an API token has the `via` `api`, which a later opt-out by another route takes over.

> Builds the email part of [[0141-a-destinations-consent-history-is-read-from-its-evidentiary-events]]
> first, and amends it: one consent read replaces the SMS consent read. Amends
> [[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]] (the export's
> Channel state is the contract's value) and [[0075-destinations-are-contact-attributes-or-bindings]]
> (its "has Telegram" condition and the `sms` one give way to one leaf).

## Context

A member asking "who opted out of what" finds the answer scattered: Timeline rows that name the
email answered but not the scope, an SMS and a Telegram section on the Contact's page and no email
one, a Broadcast's unsubscribe count that leads nowhere, and the CSV export, the one place that holds
every Contact's opt-outs. Nothing in the API or MCP reads an email opt-out back, though both record
one. ADR 0141 decided a Consent history on the Contact's page and it is not built.

The products compared (Customer.io, Braze, Klaviyo, Mailchimp, Brevo, Iterable, Intercom, Loops,
Kit, listmonk, Mautic, Keila, Notifuse) all show opt-outs on the person's page, and none has a page
of opt-out records: the Workspace-wide view is a filter or a segment condition on the people list,
an export, and a per-send list of who unsubscribed. Klaviyo keeps unsubscribes out of its suppressed
profiles list.

The state on a Channel is already one read, Send eligibility's view of a Broadcast (`may_receive`,
`needs_confirmation`, `opted_out`, `suppressed`), but it is a Go string and a sentence in the
export's documentation, and the Segment leaves `sms` (a phone that can be texted) and `telegram` (a
chat bound) say the same thing a second and third way.

## Decisions

- **A Channel state is one enum of the contract**: `none`, `may_receive`, `needs_confirmation`,
  `opted_out`, `suppressed`. The Contact's page, the Contacts list filter, the Segment leaf, the
  consent read and the CSV export read it from the one function of Send eligibility, and Go's value
  is mapped to the generated one, so a value added on one side fails generation, not a screen. It
  stays a Broadcast's view: an address that left one Automation reads `may_receive`, and its opt-out
  is listed under the state, not folded into it. The CSV export writes `none` as an empty cell.
- **One Segment leaf, `channelState`**, a Channel and `is` or `is not` one of the states, replaces
  the `sms` leaf (`sms is may_receive`) and the `telegram` leaf (`telegram is not none`). There is no
  leaf per Sending source: a source subtracts from a send and is never a target set.
- **One consent read per Contact.** `GET /contacts/{id}/consent` under `contacts:read`, projected to
  MCP, gives each Channel's state, its Confirmation, its standing Unsubscribes and its Consent history
  (ADR 0141). It replaces `GET /contacts/{id}/sms-consent`, and every Channel section of the Contact's
  page reads it. There is no Workspace-wide read of opt-outs by time: the Webhook of
  `<channel>.unsubscribed` serves a system that syncs them.
- **The Contact's page has an email section** like the SMS and Telegram ones: the state, the
  Confirmation with its evidence, one row per standing Unsubscribe (the Sending source by the
  Workspace's name, when, how, and the message it answered when one did), the Consent history
  collapsed, the Send confirmation request button, and Record opt-out with a scope of All Broadcasts,
  Everything or an unarchived Automation that sends email. It has no way to lift an opt-out (ADR
  0121): a dimmed line says only the person returns, from the preference link of any message.
- **An Unsubscribe row says how the person stopped on every Channel**, email included, where it
  adds `one_click` (the `List-Unsubscribe-Post` of a mailbox provider) to the ways a link, a hand or
  an import already name. It is not personal data, so it outlives an Erasure with the row.
- **The Workspace-wide view is the Contacts list, not a page.** The list filters by a Channel's state
  on each Channel the export covers, and by the Sending source an email address opted out of, the
  source matched exactly. The Activity page filters Events by Broadcast and by Automation, and a
  Broadcast's or an Automation's unsubscribe count links to its `<channel>.unsubscribed` Events
  there. An opt-out no Contact holds is found by its address in the Privacy request lookup (ADR 0141).
- **A Timeline row of an unsubscribe names its scope and the message**: unsubscribed from All
  Broadcasts, an Automation or everything, by the email it answered.

## Considered options

- **An Unsubscribes page beside Suppressions.** It would show only what stands, not the history,
  repeat the Activity page and the export, and its one unique content, an opt-out with no Contact,
  keeps little after an Erasure (ADR 0021) and is a privacy question, answered by address.
- **A state that says "except an Automation".** It would differ from the export and the Segment leaf;
  the standing opt-outs under the state say it.
- **A Segment leaf per Sending source.** It invites "subscribed to X", the List model GLOSSARY
  rejects.
- **Letting a member lift an opt-out**, as most of the compared products do: ADR 0121 keeps that to
  the person.

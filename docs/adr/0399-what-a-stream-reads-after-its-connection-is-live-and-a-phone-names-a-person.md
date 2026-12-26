---
status: accepted
build: done
---

# What a stream reads after its connection is live, and a phone names a person

Amends [[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]] (who a Business
event creates), [[0044-history-arrives-as-a-backfill-and-a-live-event-never-claims-to-be-old]] and
[[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]] (what a
reconciliation brings).

## Context

Some services tell nobody of an occurrence and only answer when asked: an ad platform whose lead
forms have no webhook is one. Its leads reach the app by the reconciliation of an Import stream. A
reconciliation recorded every Event as a Backfill, so a lead sent a minute ago started no Automation,
and one of someone new was ignored, as history is. Orders read the same way were already live from
the connection on.

A lead form often asks for a phone and no email. A Business event with a phone alone created no
Contact, while an Event of the external API does
([[0396-an-event-names-its-person-by-any-alias-key-and-claims-someone-new]]).

## Decision

- **An Event a stream reads is live from the start of the stream's first import on**, whether an import
  or a reconciliation reads it. It creates its Contact as a claim without consent and starts
  Automations, as one a webhook brings. An Event from before is a Backfill of a Contact the Workspace
  knows, and is ignored of anyone else. An import started again does not move that moment, nor does a
  change of what the stream reads. A stream that is not reconciled brings history only.
- **An Event read after the live window still creates its Contact.** The app or the service was away for
  days, and the person wrote in the meantime. The Event and the Contact are then recorded as history:
  nothing welcomes someone who wrote last week.
- **An international phone names a person** in every Business event and order, beside an email and a
  subject_id. A phone without a country code names nobody: which country it is of is the adapter's to
  say. An order with such a phone alone is still taken, without a Contact. A past order of someone
  unknown is not taken when it names them by a phone, as when it names them by an email.
- **Keys that name two Contacts merge nobody.** The Event is of the first that its keys name, by
  subject_id, email and phone in that order, and neither Contact changes its keys.
- **What the service says of the person, such as a name, comes with the first read of the Event.** A
  window is read again over its edge, and a person erased in between does not come back with it.
- **A stream of Events whose service also reports them by a webhook does not read changes.** The two
  would record one occurrence twice and start an Automation twice.

## Considered options

- **Let the adapter say which Events are live.** Each one would restate a rule that depends only on
  when the stream was connected, which the app knows.
- **Ignore a person read after the live window, as history.** An outage of four days would lose the
  leads of its first day with nothing but a count to show for it.
- **Read a phone without a country code by the country of the Workspace.** A wrong guess texts a
  stranger.

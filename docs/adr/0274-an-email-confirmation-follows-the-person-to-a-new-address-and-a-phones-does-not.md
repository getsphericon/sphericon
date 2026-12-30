---
build: [2832, 2833]
---

# An email Confirmation follows the person to a new address, and a phone's does not

> Amends [[0265-the-customers-server-replaces-a-contacts-email-and-phone-and-its-opt-outs-follow-them]] (a
> Confirmation stayed with the old address on every Channel) and
> [[0013-double-opt-in-confirmation]] (a new provenance).

## Context

When a Contact's email or phone changes, its Unsubscribes follow (ADR 0265). If its Confirmation stayed behind,
a subscribed person who changes their address would lose the consent they gave, and nothing would tell the
person, the Workspace or the integration.

A Confirmation can be read as proof that the person controls a mailbox. For the person it is something else:
they subscribed as a user of the service, the mail is part of their account, and the address is where the
account is reached. Someone who updates it expects the mail to follow, as their refusals already do.

A phone number differs. In the United States the written agreement to marketing texts names "the telephone
number to which the signatory authorizes such advertisements or telemarketing messages to be delivered" (47
CFR 64.1200(f)(9)), and carriers give a dropped number to someone else.

## Decisions

- **An email Confirmation follows its Contact to the new address**, by every write that changes the address,
  the same ones its Unsubscribes follow by, in the same transaction. The old address keeps its own.
- **The consent follows, the verification does not.** The new address is not a Verified address until the
  customer's server vouches for it or the person confirms, and marketing email waits for that
  ([[0428-marketing-email-goes-only-to-a-verified-address]]).
- **It is recorded as carried**: the new address's Confirmation has the provenance `carried`, the weakest of
  all, so any consent given at the new address replaces it. The consent history shows it was carried by a
  change of address, never as confirmed at the new one.
- **It starts nothing.** Its `email.confirmed` Event is history: no welcome Automation, no webhook. The person
  did not just subscribe.
- **What stands on the new address wins.** A Suppression stays, an `everything` opt-out stays and then nothing
  is carried, and a Confirmation already there is kept.
- **A phone's Confirmation is not carried**, on SMS or WhatsApp. The new number needs its own.
- **The write says so.** When a replaced number had a Confirmation and the new one has none, the batch upsert's
  item carries a warning, an Identify shows it in Live Events, and the Contact's editor tells the Member before
  saving. A customer that asked for the consent on its own form sends `smsConsent` with the new number, and
  the warning does not appear.
- **No Needs attention item.** People change numbers all the time, so it would never clear. A Segment finds
  them by the Channel state that needs a Confirmation.

## Considered options

- **Asking for a confirmation at the new email address.** It asks again something the person has answered, and
  a batch that corrects many addresses would mail them all.
- **Carrying nothing and only warning.** The person loses mail they asked for, by an act that had nothing to do
  with it.
- **Carrying the phone's too.** It claims consent for a number nobody gave it for.
- **Carrying only through the customer's server, not a Member's edit.** Two rules for one change of address,
  when Unsubscribes have one.

## Consequences

- Where the Workspace has turned the Verified address rule off, a mistyped new address gets marketing until its
  owner leaves or complains, or the mail bounces.
- An address may hold a Confirmation that was never given at it; its history says why.

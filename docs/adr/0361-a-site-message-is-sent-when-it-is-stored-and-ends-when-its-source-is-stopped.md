---
status: accepted
build: [3822, 3827, 3833, 3834, 3839, 3840]
---

# A Site message is sent when it is stored and ends when its source is stopped

Amends [[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]]
(Cancel of a Broadcast on `site`), [[0212-deactivating-an-automation-ends-its-enrollments]] (what else
Deactivate ends) and [[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]] (a stop
joins the ways a message ends).

## Context

A Site message (ADR 0320) waits on the server until the person visits, which may be never. So a send no
longer happens at one moment, and, unlike an email, what was sent can still be taken back. Decided in
getsphericon/sphericon#3049.

Products agree on most of it. Customer.io, Novu, Knock and MoEngage count a message as sent when the
server has created it and count displays apart. Braze, Klaviyo and Mautic move the person on at once, while
Intercom, Insider and Adobe wait for a set time. They split on a stop: Customer.io recalls an automation's
messages when everyone in it exits at once, read ones included, MoEngage hides a one-time campaign's
cards when it is stopped, Braze asks each time, and Novu and SuprSend leave what was delivered, with a
deletion as a separate act where there is one. Where they split, this takes the simpler choice.

## Decisions

- **Sent is stored.** A Site message is Sent once it is stored for the Contact and can be shown. No
  provider outside is called, so it is never Unconfirmed (ADR 0245). A Broadcast finishes when its last
  Recipient's message is stored, not when people visit. Being shown is a figure of its own
  (getsphericon/sphericon#3051).
- **An Automation goes on at once** after a `site` send step, as after any other. An author who wants to
  wait adds a Wait for event with its timeout. What on the site it can wait for is decided in
  getsphericon/sphericon#3050.
- **The audience is everyone who matches** and passes Send-eligibility, whether or not the person was ever
  seen on the site. Someone who does not come before the Expiry never sees the message. The guide says so;
  the review adds no figure of who will.
- **An Expiry already past skips the message.** A Hold, a Deferral or a long wait can bring a send past an
  absolute Expiry. The message is then Skipped with the reason `expired`, and an Automation goes on.
  Schedule and Publish do not check for it.
- **Stopping the source ends its live Site messages**, both Presentations, read or not, for good:
  - **Deactivate** ends every live Site message the Automation sent, from any of its versions, those of
    people who had already finished it included. An Archive that makes an Automation inactive does the
    same.
  - **Cancel** of a Broadcast on `site` ends the messages it already sent besides stopping the rest. It
    is offered after the send too, from `sent` and `failed`, and moves the Broadcast to `cancelled`. On
    every other Channel Cancel stays as ADR 0150 has it.
  - Both stay authoring, since they only narrow reach. The confirmation says how many live messages
    end, and that taking an offer off the site does not release the Workspace from what it promised.
    Both answer how many they ended.
  - Nothing brings an ended message back: not a Publish, nor an Unarchive.
- **Leaving an Automation ends nothing.** An Exit event, a goal or the end of the steps stops later
  sends only. An offer that a purchase should end names the purchase as its End event (ADR 0322).
- **A sent message does not change.** Its content is fixed at the send; an edit and a Publish reach later
  sends only. A wrong Broadcast is corrected by a Cancel and a new Broadcast.
- **A freeze hides nothing.** Workspace suspension and a Staff hold stop new Site messages, as on every
  Channel; those already sent stay until they end.

## Considered options

- **Sent when a browser reads or shows it.** A Broadcast would not finish until its Expiry, and its
  reach would depend on who visits.
- **A send step that waits until the message is seen.** A second way to do what Wait for event does.
- **Leave delivered messages at a stop.** A wrong offer would stay on the site until its Expiry, so
  every source would need a second act to take it back.
- **Ask at each stop whether to remove or leave them**, as Braze does. A choice at every stop, for the
  case of a stopped source whose offers still hold.
- **A Withdraw beside Cancel.** Two acts and a state of its own for one result.
- **Only people seen on the site as the audience.** A read with an Identity token writes nothing (ADR
  0321), so the app does not know who they are.
- **Refuse to schedule a send past its Expiry.** One more check, which no product read describes, and a
  Hold can still bring a send past it.
- **Hide the messages of a suspended Workspace.** OneSignal pauses the in-app messages of a disabled
  app. Here suspension protects sending reputation (ADR 0007), which a message on the customer's own site
  does not touch.

## Consequences

- Deactivating an Automation also takes away its offers that still hold. The confirmation's count is
  what warns of it.
- The Broadcast machine gains moves from `sent` and `failed` to `cancelled`, for `site` alone, and the
  skip reasons gain `expired`.
- A message being stored while its source is stopped ends too: the stop and the store of a message are
  ordered, so none is left live behind a stopped source.

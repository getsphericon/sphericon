---
status: accepted
build: [1436]
---

# Deactivating an Automation ends its Enrollments

> **Amended by [[0302-public-events-describe-changes-and-their-outcomes]]**
> Deactivation is identified as the reason for each exit.

> **Amended by [[0361-a-site-message-is-sent-when-it-is-stored-and-ends-when-its-source-is-stopped]]:**
> Deactivate also ends the live Site messages the Automation sent.

> Amends [[0150-a-sending-broadcast-is-cancelled-and-a-deactivated-automation-may-end-its-enrollments]]
> (Deactivate chooses what happens to the Enrollments in flight) and, through it,
> [[0065-a-live-automation-or-rule-changes-only-by-publish]].

## Context

ADR 0150 gave Deactivate a required choice, `finish` or `end`: let the active Enrollments walk on, or
move them to `exited` so no waiting step of theirs sends. It is not built (#1436), and Deactivate
still only stops new Enrollments, so an Automation found sending a wrong message keeps sending it
to everyone already in it: a Publish of a fixed version does not help them, since an Enrollment
stays on the version it began on.

The vendors' default is that a turned-off journey sends nothing more to those in it. HubSpot's
Turn off skips every send action of the enrolled records and runs none of them later; Braze's
Stop Canvas sends no scheduled message; Mailchimp's Pause holds every contact where it is.
Customer.io alone asks, offering to exit everyone now or let them finish
([HubSpot](https://knowledge.hubspot.com/workflows/turn-off-workflows),
[Braze](https://www.braze.com/docs/user_guide/engagement_tools/canvas/faqs/),
[Mailchimp](https://mailchimp.com/help/about-customer-journeys/),
[Customer.io](https://docs.customer.io/journeys/campaign-statuses/)).

## Decisions

- **Deactivate always ends the Enrollments in flight.** New Enrollments stop, and every active one
  moves to `exited` at that moment, so no waiting step of theirs sends; a message already claimed
  goes out. Deactivate takes no body: there is no `finish`, and no choice to make.
- **Letting those in flight finish is not offered.** An Automation that should stop taking new
  Contacts while the ones in it walk on is a case only one vendor covers; it would come back as an
  operation of its own, not as an option of Deactivate.
- **The console says how many Enrollments end** in the confirmation it opens before Deactivate
  (`docs/standards/ui.md`, "Deleting"), and Deactivate answers how many it ended, as ADR 0150 has
  it. Deactivate is offered on the Automation's page as well as in its row of the list.
- **What ADR 0150 says otherwise stands:** Deactivate stays authoring (`automations:write`), and an
  Automation has no Pause.

## Consequences

- #1436 builds `end` as Deactivate itself; the `inFlight: finish | end` body ADR 0150 planned for
  `/api` and `/site` is not added.
- Glossary: the Automation entry says deactivating ends the in-flight Enrollments.

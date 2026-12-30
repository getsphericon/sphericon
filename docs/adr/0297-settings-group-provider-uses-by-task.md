---
build: [2995]
---

# Settings group provider uses by task

A person adding a sender had to leave the Channel, authorize an account in Connections and find their way back. A store can
supply both orders and live events. So each task is exposed where people start it, over one shared authorization.

## Decisions

- **One catalog, several entry points.** A Provider is shown wherever its Capabilities apply. A second use offers the account
  that is already there or another one, never activates itself silently and never asks for valid credentials again. More
  permissions are asked for only when they are needed. Before access is turned off, every affected use is shown. An unused
  account stays visible under its Provider. The limits on rotation and deletion are ADR 0292's.
- **Sending providers lists one row per Provider.** A row opens the Provider's page with its accounts, and an account opens a
  page of its own with its access, its readiness, what is left to set up and its senders, edited in place. A sender is a
  modal over the account's page. The page of a Built-in provider, such as the Test inbox, shows its senders directly.
- **A sending account has a page, since it carries much**: access, readiness, setup steps and senders. A connected service that
  does not send has a page too, for its own reasons (ADR 0422).
- **The website is a Data source from the start**, with its installation, detection, a test event, Live Events, identity and
  consent. CSV import stays in Contacts. What else is a Data source, and what is an Integration, is ADR 0422's.
- **A connection status is claimed only when it can be observed.** A guide to a scenario that sends Events through the HTTP API
  shows none, since its Events are not told apart from other API calls.
- **The switch that asks for a Verified address is in Privacy and consent**, with the confirmation email
  ([[0428-marketing-email-goes-only-to-a-verified-address]]). It is the Workspace's rule about email only: under Sending providers it read as a setting of every Channel. Every member sees whether it
  is on.

The menu these pages stand in is ADR 0423.

## Considered options

- **An entry for each Channel, or a Channels group that opens to them.** We did both and dropped them: a person left the
  Channel to authorize the account, and each Channel took a row on every settings page.
- **An entry for Connections, apart from what they are used for.** We did this and dropped it: it is the detour above.

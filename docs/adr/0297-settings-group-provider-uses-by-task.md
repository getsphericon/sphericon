---
status: accepted
build: [2995]
---

# Settings group provider uses by task

A person adding a sender had to leave the Channel, authorize an account in Connections and
find their way back. A store can also supply both orders and live events. Expose each task
where people start it and share the underlying authorization. This supersedes ADR 0221 and
amends the navigation of ADR 0220 and catalog presentation of ADR 0292.

## One flat settings menu

Use this order without group headings or nested links. Channels, Tracking and Connections
lose their separate entries. Preserve entry points from setup, drafts, Needs attention,
credentials and authorization callbacks.

| Entry             | Task                                                                                    |
| ----------------- | --------------------------------------------------------------------------------------- |
| General           | Edit Workspace details and postal address                                               |
| Team              | Invite Members and manage access                                                        |
| Sending providers | Configure senders, defaults, credentials, routing, limits, replies and delivery notices |
| Domains           | Manage Sending domains and the Tracking domain                                          |
| Data sources      | Bring in customer data and inspect source activity                                      |
| Apps              | Connect external applications such as Zapier and Make                                   |
| AI agents         | Connect MCP clients and manage agent access                                             |
| API access        | Issue and revoke API tokens                                                             |
| Webhooks          | Subscribe external endpoints to outgoing events                                         |
| Security          | Manage Workspace security controls                                                      |
| Audit log         | Inspect who changed what                                                                |
| Privacy requests  | Handle requests about personal data                                                     |

## One catalog, several entry points

Show a Provider wherever its Capabilities apply. Offer an existing account or another account
when one exists. Opening a second use never silently activates it or requires re-entering
valid credentials. Ask for additional permissions only when needed. Use the same account
controls in each relevant view. Show every affected use before disabling access. Preserve
ADR 0292's restrictions on rotation and deletion. Keep unused accounts visible under the
relevant Provider with actions to resume setup, add a use or remove the account.

- **Sending providers** groups senders under named accounts. Show each Channel and its
  default, authorization health and individual use status. Add sender reuses the account.
  Keep shared options such as Confirmed opt-in in a Channel settings tab. See ADR 0298.
- **Data sources** shows type, health and last activity where known. Include Website from
  the start with installation instructions, detection, a test event, Live Events, Identity
  and Consent. Preserve visitor identity secrets, link identity and tracker consent controls.
  Group the catalog by website and apps, customer data platforms, ecommerce and custom
  sources. HTTP API leads to instructions and API access. CSV import stays in Contacts.
  Preserve Event source keys and diagnostics for platforms such as Segment. Give each store
  one page with independent Data sync and live Business event controls (ADRs 0294–0296).
- **Apps** appears once a working, documented integration exists. An external setup guide
  with a working API or webhook path qualifies. Show the setup action, supported triggers
  and actions and available examples. Claim a connection status only when observable.
  A service may appear here and under Data sources. Keep delivery feedback with its sender
  and one-off HTTP calls in the Automation that makes them (ADR 0039).

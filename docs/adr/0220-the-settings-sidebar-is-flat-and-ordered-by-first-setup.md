---
status: accepted
build: [2298]
---

# The settings sidebar is flat and ordered by first setup

> **Amended by [[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]]:** the Join domain moves from Security to Team > Access.

> **Amended by [ADR 0227](0227-the-setup-checklist-covers-basic-workspace-setup.md):**
> the Setup checklist offers every Channel and drops the Sending domain step.

[ADR 0221](0221-channel-settings-share-one-sidebar-group.md) revises the sidebar grouping.

## Context

A Sending domain was three steps and a scroll away: Settings, the Channels index, Email, and below
the Integrations table. Nothing in the sidebar said "domain". The Tracking domain sat on the Tracking
page under the snippet, the Join domain on Security. The Channels index listed the Channels and
their state and nothing else. The sidebar's eleven entries were in no order a person setting up a
Workspace follows, and many Workspaces are set up by one person, with no developer to hand the
snippet, the API token or the DNS records to.

## Decision

- **The sidebar is flat**: no group headings. There is room for every entry, and the order does
  the grouping. It reads:
  General, Team, Email, Domains, SMS, Telegram, Tracking, AI agents, API access, Webhooks, Security,
  Audit log, Privacy requests. First what the first sent email needs, in the Setup checklist's order
  (an Integration, then a Sending domain), then what connects the Workspace to the site and to
  agents and tools, then control.
- **Domains is an entry of its own**, a page with two sections: the Sending domains and the
  Tracking domain. Both are DNS records a person adds in one sitting at their registrar; the two
  stay independent (ADR 0071) and are only shown together. The Tracking page keeps the snippet and
  the collect key and links to Domains; the Join domain stays on Security, as it admits people,
  not mail. The Setup checklist's Sending domain step links to Domains.
- **Each Channel with settings is an entry**: Email, SMS, Telegram. The Channels index is gone,
  and a Channel without a settings page has no entry. Email keeps the Integrations and Confirmed
  opt-in.
- **API access is one page** with two sections, the Workspace's API tokens and the member's own
  Personal tokens, each saying whose it is and when it ends. A Personal token belongs to a
  Membership, so it cannot leave the Workspace's settings.
- **AI agents** is the entry of the Agent connections, every member's own (and everyone's for
  `members:manage`), named for what a person connects, not for the protocol.
- The paths follow the entries: `/settings/email`, `/settings/domains`, `/settings/sms`,
  `/settings/telegram`, `/settings/ai-agents`; `/settings/channels` and its children are gone.

## Considered options

- **Group headings** (Access, Sending, Data): rejected, thirteen entries fit without them, and
  every heading is one more word to read before the entry.
- **A group named for developers** (Tracking, API access, Webhooks, the MCP page): rejected, the
  person who pastes the snippet, the API token and the agent's address is often the only one there.
- **Sending domains as a section of Email** (as today, or as tabs of the Email page): rejected, a
  Sending domain is the sending identity whatever the Integration (ADR 0010), and a section below a
  table is what hid it.
- **The Tracking domain on Tracking only**: rejected, it splits one DNS sitting across two pages.
- **Domains in the Workspace navigation**: rejected, it is set up once, and its problems already
  reach the person through Needs attention.

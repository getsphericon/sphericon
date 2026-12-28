---
status: accepted
build: [4123, 4141, 4142, 4143]
terms: [Organization token]
---

# An Organization token manages Workspaces and people, never their data

> Amends [[0016-mcp-surface-projection-of-external-api]] and [[0365-a-person-approves-what-an-agent-sends]] (an agent
> may be connected to an Organization, and what of it waits for a person).

## Context

Every credential of `/api` and `/mcp` belongs to one Workspace: an API token to the Workspace, a Personal token and an
Agent connection to a Membership. The Organization ([[0411-every-workspace-belongs-to-an-organization]]) has work a script or an agent does well,
such as setting up a client's Workspace with its people, and no credential fits it. One that reached every
Workspace would open all their Contacts at once if it leaked.

## Decisions

- **An Organization token is a credential of its own.** An Organization Owner makes it, in the console only: no
  operation of the API makes one. It carries scopes, may expire and is revoked, as an API token.
- **It reads no Workspace's data and sends nothing.** An operation of a Workspace refuses it. OneSignal separates
  its two keys the same way.
- **What it may do**: list, create and rename the Organization's Workspaces; list its people; invite a person to
  several Workspaces; change a Role up to `admin`; Deactivate everywhere. It neither makes nor unmakes an Owner:
  Deactivate everywhere is refused for the only Owner of a Workspace and for an Organization Owner. A token appoints no
  Billing member, while Deactivate everywhere ends that role with the rest of the access.
- **An Invitation made with a token works while the token does**, so revoking a leaked one takes back what it offered.
  Its answer carries no link: with the link the script could join as the person it invited.
- **Creating a Workspace may answer with one API token for it**, shown once, so that a script goes on to set the
  Workspace up. No token is made for a Workspace that already exists: that would turn this credential into one that
  opens everything.
- **The console alone** deletes a Workspace or the Organization, makes a Workspace's Owner, an Organization Owner or a
  Billing member, and opens Billing. A stolen token cannot take the Organization over.
- **An agent may be connected to an Organization.** The consent screen offers it to an Organization Owner beside their
  Workspaces, and the connection does what the token does. It ends with the person's role.
- **Over `/mcp` every change waits for an Approval** (ADR 0365): creating or renaming a Workspace, inviting, changing a
  Role and Deactivate everywhere, each time, with no Persistent approval. An Invitation is mail to another person, and
  who has access matters no less. Reading asks nobody.

## Considered options

- **Console only for now.** Rejected: an agency that sets up each client by hand is who the Organization is for.
- **An API token that covers every Workspace of the Organization.** Rejected: one leak would open them all.
- **Let it make tokens for existing Workspaces** (OneSignal does). Rejected for the same reason.

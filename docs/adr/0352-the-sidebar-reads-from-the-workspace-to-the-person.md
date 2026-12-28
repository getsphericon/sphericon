---
status: accepted
build: done
---

# The sidebar reads from the Workspace to the person

> **Amended by [[0411-every-workspace-belongs-to-an-organization]]:** the Workspace's menu names the Organization above its
> Workspaces and leads to its page, which holds the Account link as Billing.

> **Amended by [[0353-the-path-to-a-page-is-in-the-header]]:** the header also shows the path to the page.

> Amends [[0219-needs-attention-sits-at-the-foot-of-the-navigation]] (the place of Needs attention and
> of the settings) and [[0275-one-alert-above-the-page-and-attention-in-the-navigation]] (the burger on
> a wide screen).

## Context

The header held the app's name, the documentation, the Workspace switcher, the account menu and the
color scheme. The account menu mixed what is the User's (the profile, logout) with what is a
Workspace's (its settings, its Account link, the deleted Workspaces). Needs attention and the settings
stood at the foot of the sidebar, apart from the navigation, so nothing said whose settings they were.

## Decision

The sidebar is as high as the window, and its order says what belongs to what:

- **At the top, the Workspace's menu**: the name of the current Workspace and the member's Role. It
  holds what is about Workspaces: switching, creating one, restoring a deleted one, the team, the
  Account link.
- **Then the Workspace's navigation**: its sections, and at their end Needs attention with its
  yellow count, then the settings. Both are the Workspace's, so they scroll with its sections. In the
  settings their own sidebar takes the navigation's place, as before.
- **At the foot, the person's menu**: the profile, the security of their sign-in, the documentation,
  logout. Nothing in it depends on the Workspace.
- **The header is 48px high** and keeps the color scheme. On a wide screen the sidebar is always
  shown, with no button to hide it; on a narrow one the header holds the burger that opens it, with the
  yellow dot of ADR 0275.
- **The sidebar is set apart by its surface** (Mantine's sunken one), with no lines around it or in it.
- The account pages and the Staff console have the same shell. With no Workspace to name, the app's
  name is at the top. The page that creates a Workspace has no sidebar, and a User with none lands
  there, so its account menu lists the deleted Workspaces too.

## Considered options

All were seen in a prototype.

- **One menu at the top for the Workspace and the person**: rejected, it mixes again what the
  account menu mixed, and the person is found under the Workspace's name.
- **Needs attention in the header, an icon with a count**: rejected, it is a state of the
  Workspace, and the header no longer holds anything of the Workspace's.
- **The settings at the foot of the sidebar**: rejected, beside the person's menu they read as the
  person's.
- **Lines between the parts of the sidebar**: rejected, with the page's own tables and cards they
  were too many.

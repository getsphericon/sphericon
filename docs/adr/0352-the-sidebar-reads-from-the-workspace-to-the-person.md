---
status: accepted
build: done
---

# The sidebar reads from the Workspace to the person

> **Amended by [[0411-every-workspace-belongs-to-an-organization]]:** the Workspace's menu names the Organization above its
> Workspaces and leads to its page, which holds the Account link as Billing.

> **Amended by [[0353-the-path-to-a-page-is-in-the-header]]:** the header also shows the path to the page.

> **Amended by #4097:** the documentation moves from the person's menu to a help menu in the header. The
> header is where help is looked for, and it now holds the community and the running version too, none of
> them the person's. See "The help menu" below. The color scheme moved to the person's menu with it and is
> back in the header, where it is one click away.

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
- **At the foot, the person's menu**: the profile, the security of their sign-in, logout.
  Nothing in it depends on the Workspace.
- **The header is 48px high** and keeps the help menu and, at its right end, the color scheme. On a wide screen the sidebar is always
  shown, with no button to hide it; on a narrow one the header holds the burger that opens it, with the
  yellow dot of ADR 0275.
- **The sidebar is set apart by its surface** (Mantine's sunken one), with no lines around it or in it.
- The account pages and the Staff console have the same shell. With no Workspace to name, the app's
  name is at the top. The page that creates a Workspace has no sidebar, and a User with none lands
  there, so its account menu lists the deleted Workspaces too.

## The help menu

A muted "?" at the right of the header, in the Workspace, account and Staff console layouts:

- The documentation, then the community (the project's GitHub Discussions). The menu is the same on every
  Instance: no setting changes it.
- Last, the version that runs, for a User who holds `release:read` on an Instance in the `selfhosted` Mode.
  A release links to its notes on GitHub; any other build is plain text. In `saas` the version is no
  business of the Workspaces, so the site API leaves it out.
- The release banner names the running version beside the newer one. A Staff member reads the version, the
  commit and the build date on the Instance page of the Staff console, in every Mode, so the console's
  help menu does not repeat it. No operation open without a sign-in returns the version.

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

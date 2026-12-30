---
build: done
---

# The sidebar reads from the Workspace to the person

The header held the app's name, the documentation, the Workspace switcher, the account menu and the color scheme. The account
menu mixed what is the User's (the profile, logout) with what is a Workspace's (its settings, the deleted Workspaces). Needs
attention and the settings stood at the foot of the sidebar, apart from the navigation, so nothing said whose settings they
were.

## Decisions

The sidebar is as high as the window, and its order says what belongs to what:

- **At the top, the Workspace's menu**: the name of the current Workspace and the member's Role. It holds what is about
  Workspaces: switching, under the name of each one's Organization (ADR 0411), creating one, restoring a deleted one, the team.
- **Then the Workspace's navigation**: its sections, and at their end Needs attention (ADR 0209), then the settings. Both are the
  Workspace's, so they scroll with its sections. In the settings their own sidebar takes the navigation's place.
- **At the foot, the person's menu**: the profile, the security of their sign-in, logout. Nothing in it depends on the Workspace.
- **The header holds nothing of the Workspace's or the person's**: the path to the page, the help menu and the color scheme. Help is
  looked for in the header, and what it holds (the documentation, the community, the running version) is nobody's.
- **On a wide screen the sidebar is always shown**, with no button to hide it. On a narrow one the header holds the burger.
- **The sidebar is set apart by its surface**, with no lines around it or in it.
- **The account pages and the Staff console have the same shell.** With no Workspace to name, the app's name is at the top.

The running version is told only to a User with `release:read` on an Instance in the `selfhosted` Mode, and to Staff. In `saas`
it is no business of the Workspaces, so the console's API leaves it out, and no operation open without a sign-in returns it.

## Considered options

All were seen in a prototype.

- **One menu at the top for the Workspace and the person**: it mixes again what the account menu mixed, and the person is found
  under the Workspace's name.
- **Needs attention in the header, an icon with a count**: it is a state of the Workspace, and the header no longer holds anything of
  the Workspace's.
- **The settings at the foot of the sidebar**: beside the person's menu they read as the person's.
- **Lines between the parts of the sidebar**: with the page's own tables and cards they were too many.

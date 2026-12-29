---
status: accepted
build: done
---

# The path to a page is in the header

> Amends [[0352-the-sidebar-reads-from-the-workspace-to-the-person]] (what the header keeps).
>
> **Amended by [[0395-the-path-starts-at-the-overview-and-ends-at-the-page]]:** the path starts at the
> overview and ends with the page itself, and a list has one too.

## Context

A page of one resource said what the resource is by an icon and a word after its name, a pattern of our
own. Nothing on the page led back to the list. ADR 0352 took the Workspace's and the person's menus out
of the header, which left its middle empty.

## Decision

- **The header shows the path to the page**: links to the pages it is under, the list first
  ("Automations / Welcome series" on its skipped entries), before the help menu and the color scheme. It is Mantine's
  `Breadcrumbs`, whose own menu takes what does not fit.
- **A line parts the header from the page**, Mantine's default, as the header now has content of its own.
  The sidebar still has none.
- **The page itself is not in the path.** Its name is the title right below. A departure from Cloudscape,
  whose last breadcrumb is the page.
- **A list has no path**: the sidebar shows where it is.
- **The page gives its path**, as only it knows the names in it: `PageHeader`'s `trail`, shown in the
  header through a portal. Where an editor covers the header (the Automation builder), the path stays
  over the title.

## Considered options

- **The path over the title**: rejected once the header had room, as it put the title of a resource lower
  than the title of its list.
- **The Workspace as the first link**: rejected, its menu is at the top of the sidebar.

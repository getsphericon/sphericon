---
status: accepted
build: done
---

# The path starts at the overview and ends at the page

> Amends [[0353-the-path-to-a-page-is-in-the-header]] (what the path holds, and on which pages).

## Context

ADR 0353 put the path to a page in the header and left out the page itself, and gave a list no path.
So the header was empty on every list, on the overview and on most reports, and the path came and went
as the person moved between a list and its resources.

## Decision

- **Every page inside the shell shows a path**, so the header is never empty.
- **In a Workspace the path starts at the overview**, the home of its pages: "Overview / Contacts". On
  the overview itself the path is "Overview" alone. The account's pages and the console have no such
  home, and their path starts at the page's own list, or is the page alone.
- **The path ends with the page itself**, as in Cloudscape: its name as text, not a link, marked
  `aria-current="page"`. A long name is cut, as the title right below says it in full.
- **The shell gives the home and `PageHeader` the rest**: a page passes only the pages between the two
  (`trail`), and a list passes none.
- On a narrow screen the links go into the menu first; the page itself stays in view.

## Considered options

- **The overview as a home icon**: rejected, as the sidebar calls the same page by its name.

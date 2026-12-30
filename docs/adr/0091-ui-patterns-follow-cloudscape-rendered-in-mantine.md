---
build: done
---

# UI patterns follow Cloudscape, rendered in Mantine

The app's screens are lists, forms and detail pages over workspace resources, the shape of a cloud console. Each screen's
choices (how a delete is confirmed, when a form validates, what an empty list says) were made one screen at a time, and an
agent writing a new screen had no reference to copy but the nearest existing one. We want one source of interface patterns,
so that a new screen and a review of it can both be checked against a written rule.

## Decisions

- **[Cloudscape](https://cloudscape.design/patterns) is the one source of interface patterns.** We take its rules, not its
  components: the screens stay Mantine.
- **The order is the library's default, then Cloudscape, then a rule of our own.** The libraries are those the frontend is
  built on: Mantine, TanStack Form, TanStack Router and TanStack Query.
- **No code of ours is layered over a library to meet Cloudscape.** A screen never changes a component's default behavior or
  look, and the app adds no behavior a library lacks. A prop the component offers for the purpose is its own API, not a
  change of its default; restyling it, overriding its handlers or turning on an opt-in behavior the rule does not need is.
- **The rules live in `docs/standards/ui.md`**, in our words, with the Cloudscape page beside each. A change on their side
  leaves our rules as they are until we choose to follow it.
- **A rule of our own that contradicts Cloudscape stands only with its reason beside it.** Without one, nothing tells a
  reviewer whether it is a decision or an accident, so it is removed.
- **Patterns Cloudscape does not have are ours to settle, per ticket**: builders (Segment conditions, Automations) and the
  Broadcast flow.

## Considered options

- **Cloudscape first, restyling Mantine or adding code over the libraries where needed.** We did this in part and dropped it:
  the focus on the top-most error after a failed submit needed code over TanStack Form, which brought back a press that
  misses a moving button. Every upgrade would have to be checked against such overrides.
- **Several systems, the best page of each.** The rules differ where they overlap (Carbon makes an error a kind of empty state
  with its own copy, Cloudscape keeps it an alert or a toast), and an agent has to pick between them on every screen.
- **Carbon.** Clear rules on empty states, but nothing on resource management, deletion or validation.
- **Polaris, Primer, Pajamas, Atlassian.** We found no pattern text we could cite per rule.
- **A third-party skill or plugin for design.** Those set typography, color and CSS, which the theme owns here, and an
  installed skill is read by one agent where a file in `docs/` is read by all.
- **Nothing: keep following the nearest screen.** The screens already differed, and nothing said which was right.

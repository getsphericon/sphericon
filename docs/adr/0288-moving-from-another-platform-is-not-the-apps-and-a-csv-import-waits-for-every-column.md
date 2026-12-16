---
status: accepted
build: [2882]
---

# Moving from another platform is not the app's, and a CSV import waits for every column

> Amends [[0014-open-core-boundary]] (importers named by platform) and
> [[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]] (a header the app does not know is ignored).

## Context

ADR 0014 promised importers for four named platforms in the core. Each would follow another product's export
format, which changes without notice, for an act a Workspace does once.

The CSV import proposes a mapping from the headers it knows and ignores the rest. A column such as `Status`,
which says who opted out, is then left out unless the Member sees it, and the import makes people who left
mailable again.

## Decisions

- **The app knows no other platform's format.** There is no importer and no ready mapping for one.
- **The CSV import is the door**, and the headers of the app's own export are its format: they carry Tags, Custom
  fields, opt-outs, Suppressions and Confirmations with their times. Whatever prepares a move writes that file.
- **An import does not run until every column is decided.** A header the app does not know is proposed as
  undecided, not as ignored; the Member maps it or sets it to be skipped. One action skips all that are left.
- **The app does not guess from the cells.** No list of status words is read into a meaning.

## Considered options

- **Ready mappings for the common platforms.** A set of foreign formats to follow, for what a person does in the
  mapping once.
- **Recognizing opt-outs by their words.** It is right until it is not, about who may be mailed.

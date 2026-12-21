---
status: accepted
build: [2157]
---

# The /site contract takes a console form's values as they are

> **Amended by [[0332-the-site-contract-follows-the-task]].**
> Create and update have independent inputs. The site keeps field names on the wire.

> **Amended by [[0210-a-broadcasts-pages-and-contract-are-per-channel]]:** a Broadcast's form takes
> its Channel's update model as it is; the console composes no per-Channel schema.

> **Amended by [[0216-an-email-is-always-written-as-the-editors-document]]:** an email message is
> its `doc`; its `body` is never read on a write.

> **Amended by [[0234-a-create-requires-what-an-update-may-leave-blank]]:** a create takes the shape
> an update takes, and requires what the update may leave blank (a secret it keeps).

> Extends [[0203-a-console-form-edits-the-site-resource-as-it-is]] from the edit of a resource to
> every console form, and changes the paths of a problem's `errors` on every surface.

ADR 0203 made a resource's edit read and write one model. The rest of the console still converts:
an inventory of `src/` finds a trim before a dozen submits and in 14 schema fields, `''`↔`null`
pairs, secrets masked on read and dropped on save, fields of a kind the form switched away from
stripped before a write, defaults filled in the client, inputs regrouped (a sending window's days,
a token's lifetime, a cooldown in seconds), a schedule's local time turned into an instant, and
problem paths rewritten to the form's field names. Each is a place where the form and the server
can disagree unseen. A console form under ADR 0205 sends `value` and shows the server's `errors` at
their keys, so the contract takes over each of them.

## Decisions

- **The server trims text input and reads a blank optional text as none.** The client sends what was
  typed.
- **A read gives what a write takes, and a create takes what an update takes**: a blank text is
  `''`, an unchosen value `null` (ADR 0203), so a create form starts from the create model's
  defaults and an edit form from the resource.
- **A secret is never read back.** A write that carries it blank or absent keeps the stored one.
- **A write ignores the fields its kind does not use.** A body that declares the fields of every
  kind (a Rule action's) is read by its kind; a template's `body` beside its `doc` is not read.
- **The server fills what it defaults**: an Integration's name and whether it is the default; an
  unchanged postal address is not checked again.
- **The contract takes what the input gives**: a sending window keyed by weekday with `HH:MM`
  times, a personal token's lifetime in days, a cooldown in hours, an Integration's config as a
  union on its credential kind, an import column as its input model, a condition's day as a
  calendar date.
- **A Condition's day is read in the Workspace time zone**, on `/site` and `/api` alike, since a
  Condition has one shape on both ([[0181-a-conditions-shape-is-typed-by-the-place-it-is-used]]). It
  is whole on both sides: before it is before its start, after it is from the start of the next day.
  A value without an offset is read in the same zone
  ([[0087-a-date-without-an-offset-is-read-in-the-workspace-time-zone]]), so a bare date is on the
  day it names, and a birthday is compared as a date, with no zone.
- **A problem's field paths are written as the form names its fields**: `entries[1].name`, an index
  in brackets, on every surface (`internal/api/problem`). The path names the field refused, not its
  parent (an import column's `dateFormat`, not the column).
- **A scheduled time on `/site` is a local date and time in the Workspace's time zone.** The person
  scheduling reads and sets the Workspace's clock, not their browser's. A Local-time schedule
  (ADR 0157) is unchanged.

## Consequences

- `trimmed`, `localDateTime`, `resourceFormSchema`, `resourceAsItIs`, the per-resource `toValues`
  and `toBody`, `refusalField` with `formPathOf`, `storedValues`, `buildConfig`, `paramsOf`,
  `paramsToSave`, `ofItsKind`, `expiryOf`, `factOf` and their kin go.
- What stays is a widget's own shape: the query builder's tree, the Automation canvas's flow,
  Mantine `Select`'s string values and a `NumberInput`'s blank, which its bound field hands to the
  form as `null`.
- An `/api` client sends a Condition's moment test as a `day`, no longer an instant, and a change of
  the Workspace time zone moves where that day begins and ends.
- An `/api` client reads the bracketed paths: its problems change too, and the changelog says so.
- Each area's contract change lands before its pages move to TanStack Form (ADR 0205).

## Considered options

- **Convert in one client layer.** It is what grew: every resource needed its own exception, and a
  path that did not line up dropped a refusal to a toast without a word.
- **Keep dotted paths and convert them in the form.** One function, but the client then keeps a
  second naming of every field, which is what this ADR removes.
- **Read a Condition's day in the User time zone.** Two members who pick one day then save two
  Segments, and a Condition read by a third shows another day.
- **Keep the schedule in the browser's zone.** A team across zones then reads one Broadcast's time
  differently; the Workspace's zone is the one its reports and series use (ADR 0135).

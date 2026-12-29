---
status: accepted
build: [4241]
---

# The console edits a Contact's Custom fields as changes

> Amends [[0203-a-console-form-edits-the-site-resource-as-it-is]] and
> [[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]] for one member of one resource, under
> [[0332-the-site-contract-follows-the-task]].

## Context

`/site` kept a Contact's Custom fields out of its update, so a wrong value was corrected only through
the API or an import. The rest of the Contact is written whole, and the last write wins (ADR 0205).
That holds for a name or a city, which change rarely. A Custom field is often written by a machine: a
counter of orders, the date of the last visit, a plan kept by the billing system. A form that sent the
whole set would put back every value written since the page was opened, and each value put back would
be a `contact.field_changed` that starts Automations.

## Decisions

- **An update on `/site` carries the Custom fields a Member changed, by key.** A key left out keeps
  its value; `null` or a blank text clears it. The other fields are still written whole.
- **The form holds the changes, not the set.** It starts with none and shows each field with its
  change, else its stored value. A value typed back is no change. Save sends the form's values as they
  are.
- **An edit declares no field.** A key the Workspace has no Custom field of is refused. Declaring by
  use ([[0006-custom-fields-not-traits]]) is for content that arrives from the customer's systems.
- **An edit is typed by the field**, as a Set field is: a value the type does not read is refused at
  `customFields.<key>`.
- **A value equal to the stored one is no edit**, and is not checked. A retype rewrites no stored
  value ([[0247-a-custom-field-test-is-two-valued-and-typed-by-the-field]]), so a Contact may hold one
  its field no longer reads, and sending back a Contact as it was read must not be refused for it.
- **The screen says that the value may be written again** by the tracker or the API: an edit is a
  correction, not an owner of the field.

`/api` is unchanged: its update replaces the whole set and names the revision it was made on.

## Considered options

- **Send the whole set, as the other fields.** One rule for every member, and a page left open for an
  hour reverts what machines wrote in it.
- **Refuse a save over a newer revision.** ADR 0205 took revisions out of the console's writes, and
  every visit that moves a counter would refuse a Member's save.
- **An operation of its own for each field.** It has no conflict either, but the edit page has one
  Save, and one Save that makes several writes can fail in part.

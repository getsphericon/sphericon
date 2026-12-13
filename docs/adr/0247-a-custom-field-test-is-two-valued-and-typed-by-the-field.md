---
status: accepted
build: [2608, 2625, 2626]
---

# A Custom field test is two-valued and typed by the field

## Context

A Contact's Custom field is compiled two ways. Its number and moment tests run as a strict SQL/JSON
path that is false for a missing, null or differently typed value, so a negated group holds for such
a Contact. Its `eq` and `neq` compare the text of the stored value (`->>`), whatever the field's type,
and are SQL NULL for a missing or null value, so neither the test nor its negated group holds. "Is
set" counts a value of another type as set. The operand's type comes from the test the client sent,
not from the field. After a retype, which rewrites no stored value, the string `"42"` passes `eq 42`
and fails `gte 42`, and `42.0` fails `eq 42`. A Property test already follows the two-valued rule.

## Decisions

- **A field's type types its tests.** The operand is read as the field's type from the catalogue, and
  a number, a boolean and a moment compare as typed values (`42` equals `42.0`); only a text field
  compares text.
- **A value the field's type does not read is no value.** A missing key, a JSON null and a value of
  another shape (what `TypeReads` refuses) fail every test of the field, `neq` and "is set" included.
- **A negated group is the exact complement of its test.** Such a Contact is in it. A Segment, a Rule,
  a Branch and a Score read one rule, the one a Property test already follows; no Custom field leaf
  stays three-valued.
- **A retype says whom it leaves out.** Before a type change is saved, its screen gives the number of
  Contacts whose stored value the new type does not read. No one-off preview of how existing Segments
  move is built: no Workspace has data to carry over.

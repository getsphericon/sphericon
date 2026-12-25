# A language declared by an email

An email sphericon sends declares no language: its `<html>` has no `lang`, there is no `Content-Language`
header, and neither a message nor a Workspace has a language setting to fill them from.

## Why this is out of scope

The author writes a message in whichever language they choose, and the app does not know which (ADR 0381). A `lang`
taken from the Instance, the Workspace or the Contact locale would be a guess. A wrong one makes a screen reader
pronounce the whole email in another language, which is worse than none.

A language field on each message would be right, but it adds a field to Templates, Broadcasts, Automation steps and
the API that every author has to keep true.

Revisit with evidence that a mail client treats a message worse for the missing `lang`.

## Prior requests

- #3810: "Emails don't declare their language (no lang on <html>)"

---
status: accepted
build: done
---

# An email document holds its blocks in the editor's container

> Amends [[0216-an-email-is-always-written-as-the-editors-document]]: the document is written as the
> editor holds it, its blocks inside the container node.

## Context

The editor (`@react-email/editor`) holds a message's blocks in one `container` node at the top of
the document, and writes every document it saves that way. A document without one is wrapped when
the editor opens it: the editor replaces the whole document with the container holding it, and the
selection moves to the end of the message. When the message ends in a link, the editor shows that
link's menu over the text before anyone clicks.

Every document that did not come from the editor lacked the container: the starter Templates a
Brand kit makes, the example an agent is given in `email_schema`, a document an agent or the
external API writes, and all the fixtures.

## Decision

- **A document holds its blocks in the container**, as the editor holds them: some node at the top
  of `content` is a `container`, the editor's own check. A document without one is refused with the
  reason, on every entry point (site, external API, MCP) and in the lint; it is not wrapped by the
  server, as nothing else in a document is repaired (ADR 0040).
- `email_schema` says so in its rules and its example, and the starter Templates, the fixtures and
  the tests write the container.

## Consequences

- A message opens in the editor as it was saved: nothing in it changes before the Member edits it,
  and the caret starts at the top.
- The render does not change: the editor's export lays out a document with or without the container
  the same way, so the bodies stored with the fixtures stay as they are.
- An agent or a client that wrote the blocks straight into `content` gets the refusal, with the shape
  to write, and writes them again inside the container.

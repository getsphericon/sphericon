---
status: accepted
build: done
---

# An email is always written as the editor's document

> **Amended by [[0218-an-email-is-written-in-blocknote-and-rendered-to-html-in-go]]:** the editor's document is BlockNote's `Block[]`.

> Amends [[0040-email-content-is-html-authored-in-an-embedded-editor]]: point 2 no longer lets a
> message arrive as HTML, and the editor has no source mode. Amends
> [[0118-email-html-is-stored-and-sent-as-written]]: a body is the render of its document, never
> written by a client. Amends [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]]: a
> message's `body` is never read on a write.

## Context

ADR 0040 made the editor's JSON document the way a message is written, and kept a second way: a
body written as HTML, with no document, from the external API. Such a body opens in the editor as
source, a text field of HTML, because the editor cannot load HTML written elsewhere without
dropping what it does not model.

Every Template, Broadcast and Automation email step then has two shapes, and every surface handles
both: the editor, the API (write a body or a document, not both; a body clears the document), MCP,
the lint, the fixtures. The second shape is what a Member meets in the app when content came in as
HTML: no editor, only markup. Nobody writes a message by hand as HTML any more: an agent writes the
document from the schema `email_schema` returns, and converts HTML it is given into one.

## Decision

- **An email message is its editor document.** A Template, a Broadcast's email content and an
  Automation's email step are written as a `doc` on every entry point (site, external API, MCP).
  No input takes an email `body`; the lint takes a `doc` only.
- **The body is the server's render of the document**, stored with it in the same save and sent as
  it renders (ADR 0118). It is read back, never written.
- **The editor has no source mode.** Every message opens in the visual editor.
- **Fixtures hold the document and its render**, checked by a test against the real renderer.

## Consequences

- What the editor does not model cannot be sent: Outlook conditional comments and VML, a `<head>`,
  `<style>` and `@media` rules, classes, and Liquid `{% for %}` or `{% if %}` placed around blocks
  or table rows (inside a text they still run). HTML made elsewhere is converted to a document
  before it is written, with what the editor does not model left out.
- One shape per message: the "a body or a document, not both" rules and the clearing of a
  document by a body write are gone from the contract and the code.

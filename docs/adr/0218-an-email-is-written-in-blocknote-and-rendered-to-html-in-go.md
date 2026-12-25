---
status: accepted
build: [2277, 2271, 2272, 2273, 2274, 2275, 2276]
terms: [Email block]
---

# An email is written in BlockNote and rendered to HTML in Go

> **Amended by [[0391-an-email-is-personalized-by-its-variables-and-its-text-holds-no-liquid]]:** a
> variable has a fallback, a text of the document holds no Liquid, a property of an Event is inserted
> by its name, and an email has no conditions or loops.

> **Amended by [[0256-a-test-send-and-the-preview-show-the-real-mail]]:** Preview renders the email
> as the marketing send, footer, headers, wrapped links and pixel included, with sample data and
> inert tokens.

> **Amended by [[0255-the-author-writes-the-footer-and-the-system-supplies-what-it-lacks]]:** the
> unsubscribe link of a marketing send is the author's, from the Brand kit's footer copied into the
> message, and the system adds it only when the message lacks it. The footer is paragraphs, not a block.

> Replaces points 3 and 5 of [[0040-email-content-is-html-authored-in-an-embedded-editor]] (the
> editor's export run in goja; `@react-email/editor`) and the schema its point 4 gives an agent.
> Amends [[0216-an-email-is-always-written-as-the-editors-document]]: the editor's document is
> BlockNote's. Supersedes [[0217-an-email-document-holds-its-blocks-in-the-editors-container]]: a
> BlockNote document has no container. Amends [[0201-a-third-party-component-mantine-cannot-style-gets-a-css-module]]:
> the Inspector it was written for goes, the rule stays. Amends point 6 of ADR 0040: the editor offers
> BlockNote's named colors, and the Brand kit sets the style a message starts with. Amends point 7 of
> ADR 0040: the lint warns of no value outside the Brand kit.

## Context

ADR 0040 chose `@react-email/editor` and rendered its document by running the editor's own export
inside the Go binary in goja. The render works, at a cost the ADR accepted: a 2.7 MB script with
runtime shims tied to the editor's version, 70 to 120 MB of memory, 3 to 4 s before the first save
after a start, and a runtime that does not recover after a time limit stops it. The editor itself is
hard to use, and its Inspector needed the exception of ADR 0201.

What a Member wants is a Notion-like editor: blocks inserted with `/`, a handle to drag a block or
add one beside it, a menu on the block, a toolbar on selected text. Prior art splits in two: editors
of mostly-text email render each block to table HTML themselves, and layout builders compile MJML.
The first fits a Go server, and it is the kind of email this app writes.

Among the editors that give a Notion-like UI on React, BlockNote (built on ProseMirror and Tiptap) is
the one that ships all of it drawn with Mantine (`@blocknote/mantine`), under MPL-2.0 for the
packages used. Tiptap alone leaves every menu to write, and its Notion-like template needs a paid plan whose
license does not allow publishing the template's code in a public repository. Lexical publishes the
engine of its `/` menu and an experimental drag plugin; its `/` picker, its add button and its
toolbar are playground code to copy. Plate's free UI is shadcn and Tailwind code copied into the
app, and its add button and block handle menu are in its paid tier.

A throwaway prototype checked BlockNote 0.57.1 inside the app: the restricted schema, the menus,
light and dark schemes from the Mantine theme, an image upload into the Image library, a variable
inserted from a `{{` menu, and a Go converter of the stored document to email HTML (about 300 lines),
read in a browser at desktop and phone widths.

## Decisions

1. **The editor is BlockNote** (`@blocknote/core`, `@blocknote/react`, `@blocknote/mantine`), pinned
   to an exact version and upgraded only as a change of its own. No `@blocknote/xl-*` package (they
   are GPL or commercial). Its default behavior is taken wherever it can be: the `/` menu, the
   block handle with `+`, the handle's menu, the formatting toolbar, emoji, block colors, text
   alignment (justify included), and nesting a block under any block with Tab.
2. **The schema is ours, made with `BlockNoteSchema.create`** from BlockNote's own blocks where they
   exist. **Email blocks**: paragraph, heading of level 1 to 3 (no toggle heading), bullet and
   numbered list item, quote, image, divider, and a button of our own (its text, its URL, its
   alignment). Inline: text, link, and a variable of our own, inserted from a menu opened by `{{` and
   written into the HTML as the Liquid output tag `{{ name }}`. Styles: bold, italic, underline,
   strike, and text and background color as BlockNote's nine named colors.
3. **A message's document is BlockNote's `Block[]`, stored as the editor gives it.** It is the `doc`
   of ADR 0216: written on every entry point, the body rendered from it in the same save. The server
   checks a document by the schema and refuses one that does not fit, with the reason; it repairs
   nothing (ADR 0040). Pasted content the schema lacks (a level-4 heading, a CSS color) is to be
   brought into the schema by the editor, through BlockNote's `pasteHandler` option, so that a
   Member's paste does not fail a save.
4. **The render is Go, with no JavaScript runtime.** The server walks the blocks and writes email
   HTML: a 600 px container table with a fixed-width table for Outlook inside a conditional comment,
   one row per block, inline styles only, consecutive list items grouped into one list, a block's
   children indented under it, a table-based button, the named colors mapped to BlockNote's default
   values, and `color-scheme: light` (no dark variant). Liquid runs over the rendered HTML at send,
   as before.
5. **The style of a message is its own field**, beside its document: its background, fonts, text and
   accent colors and button radius. It is copied from the Brand kit when the message is authored,
   copied with the message like the rest of its content (ADR 0003), and changed for that message in
   a Style panel. An agent or the API writes it with the document; a write without it takes the
   Brand kit's. The editor uses the available form width for writing. Preview shows the rendered
   email at desktop and phone widths.
6. **The preview text is a field of the message**, beside the subject, not a block.
7. **The lint compares nothing to the Brand kit.** Its warnings of a color or a font outside the
   Brand kit (`off_brand_color`, `off_brand_font`) go: the editor offers its own colors, and a
   message's fonts are its style's.
8. **The editor's canvas is always light**, like the email it shows; BlockNote's menus follow the
   app's scheme; if BlockNote cannot tell the two apart, the whole editor stays light. Its colors come from Mantine's variables through BlockNote's theme; the app's font
   takes one rule of a CSS module (ADR 0201), since BlockNote sets its own.
9. **An agent writes `Block[]`**, from the JSON Schema `email_schema` returns, which we write: BlockNote
   publishes none. It is the one definition of a document and of a style: the server validates a
   write by the same two schemas (draft 2020-12), with a JSON Schema validator, and each violation
   is refused at its path with the reason in words. The rules a schema has no keyword for are
   custom formats of it (a link's, a button's and an image's address, a variable's name); only the
   limits of a document (its size, depth and count of blocks) are checked by hand, before it.
10. **One golden document holds every Email block and style**, a test fails when a block of the schema
    is missing from it, and its render is a fixture. A release of the renderer is read in Gmail,
    Outlook and Apple Mail through test sends.
11. **The switch is made at once.** `@react-email/editor`, goja, `packages/emaildoc` and its embedded
    bundle go; fixtures and starter Templates are rewritten; no document of the old format is read
    or converted (the project is greenfield).

Not built now: columns, a spacer, a link on an image, Brand kit colors on text, tables, code, check
lists, duplicating a block. An email has no condition
(ADR 0391).

## Considered options

- **Keep `@react-email/editor` and its render in goja.** Rejected: the runtime's cost and fragility
  above, and an editor that is hard to use.
- **Tiptap with menus of our own** (about 1,000 to 1,400 lines of UI) and Tiptap JSON. A stable
  format of our own, but every menu written and kept by us, where BlockNote's are maintained for us.
- **Render to MJML and compile it in Go.** Rejected: the Go ports of MJML are young or unmaintained,
  and MJML drops a Liquid tag placed between sections. A text-first email needs no layout engine.
- **Lexical, Plate, Tiptap's paid menus**: see Context.

## Consequences

- The goja runtime, its shims, its start time and its memory are gone; a document renders in the
  request that saves it.
- BlockNote is 0.x and promises no stability of its JSON. The pinned version and the golden document
  catch a change on upgrade. BlockNote refuses to load a document with a block, inline content or
  style its schema lacks, so renaming or removing one later needs a migration of the stored
  documents first.
- The renderer and the server's check follow BlockNote's props on every default block
  (`textColor`, `backgroundColor`, `textAlignment`) and `children` under any block.
- BlockNote's interface text comes from its own dictionaries, chosen by the app's language; its types
  conflict with `exactOptionalPropertyTypes`, which one module of ours wraps.
- A link whose whole URL is a variable (`{{ unsubscribe_url }}`) is prefixed with `https://` by
  BlockNote's link toolbar; the unsubscribe link of a marketing send is the footer's.
- ADR 0217's container rule, its refusal and its fixtures go with the old format.

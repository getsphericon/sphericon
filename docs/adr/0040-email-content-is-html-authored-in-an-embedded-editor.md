# Email content is authored in an embedded editor; the server builds the HTML

Message content was a subject plus an MJML body. The body field was a plain `Textarea`, an agent that drafted through
MCP got an MJML string and nothing else (no brand, no vocabulary, no feedback), and a malformed body failed only when a
send was planned. A survey of the AI email tools and the embeddable editors showed that the vendors whose agents produce
good-looking mail narrow what the agent writes, hold the brand as data and give the agent a lint. The editors store a
JSON document of their own. Two throwaway prototypes showed that an editor cannot load HTML written elsewhere without
dropping what it does not model (Outlook conditional comments, `<head>`, `<style>`, `@media`, classes).

## Decisions

- **One format on every surface.** Templates, Broadcasts, Automation steps, Transactional sends, the external API and MCP
  all carry the same Message content. No input accepts MJML.
- **A message is the editor's document, and the server builds the HTML** in the same save and stores both. The
  document is the `doc` of a Template, a Broadcast and an Automation's email step on every entry point, and the
  lint takes it too. The HTML, the `body`, is read back and never written, and the editor has no source mode. A
  document that cannot be rendered is refused, so a stored document always has its HTML and they never disagree.
- **What the editor does not model cannot be sent**: Outlook conditional comments and VML, a `<head>`, `<style>`
  and `@media` rules, classes. HTML made elsewhere is converted to a document before it is written, with those
  left out: an agent does it from the schema.
- **The editor is BlockNote, in the core, and the render is Go**
  ([[0218-an-email-is-written-in-blocknote-and-rendered-to-html-in-go]]). Its inputs are capped (size, depth, count of
  blocks). Saving renders; the send path never renders a document.
- **An agent writes the same document**, from the schema MCP returns, and starts from a copy of a starter Template. The server
  answers an invalid document with a `422` and the reason: it never repairs or drops anything in silence.
- **The Brand kit is data of the Workspace** (glossary): it sets the style a message starts with, an MCP tool returns it to an
  agent, and its values are written into the message when it is authored. No token resolves at send time, so editing the
  Brand kit never changes a message already written (ADR 0003 holds).
- **A lint, in Go, over the rendered HTML**, serves the author, an agent, the save and the send planner. It blocks only what
  cannot render. Everything else is a warning returned to the author, such as a missing alt text or low contrast. It compares
  nothing to the Brand kit (ADR 0218) and does not judge the weight of a message
  ([[0188-content-checks-flag-placeholders-hidden-text-and-no-reply-senders]]).
- **The HTML is not sanitized.** A Contact's data is escaped by Liquid where the body writes it
  ([[0118-email-html-is-stored-and-sent-as-written]]).
- **Variables are a first-class feature of the editor**, and the text of a message holds no other Liquid
  ([[0391-an-email-is-personalized-by-its-variables-and-its-text-holds-no-liquid]]).
- **Starter Templates are made from the Brand kit**, when it is first saved, not when the Workspace is created, so a copy never
  carries brand values that are not the Workspace's. They link to the website the Brand kit names. Editing the Brand kit
  offers an explicit "recreate the starter Templates"; it never touches a message already written.

## Considered options

- **MJML as the content.** We did this and dropped it, for the reasons above.
- **A body written as HTML, beside the document.** We did this and dropped it: every Template, Broadcast and Automation email step
  had two shapes that every surface had to handle, and nobody writes a message by hand as HTML any more.
- **`@react-email/editor`, its own export code run in an embedded JavaScript runtime in the Go binary.** We did this and dropped
  it: the runtime cost 2.7 MB of script, 70 to 120 MB of memory and 3 to 4 s before the first save after a start, it did not
  recover after a time limit stopped it, and the editor was hard to use.
- **Sanitizing the HTML twice**, on save and again on each recipient's rendered message. We did this and dropped it: none of it
  protected anyone, as the authors are the Workspace's own members and a mail client runs no script.

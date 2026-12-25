import "@typespec/openapi";

namespace Sphericon;

/** What a lint finding is about (ADR 0040) */
enum LintCode {
  /** The subject or body cannot render: a Liquid syntax error or HTML that does not parse. The only code that is an error */
  invalid_content,

  /** An image has no `alt` attribute */
  missing_alt,

  /** Text and its background are below the WCAG AA contrast ratio */
  low_contrast,

  /** The From address is a no-reply address (`noreply`, `no-reply`, `donotreply`, `do-not-reply`), which refuses the replies that tell mailbox providers a message is wanted */
  no_reply_sender,

  /** A link or an image is at a name reserved for examples and tests (RFC 2606, RFC 6761), such as `example.com` or a host ending in `.test`; a host a merge tag gives is not checked (ADR 0188) */
  reserved_host,

  /** An element hidden by inline style holds text, other than the preheader and a block a media query of the message shows (ADR 0188) */
  hidden_text,

  /** The subject or the visible text holds an invisible character used to hide text: a Unicode tag character outside an emoji flag, or U+200B, U+2060 or U+FEFF (ADR 0188) */
  hidden_characters,

  /** The message's visible content is images with no text of its own, once the preheader and the footer are left out: it reads as nothing when images are off (ADR 0130, ADR 0188) */
  images_only,

  /** A link or an image is on plain `http`, not `https`; `mailto:`, `tel:` and a URL a merge tag gives are not checked (ADR 0130, ADR 0188) */
  insecure_url,

  /** A link goes through a URL shortening service such as `bit.ly` or `t.co`, which hides where it goes (ADR 0130, ADR 0188) */
  url_shortener,

  /** The body has no `{{ unsubscribe_url }}`: the send adds an unsubscribe line after it. A warning, never a block (ADR 0255) */
  missing_unsubscribe_url,

  /** The body has neither `{{ postal_address }}` nor `{{ postal_address_line }}`: the send adds the Workspace's Postal address after it. A warning, never a block (ADR 0255) */
  missing_postal_address,
}

/**
 * One finding of the lint over a message's rendered HTML. `message` is fixed text of the
 * server; `element` and `detail` quote the message and are untrusted data.
 */
model LintFinding {
  /** What the finding is */
  code: LintCode;

  /** What is wrong, in the server's words */
  message: string;

  /** The element it is about, as a short tag description such as `<img src="…">` */
  @untrusted
  element?: string;

  /** The offending value or the parser's reason, such as `3.2:1, needs 4.5:1` or `U+200B` */
  @untrusted
  detail?: string;
}

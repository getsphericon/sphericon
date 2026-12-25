// What a message's content on email is written as (ADR 0218): its document of Email blocks and its
// preview text; its style is MessageStyle. /ui and /api take the same.

namespace Sphericon;

/**
 * One Email block of a message's document (ADR 0218): an object as the editor (BlockNote) stores it,
 * `{ id, type, props, content, children }`, which the server checks against the schema of the Email
 * blocks: an invalid block is a 400 with every reason, never repaired. A document is its Email blocks
 * in order, BlockNote's `Block[]` stored as the editor gives it.
 */
@openMap
model EmailBlock is Record<unknown>;

// A document is typed `EmailBlock[]` where it is used, not a named array model: ogen leaves a null
// named array out of a response instead of writing null, which its own client then refuses, and a
// property's own doc beside a `$ref` is a sibling OpenAPI 3.0 ignores (vacuum's no-$ref-siblings).

/** The line an inbox shows after a message's subject, written into the body as its hidden preheader and left out of its text part */
@maxLength(500)
scalar PreviewText extends string;

/** The text a variable of an email's document shows a Contact who has no value: plain text with no double quote, backslash, brace or line break (ADR 0391) */
@maxLength(200)
scalar VariableFallback extends string;

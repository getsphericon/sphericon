// What a message's content on email is written as (ADR 0218): its document of Email blocks and its
// preview text; its style is MessageStyle. /site and /api take the same.

namespace Sphericon;

/**
 * One Email block of a message's document (ADR 0218): an object as the editor (BlockNote) stores it,
 * `{ id, type, props, content, children }`, which the server checks against the schema of the Email
 * blocks: an invalid block is a 422 with every reason, never repaired.
 */
@openMap
model EmailBlock is Record<unknown>;

// A read gives its document as `EmailBlock[] | null`, not `EmailDocument | null`: ogen leaves a null
// named array out of a response instead of writing null, which its own client then refuses.
/** A message's document: its Email blocks in order, BlockNote's `Block[]` stored as the editor gives it (ADR 0218). A read gives null while nothing is written; an input that takes null takes it as omitted. */
model EmailDocument is EmailBlock[];

/** The line an inbox shows after a message's subject, written into the body as its hidden preheader and left out of its text part */
@maxLength(500)
scalar PreviewText extends string;

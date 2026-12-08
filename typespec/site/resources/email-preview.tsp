using TypeSpec.Http;

namespace Sphericon;

/** Request body for a preview: a message's content on email as its editor holds it, unsaved (ADR 0218) */
model SitePreviewEmailInput {
  /** The line an inbox shows after the subject; empty for none */
  previewText?: PreviewText;

  /** The message's style; without one the preview takes the Workspace's Brand kit, as a save does */
  style?: MessageStyleInput;

  /** The message's document of Email blocks, checked and rendered as a save does */
  doc: EmailDocument;
}

/** A message's content on email rendered as a save would store it */
model SitePreviewEmailResult {
  /** HTML body with Liquid merge tags: the body a save of the same content would store */
  @untrusted
  body: string;
}

@route("/workspaces/{workspaceId}/email-preview")
@tag("Site Email Preview")
namespace SiteEmailPreview {
  /**
   * Render a message's content on email that is not saved, for its editor's Preview: the body a
   * save of the same document, style and preview text would store, from the same render. It writes
   * nothing. An invalid document or style is a 422 with every reason under its path, as a save's.
   * Every Member who may edit a message may preview it.
   */
  @post
  @requiresPermissions(#[])
  op render(@path workspaceId: EntityId, @body body: SitePreviewEmailInput):
    | SitePreviewEmailResult
    | Problem;
}

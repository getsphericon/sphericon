using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Request body for a preview: a message's content on email as its editor holds it, unsaved (ADR 0218) */
model SitePreviewEmailInput {
  /** The line an inbox shows after the subject; empty for none */
  previewText?: PreviewText;

  /** The message's style; without one the preview takes the Workspace's Brand kit, as a save does */
  style?: MessageStyleInput;

  /** The message's document of Email blocks, checked and rendered as a save does */
  doc: EmailBlock[];
}

/** A message's content on email rendered as a send shows it */
model SitePreviewEmailResult {
  /** HTML of the mail a marketing send of the content makes, with the sample merge data of a Test send, its footer, wrapped links and pixel inert (ADR 0256) */
  @untrusted
  body: string;
}

@tag("Site Email Preview")
namespace SiteEmailPreview {
  /**
   * Render a message's content on email that is not saved, for its editor's Preview: the body a
   * save of the same document, style and preview text would store, shown as a marketing send
   * renders it (ADR 0256), the same mail a Test send makes. It writes nothing. An invalid document or style is a 400 with every reason under its path, as a save's.
   * Every Member who may edit a message may preview it.
   */
  @effect("read")
  @post
  @requiresPermissions(#[])
  @action("email-previews")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePreviewEmailInput,
  ): SitePreviewEmailResult | SiteErrorResponse;
}

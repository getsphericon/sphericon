using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Request body for a preview: an SMS's content as its editor holds it, unsaved (ADR 0210) */
model SitePreviewSmsInput {
  /** The text, plain, with Liquid merge tags, as the editor holds it */
  text: string;

  /** Whether each http(s) link of the text goes out as a short tracked link, which the part count takes into account */
  linkTracking: boolean;
}

/** An SMS's content rendered for a sample Contact, as it would be sent */
model SitePreviewSmsResult {
  /** The text with its merge tags, filters and conditions rendered for the sample Contact; its links as written */
  @untrusted
  text: string;

  /** The parts the text is sent in, its links counted as short links while link tracking is on */
  parts: int32;
}

@tag("Site SMS Preview")
namespace SiteSmsPreview {
  /**
   * Render an SMS's text that is not saved, for its editor's Preview: the text a send of it would
   * go out as to a sample Contact, from the same render, and the parts it takes. It writes nothing
   * and sends nothing. A text that does not render is a 400 with its reason under `/text`, as a
   * save's. Every Member who may edit a message may preview it.
   */
  @effect("read")
  @post
  @requiresPermissions(#[])
  @action("sms-previews")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePreviewSmsInput,
  ): SitePreviewSmsResult | SiteErrorResponse;
}

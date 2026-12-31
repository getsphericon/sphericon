using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Request body for a preview: a Telegram message's text as its editor holds it, unsaved (ADR 0210) */
model SitePreviewTelegramInput {
  /** The text, in Telegram's HTML subset, with Liquid merge tags, as the editor holds it */
  text: string;
}

/** A Telegram message's text rendered for a sample Contact, as it would be sent */
model SitePreviewTelegramResult {
  /** The text with its merge tags, filters and conditions rendered for the sample Contact, each value escaped for Telegram's HTML; its links as written */
  @untrusted
  text: string;
}

@tag("Site Telegram Preview")
namespace SiteTelegramPreview {
  /**
   * Render a Telegram message's text that is not saved, for its editor's Preview: the text a send
   * of it would go out as to a sample Contact, from the same render. It writes nothing and sends
   * nothing. A text that does not render is a 400 with its reason under `/text`, as a save's. Every
   * Member who may edit a message may preview it.
   */
  @effect("read")
  @post
  @requiresPermissions(#[])
  @action("telegram-previews")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePreviewTelegramInput,
  ): SitePreviewTelegramResult | SiteErrorResponse;
}

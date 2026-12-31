using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Request body for a preview: a WhatsApp message's content as its editor holds it, unsaved */
model SitePreviewWhatsAppInput {
  /** The content, as the editor holds it */
  content: WhatsAppContent;
}

/** The values of a WhatsApp message rendered for a sample Contact, which the editor writes into the template's text */
model SitePreviewWhatsAppResult {
  /** The body's values, in the content's order */
  @untrusted
  body: string[];

  /** The header's value, empty when there is none */
  @untrusted
  headerText: string;

  /** The buttons' suffixes, in the content's order */
  @untrusted
  buttons: string[];

  /** The media header's URL, empty when there is none */
  @untrusted
  headerMediaUrl: string;
}

@tag("Site WhatsApp Preview")
namespace SiteWhatsAppPreview {
  /**
   * Render the values of a WhatsApp message that is not saved, for its editor's Preview, for a
   * sample Contact. It writes nothing and sends nothing. A value that does not render is a 400.
   */
  @effect("read")
  @post
  @requiresPermissions(#[])
  @action("whatsapp-previews")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePreviewWhatsAppInput,
  ): SitePreviewWhatsAppResult | SiteErrorResponse;
}

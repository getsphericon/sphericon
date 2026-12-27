using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@tag("Site WhatsApp")
namespace SiteWhatsApp {
  /** Issue a WhatsApp start link for a contact. Each call issues a new link. */
  @action("whatsapp-start-links")
  @autoRoute
  @post
  @requiresPermissions(#[])
  op createStartLink(
    ...ResourceParameters<SiteContactResource>,
    @body body: IssueWhatsAppStartLinkInput,
  ): WhatsAppStartLinkResource | SiteErrorResponse;
}

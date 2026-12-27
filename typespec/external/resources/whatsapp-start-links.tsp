using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@tag("WhatsApp")
namespace WhatsappStartLinks {
  /** Issue a `wa.me` link for a contact. The number that sends its prefilled START is confirmed and, when free, given to the contact. */
  @summary("Create a Contact's WhatsApp start link")
  @action("whatsapp-start-links")
  @autoRoute
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  op issue(
    ...ResourceParameters<ContactResource>,
    ...IdempotencyKeyHeader,
    @body body: IssueWhatsAppStartLinkInput,
  ): RateLimited<WhatsAppStartLinkResource> | ApiProblem;
}

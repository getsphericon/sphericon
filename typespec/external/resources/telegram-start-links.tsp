using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@tag("Telegram")
namespace TelegramStartLinks {
  /** Issue a start link for a contact: `https://t.me/<bot>?start=<token>`. The chat that starts with it binds to the contact, once. Each call issues a new link. */
  @summary("Create a Contact's Telegram start link")
  @action("telegram-start-links")
  @autoRoute
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  op issue(
    ...ResourceParameters<ContactResource>,
    ...IdempotencyKeyHeader,
    @body body: IssueTelegramStartLinkInput,
  ): RateLimited<TelegramStartLinkResource> | ApiProblem;
}

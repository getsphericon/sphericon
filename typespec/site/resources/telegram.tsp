using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Telegram chat a contact is reached through: its own, or that of one of its visitors. Made only by what the bot receives, so it is read here and never written. */
model SiteBindingResource {
  /** Unique identifier */
  id: EntityId;

  /** The Telegram integration (the bot) the chat is on */
  integrationId: EntityId;

  /** The bot's name as the integration is named */
  integrationName: string;

  /** The bot's `@username`, without the @-sign */
  botUsername: string | null;

  /** When the chat was bound to its current owner */
  boundAt: Timestamp;
}

@tag("Site Telegram")
namespace SiteTelegram {
  /** List the Telegram chats a contact is reached through */
  @action("bindings")
  @autoRoute
  @get
  @requiresPermissions(#[])
  op listBindings(...ResourceParameters<SiteContactResource>):
    | SiteBindingResource[]
    | SiteErrorResponse;

  /** Issue a Telegram start link for a contact. Each call issues a new link. */
  @action("telegram-start-links")
  @autoRoute
  @post
  @requiresPermissions(#[])
  op createStartLink(
    ...ResourceParameters<SiteContactResource>,
    @body body: IssueTelegramStartLinkInput,
  ): TelegramStartLinkResource | SiteErrorResponse;
}

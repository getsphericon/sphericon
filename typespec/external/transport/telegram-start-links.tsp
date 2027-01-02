// The Telegram start link of a Contact: /ui and /api take the same input and answer the same
// resource.

namespace Sphericon;

/** Request body for issuing a Telegram start link */
@example(#{ integrationId: "4410" })
model IssueTelegramStartLinkInput {
  /** The Telegram bot the link is for; null or omitted means the workspace's default Telegram integration. A disabled or archived bot, or an integration of another channel, is refused with 400. */
  integrationId?: EntityId | null;
}

/** A Telegram start link: the person who opens it and presses Start binds their chat to the contact it was issued for. The link works once. */
@example(#{
  url: "https://t.me/acme_bot?start=Zk3p9QxL2mTt",
  expiresAt: "2026-04-13T09:30:00Z",
})
model TelegramStartLinkResource {
  /** `https://t.me/<bot>?start=<token>`. The token is shown only here: treat the link as a secret until it is used. */
  @secret
  url: string;

  /** When the link lapses, 30 days after it is issued */
  expiresAt: Timestamp;
}

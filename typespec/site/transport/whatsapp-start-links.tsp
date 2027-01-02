// The WhatsApp start link of a Contact: /ui and /api take the same input and answer the same
// resource.

namespace Sphericon;

/** Request body for issuing a WhatsApp start link */
@example(#{ integrationId: "4410" })
model IssueWhatsAppStartLinkInput {
  /** The WhatsApp integration (the business number) the link is for; null or omitted means the workspace's default WhatsApp integration. A disabled or archived one, an integration of another channel, or a number whose phone number is not known yet, is refused with 400. */
  integrationId?: EntityId | null;
}

/** A WhatsApp start link: the person who opens it and sends the prefilled message confirms their number, which is given to the contact when the contact has none and no other contact holds it. The link works once. */
@example(#{
  url: "https://wa.me/14155550100?text=START%20Zk3p9QxL2mTt",
  expiresAt: "2026-04-13T09:30:00Z",
})
model WhatsAppStartLinkResource {
  /** `https://wa.me/<number>?text=START%20<token>`. The token is shown only here: treat the link as a secret until it is used. */
  @secret
  url: string;

  /** When the link lapses, 30 days after it is issued */
  expiresAt: Timestamp;
}

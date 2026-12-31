// The Source of a Contact (ADR 0425), as a read of the Contact and its Data export show it: /ui and
// /api answer with the same.

namespace Sphericon;

/** What brought a contact: an ad (`paid_*`), an unpaid search result, a link in a social network or an email, a broadcast or automation of this workspace (`message`), an AI assistant, another site (`referral`), or nothing that is known of the visit (`direct`) */
enum ContactSourceKind {
  paid_search,
  paid_social,
  paid_other,
  organic_search,
  organic_social,
  email,
  message,
  ai_assistant,
  referral,
  direct,
}

/** What brought a contact to the site, or the lead it left in an ad platform's form. The campaign and the UTM parameters are as the address or the platform gave them, null when not given */
model ContactSource {
  /** What it is */
  kind: ContactSourceKind;

  /** When the visit started or the lead was left */
  occurredAt: Timestamp;

  /** The campaign's id: `utm_id` or the lead's */
  @untrusted
  campaignId: string | null;

  /** The campaign's name: `utm_campaign` or the lead's */
  @untrusted
  campaignName: string | null;

  /** `utm_source` */
  @untrusted
  utmSource: string | null;

  /** `utm_medium` */
  @untrusted
  utmMedium: string | null;

  /** `utm_term` */
  @untrusted
  utmTerm: string | null;

  /** `utm_content` */
  @untrusted
  utmContent: string | null;

  /** The page before the visit, without its query */
  @untrusted
  referrer: string | null;

  /** The broadcast, for the kind `message` */
  broadcastId: EntityId | null;

  /** The automation, for the kind `message` */
  automationId: EntityId | null;
}

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** An Engagement tracking grant or refusal a member records on the Contact card for one of the contact's Destinations (ADR 0120), as `manual`: which one is the operation it is sent to */
model SiteRecordEngagementTrackingInput {
  /** The Channel the consent is for */
  channel: EngagementTrackingChannel;

  /** The contact's Destination that consented or refused: its email address on `email`, its phone on `sms`, the Telegram user id of one of its chats on `telegram` */
  @maxLength(320)
  destination: string;
}

// A member records a refusal of tracking or a grant; a grant over a standing `denied` is refused,
// since only the person lifts a refusal (ADR 0121). There is deliberately no operation that lifts
// a `denied`: do not add one.
@route("/workspaces/{workspaceId}/contacts/{contactId}/engagement-tracking-grants")
@tag("Site engagement tracking")
namespace SiteEngagementTrackingGrants {
  /**
   * Record a grant of tracking the person made to you (by phone, by reply) for one of the
   * contact's Destinations, as `manual`, now. It is refused with a conflict over a standing
   * `denied`: only the person can lift a refusal. 400 when the Destination is not the contact's.
   */
  @post
  @requiresPermissions(#[])
  op create(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @body body: SiteRecordEngagementTrackingInput,
  ): EngagementTrackingObservationResult | SiteErrorResponse;
}

@route("/workspaces/{workspaceId}/contacts/{contactId}/engagement-tracking-refusals")
@tag("Site engagement tracking")
namespace SiteEngagementTrackingRefusals {
  /**
   * Record a refusal of tracking the person made to you (by phone, by reply) for one of the
   * contact's Destinations, as `manual`, now. It always applies and is kept in the immutable
   * `<channel>.engagement_tracking_denied` event. 400 when the Destination is not the contact's.
   */
  @post
  @requiresPermissions(#[])
  op create(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @body body: SiteRecordEngagementTrackingInput,
  ): EngagementTrackingObservationResult | SiteErrorResponse;
}

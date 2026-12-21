using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Outcome of a transactional send */
enum SiteTransactionalEmailDeliveryState {
  /** Claimed but not yet completed (in flight, or left behind by a crash) */
  pending,

  /** Accepted by the email provider */
  sent,

  /** Skipped: the destination was on the workspace suppression list */
  suppressed,

  /** The provider call failed */
  failed,

  /** Handed to the provider, whose answer never came: it may or may not have gone out, and is never sent again */
  unconfirmed,
}

/** The channel a transactional send went out on (email today; sms reserved) */
enum SiteTransactionalEmailChannel {
  email,
}

/** One transactional send: the durable, read-only trace of an `/api/emails` call */
@resource("transactional-emails")
@segment("transactional-emails")
@parentResource(SiteWorkspaceResource)
model SiteTransactionalEmailResource {
  /** Unique identifier */
  @key("transactionalEmailId")
  id: EntityId;

  /** The channel this send went out on */
  channel: SiteTransactionalEmailChannel;

  /** Normalized (lower-cased) destination address */
  destination: string;

  /** The id of the Template rendered at send time (bound by reference), null once that Template is deleted */
  templateId: EntityId | null;

  /** The contact this destination resolved to, when one existed */
  contactId: EntityId | null;

  /** Outcome of the send */
  deliveryState: SiteTransactionalEmailDeliveryState;

  /** Provider error message, present when the delivery state is `failed` */
  error: string | null;

  /** True when the send went through a Test inbox: captured, not delivered */
  captured: boolean;

  /** Creation timestamp */
  createdAt: Timestamp;
}

// Read-only send trace: list only. Nested via @parentResource + @autoRoute.
@tag("Site Transactional Emails")
namespace SiteTransactionalEmails {
  /** List transactional sends, most recent first */
  @listsResource(SiteTransactionalEmailResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(
    ...ResourceCollectionParameters<SiteTransactionalEmailResource>,
    ...PageQuery,

    /** Only sends whose normalized recipient address contains this text */
    @query search?: string,

    /** Only sends with one of these outcomes; every outcome when absent */
    @query(#{ explode: true })
    deliveryState?: SiteTransactionalEmailDeliveryState[],
  ): Page<SiteTransactionalEmailResource> | SiteErrorResponse;
}

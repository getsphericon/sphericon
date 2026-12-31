using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * Where a Message is in its delivery: what the send decided (`pending`, claimed and unanswered;
 * `sent`, accepted by the provider; `skipped`; `failed`; `unconfirmed`, the provider's answer never
 * came) and what the provider reported since.
 */
enum MessageDeliveryState {
  ...StepMessageState,

  /** The provider reported the message delivered */
  delivered,

  /** The provider reported the message bounced */
  bounced,

  /** The provider reported that the message did not reach the person (SMS) */
  undelivered,
}

/** What asked for the message */
enum MessageKind {
  /** A Broadcast */
  broadcast,

  /** A Step of an Automation */
  automation,

  /** A call of `POST /api/emails` */
  transactional,

  /** The email that asks an address to confirm its subscription */
  confirmation,

  /** A fresh link to the Preference page, sent to the person who asked for it */
  preference,
}

/** One message the Workspace sent or decided not to send, on any Channel */
@resource("messages")
@segment("messages")
@parentResource(SiteWorkspaceResource)
model SiteMessageResource {
  /** Unique identifier */
  @key("messageId")
  id: EntityId;

  /** What asked for the message */
  kind: MessageKind;

  /** The delivery channel */
  channel: ChannelStateChannel;

  /** The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased */
  contactId: EntityId | null;

  /** The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message */
  destination: string | null;

  /** The subject the person received; null on every Channel but email, for a message that was not sent, and once the Contact is erased */
  @untrusted
  subject: string | null;

  /** The Broadcast that sent the message; null on every other kind */
  broadcastId: EntityId | null;

  /** The Automation that sent the message; null on every other kind */
  automationId: EntityId | null;

  /** The Template the send referenced */
  templateId: EntityId | null;

  /** Where the message is in its delivery */
  deliveryState: MessageDeliveryState;

  /** Why a `skipped` message was skipped; null on every other delivery state */
  skippedReason: SkippedReason | null;

  /** What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state */
  @untrusted
  error: string | null;

  /** True when a Test inbox took the message: it was captured and reached nobody */
  captured: boolean;

  /** When the send was claimed, before the provider was called */
  createdAt: Timestamp;
}

/** The filters of the Messages list; every one is optional and they combine with AND */
model SiteMessagesListFilter {
  /** Only the messages whose destination contains this text, ignoring case */
  @query search?: string;

  /** Only the messages for this Contact; every message when absent. A Contact the Workspace does not have has none */
  @query contactId?: EntityId;

  /** Only the messages of these kinds; every kind when absent */
  @query(#{ explode: true }) kind?: MessageKind[];

  /** Only the messages on these Channels; every Channel when absent */
  @query(#{ explode: true }) channel?: ChannelStateChannel[];

  /** Only the messages in these delivery states now; every state when absent */
  @query(#{ explode: true }) deliveryState?: MessageDeliveryState[];

  /** Only the messages whose send was decided at or after this time (`createdAt`) */
  @query createdAfter?: Timestamp;

  /** Only the messages whose send was decided strictly before this time (`createdAt`) */
  @query createdBefore?: Timestamp;
}

// Read-only send trace: list only. Nested via @parentResource + @autoRoute.
@tag("Site Messages")
namespace SiteMessages {
  /** List the Workspace's messages of every kind and Channel, newest first */
  @listsResource(SiteMessageResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(
    ...ResourceCollectionParameters<SiteMessageResource>,
    ...PageQuery,
    ...SiteMessagesListFilter,
  ): Page<SiteMessageResource> | SiteErrorResponse;
}

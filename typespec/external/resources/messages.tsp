using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * Where a Message is in its delivery: a send Step's states (`pending`, claimed and unanswered;
 * `sent`, accepted by the provider; `skipped`, see `skippedReason`; `failed`, see `failure`;
 * `unconfirmed`) and the provider's reports. `unconfirmed` is final: the provider's answer never
 * came, so the message may or may not have gone out; the app never sends it again, it counts
 * against every send limit as a sent message does, and a client may send it again with a new
 * `Idempotency-Key`. Open: a client accepts a value it does not know.
 */
enum MessageDeliveryState {
  ...StepMessageState,

  /** The provider reported the message delivered */
  delivered,

  /** The provider reported the message bounced */
  bounced,

  /** The provider reported that the message did not reach the person (SMS), see `undeliveredCode` */
  undelivered,
}

/** What asked for the message. Open: a client accepts a value it does not know. */
enum MessageKind {
  /** A Broadcast, see `broadcastId` */
  broadcast,

  /** A Step of an Automation, see `automationId` */
  automation,

  /** A call of `POST /emails` */
  transactional,

  /** The email that asks an address to confirm its subscription */
  confirmation,

  /** A fresh link to the Preference page, sent to the person who asked for it */
  preference,
}

const ExampleMessage: MessageResource = #{
  id: "8101",
  kind: MessageKind.broadcast,
  channel: "email",
  contactId: "1001",
  deliveryState: MessageDeliveryState.delivered,
  destination: "ann@example.com",
  subject: "Our spring collection",
  broadcastId: "3001",
  automationId: null,
  templateId: null,
  skippedReason: null,
  failure: null,
  captured: false,
  tracked: true,
  createdAt: "2026-03-14T09:30:00Z",
  sentAt: "2026-03-14T09:30:01Z",
  deliveredAt: "2026-03-14T09:30:04Z",
  bouncedAt: null,
  undeliveredAt: null,
  readAt: null,
  undeliveredCode: null,
  complainedAt: null,
  openedAt: "2026-03-14T10:12:00Z",
  clickedAt: null,
  unsubscribedAt: null,
};

/**
 * One message the Workspace sent or decided not to send, on any Channel: what asked for it, where its
 * delivery is, and why it was skipped or failed. Its `deliveryState` moves as the delivery does:
 * `pending`, then `sent`, then `delivered`, `bounced` or `undelivered`.
 */
@example(ExampleMessage)
@resource("messages")
@segment("messages")
model MessageResource {
  /** Unique identifier */
  @key("messageId")
  id: EntityId;

  /** What asked for the message */
  kind: MessageKind;

  /** The delivery channel */
  channel: string;

  /** The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased */
  contactId: EntityId | null;

  /** Where the message is in its delivery */
  deliveryState: MessageDeliveryState;

  /** The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message */
  destination: string | null;

  /** The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased */
  @untrusted
  subject: string | null;

  /** The Broadcast that sent the message; null on every other kind */
  broadcastId: EntityId | null;

  /** The Automation that sent the message; null on every other kind */
  automationId: EntityId | null;

  /** The Template the send referenced */
  templateId: EntityId | null;

  /** Why a `skipped` message was skipped; null on every other delivery state */
  skippedReason: SkippedReason | null;

  /** What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state */
  @untrusted
  failure: string | null;

  /** True when a Test inbox took the message: it was captured and reached nobody */
  captured: boolean;

  /** Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person */
  tracked: boolean;

  /** When the send was claimed, before the provider was called */
  createdAt: Timestamp;

  /** When the provider accepted the message */
  sentAt: Timestamp | null;

  /** When the provider first reported the message delivered */
  deliveredAt: Timestamp | null;

  /** When the provider first reported the message bounced */
  bouncedAt: Timestamp | null;

  /** When the provider reported the message undelivered (SMS, WhatsApp) */
  undeliveredAt: Timestamp | null;

  /** When the person read the message (WhatsApp); it is no open */
  readAt: Timestamp | null;

  /** The provider's error code of the undelivered report; null when it gave none */
  undeliveredCode: string | null;

  /** When the provider first reported a spam complaint about the message */
  complainedAt: Timestamp | null;

  /** When the person first opened the message; an open made by software is not one */
  openedAt: Timestamp | null;

  /** When the person first clicked a link of the message; a click made by software is not one */
  clickedAt: Timestamp | null;

  /** When the person first opted out by a link in the message */
  unsubscribedAt: Timestamp | null;
}

/** A page of Messages, newest first, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[ExampleMessage], totalItems: 1, totalPages: 1 })
model MessagePage is NumberedPage<MessageResource>;

/** The filters of the Messages list; every one is optional and they combine with AND */
model MessagesListFilter {
  /** Only the messages of this Broadcast */
  @query broadcastId?: EntityId;

  /** Only the messages of this Automation */
  @query automationId?: EntityId;

  /** Only the messages this asked for */
  @query kind?: MessageKind;

  /** Only the messages in this delivery state now */
  @query deliveryState?: MessageDeliveryState;

  /** Only the messages whose send was decided at or after this time (`createdAt`) */
  @query createdAfter?: Timestamp;

  /** Only the messages whose send was decided strictly before this time (`createdAt`) */
  @query createdBefore?: Timestamp;
}

/** Messages: what the Workspace sent, or decided not to send, on any Channel. Reading needs the `messages:read` scope. */
@tag("Messages")
interface Messages {
  /**
   * List the Workspace's messages of every kind and Channel, newest first: what was sent, and what was
   * skipped or failed and why. No filter takes an address: find the Contact with
   * `POST /contacts/lookups`, then list its messages.
   */
  @summary("List Messages")
  @listsResource(MessageResource)
  @list
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.messagesRead])
  list(
    ...ResourceCollectionParameters<MessageResource>,
    ...NumberedQuery,
    ...MessagesListFilter,
  ): RateLimited<MessagePage> | ApiProblem;

  /** Read one Message with its current delivery state. A Message of another Workspace answers 404. */
  @summary("Read a Message")
  @readsResource(MessageResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.messagesRead])
  get(...ResourceParameters<MessageResource>):
    | RateLimited<MessageResource>
    | ApiProblem;

  /**
   * List the messages of a Contact, newest first: what was sent, and what was skipped or failed and
   * why. A message exists once a send was decided for the Contact. One missing here was never
   * decided: the Contact was not in the Broadcast's audience, or the send still waits.
   */
  @summary("List a Contact's Messages")
  @action("messages")
  @autoRoute
  @list
  @get
  @requiresScopes(#[ApiTokenScope.messagesRead])
  listForContact(...ResourceParameters<ContactResource>, ...NumberedQuery):
    | RateLimited<MessagePage>
    | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Where a Message is in its delivery. Open: a client accepts a value it does not know. */
enum MessageDeliveryState {
  /** Claimed, the provider has not answered yet */
  pending,

  /** The provider accepted the message; no report of its delivery has come */
  sent,

  /** The provider reported the message delivered */
  delivered,

  /** The provider reported the message bounced */
  bounced,

  /** Not sent, for good: `skippedReason` says why */
  skipped,

  /** Failed for good: `failure` says with what */
  failed,

  /** The message was handed to the provider and the provider's answer never came (a timeout, a broken connection, a lost worker), so it may or may not have gone out. Final: the app never sends it again, and it counts against every send limit as a sent message does. A client may send it again with a new `Idempotency-Key`. */
  unconfirmed,
}

/**
 * One email the Workspace sent or tried to send: the record of a transactional send, which
 * `POST /emails` answers and `GET /messages/{id}` reads again. Its `deliveryState` moves as the delivery
 * does: `pending`, then `sent`, then `delivered` or `bounced`.
 */
@example(#{
  id: "8101",
  channel: "email",
  deliveryState: MessageDeliveryState.delivered,
  destination: "ann@example.com",
  templateId: "7001",
  skippedReason: null,
  failure: null,
  createdAt: "2026-03-14T09:30:00Z",
  sentAt: "2026-03-14T09:30:01Z",
  deliveredAt: "2026-03-14T09:30:04Z",
  bouncedAt: null,
})
@resource("messages")
@segment("messages")
model MessageResource {
  /** Unique identifier */
  @key
  id: EntityId;

  /** The delivery channel */
  channel: string;

  /** Where the message is in its delivery */
  deliveryState: MessageDeliveryState;

  /** The normalized destination address; null once an Erasure anonymized the message */
  destination: string | null;

  /** The Template the send referenced */
  templateId: EntityId | null;

  /** Why a `skipped` message was skipped; null on every other delivery state */
  skippedReason: SkippedReason | null;

  /** What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state */
  failure: string | null;

  /** When the send was claimed, before the provider was called */
  createdAt: Timestamp;

  /** When the provider accepted the message */
  sentAt: Timestamp | null;

  /** When the provider first reported the message delivered */
  deliveredAt: Timestamp | null;

  /** When the provider first reported the message bounced */
  bouncedAt: Timestamp | null;
}

/** Messages: the email the Workspace sent through `POST /emails`. Reading needs the `messages:read` scope. */
@tag("Messages")
interface Messages {
  /** Read one Message with its current delivery state. A Message of another Workspace answers 404. */
  @readsResource(MessageResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.messagesRead])
  get(...ResourceParameters<MessageResource>):
    | RateLimited<MessageResource>
    | ApiProblem;
}

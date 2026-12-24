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
}

/**
 * One email the Workspace sent or tried to send: the record of a transactional send, which
 * `POST /emails` answers and `GET /messages/{messageId}` reads again. Its `deliveryState` moves as the delivery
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
  @key("messageId")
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
  @summary("Read a Message")
  @readsResource(MessageResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.messagesRead])
  get(...ResourceParameters<MessageResource>):
    | RateLimited<MessageResource>
    | ApiProblem;
}

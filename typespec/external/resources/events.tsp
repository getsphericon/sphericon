using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Event payload */
model EventInput {
  /** Canonical subject identifier */
  subjectId: string;

  /** Customer Event action. System events and Instance activity actions are reserved. */
  @untrusted
  action: string;

  /** Email address associated with the event */
  email?: EmailAddress | null;

  /** Phone number associated with the event */
  phone?: string | null;

  /** Event properties */
  @untrusted
  properties?: JsonObject | null;

  /** Event occurrence timestamp */
  occurredAt?: Timestamp | null;

  /**
   * Generate one ID per Event and reuse it on retries to this intake in the same Workspace.
   * A repeat of an Order Completed also matches by order_id, and an Order Refunded with a
   * refund_id matches by order_id and refund_id, even without a clientEventId. A repeated
   * financial identity must agree on the Order, action, amount, currency and any refund_id.
   * An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.
   * Conflicting financial input is refused. Other Events without an ID are recorded individually.
   */
  @minLength(1)
  @maxLength(255)
  clientEventId?: string | null;
}

/** Request body for recording events */
model RecordEventsInput {
  /** Events to record */
  events: EventInput[];
}

/** Request body for recording events one by one with per-item results */
model RecordEventsBatchInput {
  /**
   * Load history: the events are only recorded, so segments see them but no Automation
   * enrolls on them and no webhook endpoint receives them. Use it to bring the events of
   * an earlier system into a new setup. Defaults to false.
   */
  backfill?: boolean;

  /** Events to record, at most 1000 */
  @minItems(1)
  @maxItems(1000)
  events: EventInput[];
}

/** Outcome of one item of an events batch */
enum EventBatchStatus {
  accepted,
  failed,
}

/** Per-item result of an events batch, in request order */
model EventBatchItemResult {
  /** Zero-based position of the item in the request */
  index: int32;

  /** accepted when published; failed when the item was rejected */
  status: EventBatchStatus;

  /** Why the item failed; absent when accepted */
  error?: string;
}

/** Per-item results of an events batch */
model RecordEventsBatchResult {
  /** One result per request item, in request order */
  results: EventBatchItemResult[];
}

/** Distinct event action */
model EventActionResource {
  /** Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own */
  @untrusted
  action: string;
}

@route("/events")
@tag("Events")
namespace Events {
  /** Record events in batch */
  @post
  @requiresScopes(#[ApiTokenScope.eventsWrite])
  @effect(Effect.create)
  op create(@body body: RecordEventsInput): NoContentResponse | Problem;
}

// Aligned with the site API's `/events/actions` naming.
@route("/events/actions")
@tag("Events")
namespace EventActions {
  /** List unique event actions */
  @get
  @requiresScopes(#[ApiTokenScope.eventsRead])
  op list(...PageQuery): Page<EventActionResource> | Problem;
}

@route("/events/batch")
@tag("Events")
namespace EventsBatch {
  /** Record up to 1000 events; a failing item does not affect the others */
  @post
  @requiresScopes(#[ApiTokenScope.eventsWrite])
  @effect(Effect.create)
  op submit(@body body: RecordEventsBatchInput):
    | RecordEventsBatchResult
    | Problem;
}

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

  /**
   * Event properties. Supply both `order_system` and `order_store` as stable external text
   * identifiers on order events when the Workspace receives orders from several stores.
   * Forwarded copies of the same order must use the same identifiers. The Workspace's
   * authoritative feed, when set for that origin, determines which copies are recorded.
   */
  @untrusted
  properties?: JsonObject | null;

  /** Event occurrence timestamp */
  occurredAt?: Timestamp | null;

  /**
   * Generate one ID per Event and reuse it on retries to this intake in the same Workspace.
   * A repeat of an Order Completed also matches by originating system, store and order_id. An Order Refunded with a
   * refund_id also matches that refund within its order, even without a clientEventId. A repeated
   * financial identity must agree on the Order, action, amount, currency, any refund_id and,
   * when both send a products list, the products (a repeat without products agrees with any).
   * An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.
   * Conflicting financial input is refused. Other Events without an ID are recorded individually.
   */
  clientEventId?: ClientEventId | null;
}

/** Request body for recording events */
@example(#{
  events: #[
    #{
      subjectId: "user-42",
      action: "order.completed",
      email: "ann@example.com",
      properties: #{ order_id: "1001", total: 4900 },
      occurredAt: "2026-03-14T09:30:00Z",
      clientEventId: "order-1001-completed",
    }
  ],
})
model RecordEventsInput {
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

/** Outcome of one Event of a request */
enum EventResultStatus {
  accepted,
  failed,
}

/** What became of one Event of the request, in request order */
model EventResult {
  /** Zero-based position of the Event in the request */
  index: int32;

  /** `accepted` when the Event was published; `failed` when it was refused */
  status: EventResultStatus;

  /** Why a `failed` Event was refused, shaped like the problem the Event alone would have been
   * answered with: its `code`, `status`, `detail` and `errors`, whose pointers are into the
   * request (`/events/1/action`). Null when accepted */
  error: ProblemDetails | null;
}

/** What became of every Event of the request */
@example(#{
  results: #[#{ index: 0, status: EventResultStatus.accepted, error: null }],
})
model RecordEventsResult {
  /** One result per Event, in request order */
  results: EventResult[];
}

/** Distinct event action */
model EventActionResource {
  /** Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own */
  @untrusted
  action: string;
}

// An ingestion path: the events a customer's system records, with no id of its own. The routes of its operations extend it.
@route("/events")
@tag("Events")
namespace Events {
  /**
   * Record one Event or many, at most 1000. The answer is `200` with a result per Event, in
   * request order: a failing Event does not affect the others, and each failed one carries its
   * error shaped like a problem. A request that is refused as a whole (a body that is not valid,
   * more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.
   *
   * The Events are written as the HTTP API Data source. A Contact an Event creates is a claim
   * without consent: it is not a confirmation of a subscription. The consent a customer collected
   * is recorded only through `POST /confirmations`.
   */
  @post
  @requiresScopes(#[ApiTokenScope.eventsWrite])
  @effect(Effect.create)
  op create(...IdempotencyKeyHeader, @body body: RecordEventsInput):
    | RateLimited<RecordEventsResult>
    | ApiProblem;
}

/** A page of the Workspace's unique event actions, in alphabetical order, not newest first: an action is a name, not a row. It counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[#{ action: "order.completed" }], nextCursor: null })
model EventActionList is CursorPage<EventActionResource>;

// Aligned with the site API's `/events/actions` naming.
@route("/events/actions")
@tag("Events")
namespace EventActions {
  /** List unique event actions */
  @list
  @get
  @requiresScopes(#[ApiTokenScope.eventsRead])
  op list(...CursorQuery): RateLimited<EventActionList> | ApiProblem;
}

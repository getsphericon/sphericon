using TypeSpec.Http;

namespace Sphericon;

model CollectEventInput {
  @minLength(1)
  @maxLength(255)
  visitorId: string;

  /** The customer's own action; one in the namespace of a System event (`SystemEventAction`) is
   * refused */
  @minLength(1)
  @maxLength(255)
  action: string;

  /**
   * Generate one ID per Event and reuse it on retries to this intake in the same Workspace.
   * A repeat of an Order Completed also matches by order_id, and an Order Refunded with a
   * refund_id matches by order_id and refund_id, even without a clientEventId. A repeated
   * financial identity must agree on the Order, action, amount, currency, any refund_id and,
   * when both send a products list, the products (a repeat without products agrees with any).
   * An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.
   * Conflicting financial input is refused. Other Events without an ID are recorded individually.
   */
  clientEventId?: ClientEventId | null;

  properties?: JsonObject | null;
  occurredAt?: Timestamp | null;
}

model CollectEventsInput {
  @maxItems(100)
  events: CollectEventInput[];
}

// An ingestion path: the tracker and the Telegram bot post to a fixed URL, with no resource id.  The routes of its operations extend it.
@route("/events")
@tag("Collect")
namespace CollectEvents {
  @post
  op create(@body body: CollectEventsInput): NoContentResponse | Problem;
}

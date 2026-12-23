using TypeSpec.Http;

namespace Sphericon;

model CollectEventInput {
  @minLength(1)
  @maxLength(255)
  visitorId: string;

  /** The customer's own action; one in the namespace of a System event is
   * refused. An order event (`Order Completed` and the rest) is an ordinary Event here: the
   * collect key is public, so Orders and revenue are read only from what the shop's server
   * reports over the external API or an Event source */
  @minLength(1)
  @maxLength(255)
  action: string;

  /** Generate one ID per Event and reuse it on retries to this intake in the same Workspace: a
   * repeat is not recorded again. Events without an ID are recorded individually */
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

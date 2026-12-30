using TypeSpec.Http;

namespace Sphericon;

model CollectEventInput {
  @minLength(1)
  @maxLength(255)
  visitorId: string;

  /** The customer's own action, 1 to 255 characters; one in the namespace of a System event is
   * refused, except `visit.started`, which the tracker sends by itself. A visit that goes on (the
   * same Visitor's last one started less than 30 minutes before, from the same site and with the
   * same campaign) is accepted and not recorded again. An order event (`Order Completed` and the rest) is an ordinary Event here: the
   * collect key is public, so Orders and revenue are read only from what the shop's server
   * reports over the external API, an Event source or a Connection */
  @untrusted
  action: string;

  /** Generate one ID per Event and reuse it whenever the Event is sent again: a repeat in the same
   * Workspace is accepted and not recorded again */
  clientEventId: ClientEventId;

  /** Any JSON object, kept as sent. Of a `visit.started` only `url` (the entry page) and `referrer`
   * are read: each is kept without its query, its fragment and its credentials, and of the entry
   * page's query the `utm_*` parameters and the click IDs (`gclid`, `gbraid`, `wbraid`, `msclkid`,
   * `fbclid`, `ttclid`) are kept as properties of their own */
  @untrusted
  properties?: JsonObject | null;

  /** When the Event happened, by the client's clock. The server reads it as an age against
   * `sentAt`; left out, or later than `sentAt`, the Event happened when it was received */
  occurredAt?: Timestamp | null;
}

/** The code that sent a request, so that an Instance can tell an old caller from a new one */
model CollectLibrary {
  @minLength(1)
  @maxLength(64)
  name: string;

  @minLength(1)
  @maxLength(32)
  version: string;
}

/** What is true of every Event of a batch */
model CollectEventsContext {
  library?: CollectLibrary | null;
}

model CollectEventsInput {
  /** The client's clock as this request is sent, set again on every attempt. An Event is recorded at
   * the server's time of receipt less its age, `sentAt` less `occurredAt`, so a clock that is wrong
   * moves no Event and none is in the future */
  sentAt: Timestamp;

  context?: CollectEventsContext | null;

  @maxItems(100)
  events: CollectEventInput[];
}

/** Outcome of one Event of a batch */
enum CollectEventStatus {
  accepted,
  failed,
}

/** What became of one Event of the batch */
model CollectEventResult {
  /** Zero-based position of the Event in the request */
  index: int32;

  /** `accepted` when the Event is recorded or repeats a recorded one; `failed` when it is refused
   * for good, and sending it again is refused again */
  status: CollectEventStatus;

  /** Why a `failed` Event was refused, shaped like the problem the Event alone would have been
   * answered with; its pointers are into the request (`/events/1/action`). Null when accepted */
  error: ProblemDetails | null;
}

/** What became of every Event of the batch */
model CollectEventsResult {
  /** One result per Event, in request order */
  results: CollectEventResult[];
}

// An ingestion path: the tracker and the Telegram bot post to a fixed URL, with no resource id.  The routes of its operations extend it.
@route("/events")
@tag("Collect")
namespace CollectEvents {
  /** Records up to 100 Events. The answer is `200` with a result per Event, in request order: an
   * Event that is refused (its action, or its size) does not affect the others. A request refused as
   * a whole records nothing: `400` for a body that is not of this shape or holds a NUL character
   * anywhere, `413` for one over the batch's size. On `429` and `5xx` send the same Events again
   * with the same `clientEventId`s, after the `Retry-After` when there is one: what was recorded
   * before the failure is not recorded twice. */
  @post
  op create(@body body: CollectEventsInput): CollectEventsResult | Problem;
}

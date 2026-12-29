using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

const ExampleEvent: EventResource = #{
  id: "9001",
  action: "order.completed",
  channel: null,
  contactId: "1001",
  broadcastId: null,
  automationId: null,
  machine: false,
  subjectId: "user-42",
  email: "ann@example.com",
  phone: null,
  properties: #{ order_id: "1001", total: 4900 },
  occurredAt: "2026-03-14T09:30:00Z",
  createdAt: "2026-03-14T09:30:01Z",
};

/** One Event of the Event log: what happened, to whom and when. What happened never changes. An anonymous Event is linked to its Contact once the person is identified, and an Erasure of the Contact deletes the Event or, for most System events, keeps it without the Contact, the addresses, the references and the personal properties. A Connection records a store's order as the order Events too: `Order Completed`, `Order Updated` for a change of the purchase, `Order Refunded` for each refund and `Order Cancelled`. */
@example(ExampleEvent)
@resource("events")
@segment("events")
model EventResource {
  /** Unique identifier */
  @key("eventId")
  id: EntityId;

  /** Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own */
  @untrusted
  action: string;

  /** The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared */
  channel: ChannelStateChannel | null;

  /** The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased */
  contactId: EntityId | null;

  /** The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased */
  broadcastId: EntityId | null;

  /** The Automation the Event is about: an Enrollment's, or the one whose message it is about; null on every other Event, and once the Contact is erased */
  automationId: EntityId | null;

  /** Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event */
  machine: boolean;

  /** The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased */
  @untrusted
  subjectId: string;

  /** The email address the Event arrived with; null when it had none, and once the Contact is erased */
  email: string | null;

  /** The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased */
  @untrusted
  phone: string | null;

  /** The Event's properties; null when it has none. A number of more than 15 digits is rounded */
  @untrusted
  properties: JsonObject | null;

  /** When the Event happened: the time the source gave, or when it was published if it gave none */
  occurredAt: Timestamp;

  /** When the Event was recorded */
  createdAt: Timestamp;
}

/** An Event in the list; its get answers the properties and the addresses */
@example(ExampleEventSummary)
model EventSummary is OmitProperties<
  EventResource,
  "subjectId" | "email" | "phone" | "properties"
>;

const ExampleEventSummary: EventSummary = #{
  id: "9001",
  action: "order.completed",
  channel: null,
  contactId: "1001",
  broadcastId: null,
  automationId: null,
  machine: false,
  occurredAt: "2026-03-14T09:30:00Z",
  createdAt: "2026-03-14T09:30:01Z",
};

/** A page of the Workspace's Events, the newest first by `occurredAt`, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[ExampleEventSummary], totalItems: 1, totalPages: 1 })
model EventPage is NumberedPage<EventSummary>;

/** The filters of the Events list */
model EventsListFilter {
  /** Only the Events of this action */
  @query action?: string;

  /** Only the Events linked to this Contact */
  @query contactId?: EntityId;

  /** Only the Events about a message of this Broadcast */
  @query broadcastId?: EntityId;

  /** Only the Events about this Automation: its Enrollments and its messages */
  @query automationId?: EntityId;

  /** true lists the opens and clicks made by software too; the default leaves them out */
  @query includeMachine?: boolean;

  /**
   * Only the Events that happened at or after this time (`occurredAt`, not when they were recorded):
   * an Event loaded as history is found at the time it happened. To follow new Events, use Webhook
   * endpoints rather than this filter; history is not delivered to them.
   */
  @query occurredAfter?: Timestamp;

  /**
   * Only the Events that happened strictly before this time (`occurredAt`, not when they were
   * recorded): an Event loaded as history is found at the time it happened. To follow new Events, use
   * Webhook endpoints rather than this filter; history is not delivered to them.
   */
  @query occurredBefore?: Timestamp;
}

/** Event payload */
model EventInput {
  /** Your own id of the person. An Event names its Contact by `subjectId`, `email` or `phone`, at
   * least one of them; with several, the first that names a Contact wins, in that order */
  subjectId?: string | null;

  /** Customer Event action. System events and Instance activity actions are reserved. */
  @untrusted
  action: string;

  /** Email address of the person */
  email?: EmailAddress | null;

  /** Phone number of the person, in the international form: `+14155550100` */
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
   * refund_id also matches that refund within its order, even without a clientEventId. An order is cancelled
   * once: a further Order Cancelled of it is a repeat, whatever its time. A repeated
   * financial identity must agree on the Order, action, amount, currency, any refund_id and,
   * when both send a products list, the products (a repeat without products agrees with any).
   * An explicit occurredAt must match the accepted time: a repeated Order Completed with another
   * occurredAt is a conflict, not a duplicate. Omitting it on a retry reuses that time.
   * Conflicting financial input is refused, naming what differs. Other live Events without an ID are recorded individually. A backfilled Event (`backfill: true`) must have one.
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
   * an earlier system into a new setup. Each backfilled Event needs a `clientEventId`, which
   * makes a repeated load record nothing twice. Send batches of history one after another, each
   * when the last one is answered: by default one runs at a time in a Workspace. Defaults to false.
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

/**
 * A trait of an accepted Event worth the importer's attention. `contact_not_found`: the Event was
 * recorded without a Contact, because its keys name none, and it is not linked to one later. Only a
 * backfilled Event can have it: a live one creates the Contact.
 */
enum EventWarning {
  contact_not_found,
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

  /** Traits of the Event worth a look; absent when there are none or the Event failed */
  warnings?: EventWarning[];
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

/** The Event log of the Workspace: what its customers' systems recorded and what Sphericon did. Reading needs the `events:read` scope, recording `events:write`. */
@tag("Events")
interface Events {
  /**
   * List the Workspace's Events, the newest first by `occurredAt` (and by id among those of one moment): a customer's own and the System events,
   * such as a message opened or a Contact created. A row says what happened, to which Contact and
   * when; read the Event for its properties.
   */
  @summary("List Events")
  @list
  @listsResource(EventSummary)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.eventsRead])
  list(
    ...ResourceCollectionParameters<EventResource>,
    ...NumberedQuery,
    ...EventsListFilter,
  ): RateLimited<EventPage> | ApiProblem;

  /** Read one Event with its properties and the addresses it arrived with. An Event of another Workspace answers 404. */
  @summary("Read an Event")
  @readsResource(EventResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.eventsRead])
  get(...ResourceParameters<EventResource>):
    | RateLimited<EventResource>
    | ApiProblem;

  /**
   * Record one Event or many, at most 1000. The answer is `200` with a result per Event, in
   * request order: a failing Event does not affect the others, and each failed one carries its
   * error shaped like a problem. A request that is refused as a whole (a body that is not valid,
   * more than 1000 Events) is a `400` problem. With `backfill: true` the Events are history.
   *
   * An Event names its person by `subjectId`, `email` or `phone`. It attaches to the Contact that
   * holds one of them and changes nothing on it. A live Event of a person the Workspace does not
   * know creates the Contact with the keys the Event carries; it fails when its only key is an email
   * address at a domain that cannot receive mail or a phone that is no international number. Events with `backfill: true` create no
   * Contact: those of an unknown person are recorded without one and are not linked later, so load
   * the Contacts first, through `POST /contacts/batch`. Such an Event is `accepted` with the warning
   * `contact_not_found`.
   *
   * A repeat of an accepted order fact (see `clientEventId`) that agrees with it records nothing. One
   * that differs is refused, and the `detail` names what differs: a repeated `Order Completed` with
   * another `occurredAt` is a conflict, not a duplicate. A new `Order Updated` corrects the purchase
   * amount and the lines of an Order. It does not change its currency, the time of an accepted fact,
   * an accepted refund or a cancellation.
   *
   * By default a Workspace runs one batch with `backfill: true` at a time, of this operation and of
   * `POST /contacts/batch` together. A second one is answered `429` with the code
   * `backfill_in_progress` and `Retry-After`, and nothing of it is recorded: send batches of history
   * one after another.
   *
   * The time of a request is limited, so the answer may come before every Event is done: an Event left
   * is `failed` with the code `not_processed`, and the response has `Retry-After`. Send those Events
   * again. A request you gave up on may still have been recorded, so send it again in full, with the
   * same `clientEventId`s.
   *
   * The Events are written as the HTTP API Data source. A Contact an Event creates is a claim
   * without consent: it is not a confirmation of a subscription, and it gets no marketing email
   * until a consent is recorded. Record the consent you collected through `POST /confirmations`, or
   * with the Contact in `POST /contacts/batch`.
   */
  @summary("Record Events")
  @createsResource(EventResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.eventsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<EventResource>,
    @body body: RecordEventsInput,
  ): RateLimited<RecordEventsResult> | ApiProblem;
}

/** The Workspace's unique event actions, in alphabetical order, not newest first: an action is a name, not a row. A bounded set: every action is in one response, with no cursor and no total (ADR 0342). */
@example(#{ items: #[#{ action: "order.completed" }] })
model EventActionList is BoundedList<EventActionResource>;

@tag("Events")
interface EventActions {
  /** List unique event actions */
  @summary("List Event actions")
  @collectionAction(EventResource, "actions")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.eventsRead])
  list(...ResourceCollectionParameters<EventResource>):
    | RateLimited<EventActionList>
    | ApiProblem;
}

/** What a property of an Event held, in the words of the tests a Condition or an Event filter has for it */
enum EventPropertyType {
  /** A `text` test reads it */
  text,

  /** A `number` test reads it */
  number,

  /** A `boolean` test reads it */
  boolean,

  /** A `list` test reads it */
  list,

  /** No test reads inside an object */
  object,

  /** An explicit null, which the `notSet` operator of a `presence` test finds */
  null,
}

/** A top-level property seen on the recent Events of an action */
model EventPropertyResource {
  /** The property's key */
  @untrusted
  key: string;

  /** Every type its values had, the most frequent first. A test of another type never holds */
  types: EventPropertyType[];

  /** How many of the sampled Events have the property */
  events: int32;

  /** Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order's number */
  @untrusted
  examples: (string | float64 | boolean)[];
}

/** The properties of an Event action, the most frequent first. A hint drawn from its last Events, never a schema: an Event may carry others */
@example(#{
  sampledEvents: 50,
  items: #[
    #{
      key: "total",
      types: #[EventPropertyType.number],
      events: 50,
      examples: #[4900],
    },
    #{
      key: "status",
      types: #[EventPropertyType.text],
      events: 48,
      examples: #["paid", "refunded"],
    },
    #{
      key: "products",
      types: #[EventPropertyType.list],
      events: 48,
      examples: #[],
    }
  ],
})
model EventPropertyList {
  /** How many Events were read: the action's last 50 by when they happened, or all of them when it has fewer. 0 when the action was never recorded */
  sampledEvents: int32;

  ...BoundedList<EventPropertyResource>;
}

@tag("Events")
interface EventProperties {
  /**
   * List the properties the last Events of an action carried, with their types and common values.
   * Read it before writing a Condition or an Event filter over a property: a test of the wrong
   * type, or of a value written differently, never holds. A filter of a System event takes only the
   * keys the contract names for its action, and is refused over any other.
   */
  @summary("List the properties of an Event action")
  @collectionAction(EventResource, "properties")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.eventsRead])
  list(
    ...ResourceCollectionParameters<EventResource>,

    /** The Event action whose last Events are read */
    @query action: string,
  ): RateLimited<EventPropertyList> | ApiProblem;
}

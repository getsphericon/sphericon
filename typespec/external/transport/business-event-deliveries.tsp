// The Business event delivery models /api shows (ADR 0344).

using TypeSpec.Rest;

namespace Sphericon;

/** Outcome of one verified Business event delivery. */
enum BusinessEventDeliveryOutcome {
  ignored,
  pending,
  applied,
  conflict,
  invalid,
  failed,

  /** A delivery dropped without applying it: a failed one by a Member, a waiting or failed one by the deletion of its Connection. */
  discarded,
}

/** What the claim of a person was written without: a core attribute whose trait was no valid value of it, or a phone that cannot be read */
enum BusinessOperationLeftOut {
  phone,
  avatar,
  birthday,
  city,
  country,
  firstName,
  lastName,
  locale,
  timeZone,
}

enum BusinessOperationKind {
  identify,
  track,
  order,
  other,
}

enum BusinessOperationOutcome {
  pending,
  accepted,
  ignored,
  refused,
  conflict,
  failed,
  discarded,
}

/** Safe diagnostic for one operation, in the order received. */
model BusinessOperation {
  kind: BusinessOperationKind;
  outcome: BusinessOperationOutcome;

  /** A safe reason code for an ignored operation. */
  reason?: string;

  /** When the current object properties were read. Absent for stored occurrence facts. */
  propertiesAsOf?: Timestamp;

  /** The names of what the claim of a person left out, never their values; only an accepted operation that left something out has them. */
  leftOut?: BusinessOperationLeftOut[];
}

const ExampleBusinessEventDelivery: BusinessEventDeliveryResource = #{
  id: "sod_01HZXC1D2E3F4G5H6J7K8M9N0P",
  kind: "order.paid",
  outcome: BusinessEventDeliveryOutcome.applied,
  receivedAt: "2026-03-14T09:30:00Z",
};

/** Safe processing details for a verified Business event delivery. */
@example(ExampleBusinessEventDelivery)
@resource("business-event-deliveries")
@segment("business-event-deliveries")
model BusinessEventDeliveryResource {
  /** Unique identifier */
  @key("businessEventDeliveryId")
  id: EntityId;

  kind: string;
  outcome: BusinessEventDeliveryOutcome;
  operations?: BusinessOperation[];
  receivedAt: Timestamp;

  /** When a Member acknowledged this Conflict or the deletion of its Connection settled it; only a conflicting delivery has it. */
  acknowledgedAt?: Timestamp;

  /** The User id of the Member who acknowledged this Conflict; absent once that User is erased. */
  acknowledgedBy?: EntityId;
}

/** A page of a Connection's Business event deliveries, newest first, with the exact totals (ADR 0342) */
@example(#{
  items: #[ExampleBusinessEventDelivery],
  totalItems: 1,
  totalPages: 1,
})
model BusinessEventDeliveryPage is NumberedPage<BusinessEventDeliveryResource>;

import "../transport/rates.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;

using TypeSpec.Rest.Resource;

namespace Sphericon;

const ExampleCustomField: CustomFieldResource = #{
  id: "7301",
  key: "plan",
  name: "Plan",
  type: CustomFieldType.string,
  conditionTests: #{
    text: #[
      TextOperator.eq,
      TextOperator.neq,
      TextOperator.contains,
      TextOperator.beginsWith
    ],
    number: #[],
    moment: #[],
    withinLast: false,
    presence: #[PresenceOperator.set, PresenceOperator.notSet],
  },
  revision: 1,
  createdAt: "2026-03-01T10:00:00Z",
  updatedAt: "2026-03-01T10:00:00Z",
};

/** Custom field definition: a typed, named Contact attribute (ADR 0006) */
@example(ExampleCustomField)
@resource("custom-fields")
@segment("custom-fields")
model CustomFieldResource {
  /** Unique identifier */
  @key("customFieldId")
  id: EntityId;

  /** Machine key, how values are addressed in custom fields and segment conditions */
  @untrusted
  key: string;

  /** Display name */
  @untrusted
  name: string;

  /** Value type: inferred from the first value, changed by an owner or admin */
  type: CustomFieldType;

  /** The tests a Condition takes on this field, by its type, each with its operators */
  conditionTests: CustomFieldConditionTests;

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/**
 * Complaint and bounce rates of one Sending domain over a trailing window (ADR 0011).
 * Complaint rate is complaints / deliveries, both to the mailbox providers that report complaints
 * (Outlook.com and the Yahoo family, ADR 0185), undefined while those deliveries are under the
 * volume floor; bounce rate is hard bounces / sent; sender rejection rate is sender rejections / sent.
 */
model SendingDomainRatesResource {
  /** Sending domain id */
  sendingDomainId: EntityId;

  /** The domain the rates are for */
  domain: string;

  /** Trailing window the rates cover, in days */
  windowDays: int32;

  /** Complaints over deliveries, both to the mailbox providers that report complaints; the rate
   * is null while those deliveries are under the Instance's floor of reporting deliveries */
  complaintRate: RateTriple;

  /** The share of the window's deliveries the Complaint rate counts: its deliveries over every
   * delivery; the rate is null when nothing was delivered */
  complaintCoverage: RateTriple;

  /** Hard bounces over sent */
  bounceRate: RateTriple;

  /** Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving side
   * refused because of the sender or the message, not the address. They are in no bounce rate. The
   * rate is null only when nothing was sent. */
  senderRejectionRate: RateTriple;
}

/** A page of the Workspace's Custom fields, ascending by id, with the exact totals of the catalogue (ADR 0342) */
@example(#{ items: #[ExampleCustomField], totalItems: 1, totalPages: 1 })
model CustomFieldPage is NumberedPage<CustomFieldResource>;

/** The Sending domains' rates: one row per Sending domain, every row in one response (ADR 0222). */
@example(#{
  items: #[
    #{
      sendingDomainId: "6001",
      domain: "mail.example.com",
      windowDays: 7,
      complaintRate: #{ numerator: 1, denominator: 2000, rate: 0.0005 },
      complaintCoverage: #{ numerator: 2000, denominator: 5000, rate: 0.4 },
      bounceRate: #{ numerator: 10, denominator: 5000, rate: 0.002 },
      senderRejectionRate: #{ numerator: 5, denominator: 5000, rate: 0.001 },
    }
  ],
})
model SendingDomainRatesList is BoundedList<SendingDomainRatesResource>;

@tag("Custom fields")
namespace CustomFields {
  /** List the workspace's custom field definitions, ascending by id, a page at a time */
  @summary("List Custom fields")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.customFieldsRead])
  @listsResource(CustomFieldResource)
  @autoRoute
  op list(
    ...ResourceCollectionParameters<CustomFieldResource>,
    ...NumberedQuery,
  ): RateLimited<CustomFieldPage> | ApiProblem;

  /** Get a custom field by ID. The answer's `ETag` is its Revision */
  @summary("Read a Custom field")
  @autoRoute
  @get
  @requiresScopes(#[ApiTokenScope.customFieldsRead])
  op get(...ResourceParameters<CustomFieldResource>):
    | ETagged<CustomFieldResource>
    | ApiProblem;

  /** Rename a custom field or change its type, by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision. Refused with 409 while a segment, a rule or a scheduled broadcast tests the field with an operator the new type does not take (`usedBy` names them). */
  @summary("Update a Custom field")
  @autoRoute
  @patch
  @requiresScopes(#[ApiTokenScope.customFieldsWrite])
  @effect(Effect.change)
  op update(
    ...ResourceParameters<CustomFieldResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateCustomFieldInput>,
  ): ETagged<CustomFieldResource> | ApiProblem;

  /** Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field's tests. Reads only. */
  @summary("Count values a new Custom field type cannot read")
  @action("unread-count")
  @autoRoute
  @get
  @requiresScopes(#[ApiTokenScope.customFieldsRead])
  op unreadCount(
    ...ResourceParameters<CustomFieldResource>,

    /** The candidate type */
    @query type: CustomFieldType,
  ): RateLimited<CustomFieldUnreadCount> | ApiProblem;
}

// A report or list computed from stored data: a noun with no id, so there is nothing to `@key`. The routes of its operations extend it.
@route("/sending-domains/rates")
@tag("Sending domains")
namespace SendingDomainRates {
  /** Complaint and bounce rates per sending domain over a trailing window */
  @summary("Read complaint and bounce rates by Sending domain")
  @get
  @requiresScopes(#[ApiTokenScope.sendingDomainsRead])
  op list(
    /** Trailing window in days (1 to 90) */
    @query
    @minValue(1)
    @maxValue(90)
    windowDays?: int32 = 7,
  ): RateLimited<SendingDomainRatesList> | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Store order deliveries: the verified Business event deliveries a store Connection received, and how each was processed (ADR 0344). Needs the integrations:write scope. */
@tag("Store order deliveries")
interface StoreOrderDeliveries {
  /** List a Connection's Store order deliveries, newest first, a page at a time, with the exact totals of this Connection's deliveries (ADR 0342). */
  @list
  @get
  // The list is nested under its Connection, while a delivery is read and retried at its own flat address.
  @route("/connections/{connectionId}/store-order-deliveries")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  list(
    /** The Connection the deliveries belong to */
    @path connectionId: EntityId,

    ...NumberedQuery,
  ): RateLimited<StoreOrderDeliveryPage> | ApiProblem;

  /** Read one Store order delivery with its operations in the order received. */
  @readsResource(StoreOrderDeliveryResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  get(...ResourceParameters<StoreOrderDeliveryResource>):
    | RateLimited<StoreOrderDeliveryResource>
    | ApiProblem;

  /** Requeue a Store order delivery that exhausted its processing retries, and answer it as it stands. A delivery that is not failed is refused with 409. */
  @post
  @action("retry")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  retry(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<StoreOrderDeliveryResource>,
  ): RateLimited<StoreOrderDeliveryResource> | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Business event deliveries: what a connected service sent through a Connection, verified, and how each was processed (ADR 0344). Needs the integrations:write scope. */
@tag("Business event deliveries")
interface BusinessEventDeliveries {
  /** List a Connection's Business event deliveries, newest first, a page at a time, with the exact totals of this Connection's deliveries (ADR 0342). */
  @summary("List a Connection's Business event deliveries")
  @list
  @get
  // The list is nested under its Connection, while a delivery is read and retried at its own flat address.
  @route("/connections/{connectionId}/business-event-deliveries")
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  list(
    /** The Connection the deliveries belong to */
    @path connectionId: EntityId,

    ...NumberedQuery,
  ): RateLimited<BusinessEventDeliveryPage> | ApiProblem;

  /** Read one Business event delivery with its operations in the order received. */
  @summary("Read a Business event delivery")
  @readsResource(BusinessEventDeliveryResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  get(...ResourceParameters<BusinessEventDeliveryResource>):
    | RateLimited<BusinessEventDeliveryResource>
    | ApiProblem;

  /** Requeue a Business event delivery that exhausted its processing retries, and answer it as it stands. A delivery that is not failed is refused with 409. Processing it can start an Automation that sends, so an Agent connection also needs the mcp:send scope. */
  @summary("Retry a Business event delivery")
  @post
  @action("retry")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  retry(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<BusinessEventDeliveryResource>,
  ): RateLimited<BusinessEventDeliveryResource> | ApiProblem;
}

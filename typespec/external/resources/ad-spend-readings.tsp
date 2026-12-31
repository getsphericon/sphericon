using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The reading of a Connection's ad spend (ADR 0427). It names campaigns, so it takes `ad_spend:read` too. Every change takes `ad_spend:write` too, since it writes
 * and may delete spend. Its Sync runs take `integrations:write`, as those of a Warehouse feed do. */
@tag("Connections")
namespace AdSpendReadings {
  /** Read whether and how the Connection's ad spend is read. */
  @summary("Read a Connection's ad spend reading")
  @segment("ad-spend-reading")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead, ApiTokenScope.adSpendRead])
  op get(...ResourceParameters<ConnectionResource>):
    | RateLimited<AdSpendReading>
    | ApiProblem;

  /** Read the Connection's ad spend from now on: the history first, then the last 30 days anew each day. Refused with `409` when the provider tells none. */
  @summary("Turn on reading ad spend")
  @action("ad-spend-reading/turn-on")
  @post
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.adSpendWrite
  ])
  @effect(Effect.change)
  op turnOn(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): RateLimited<AdSpendReading> | ApiProblem;

  /** Go on with a reading that waits for a choice, and say what becomes of the spend given in the places of `overlap`, now and in later reads. Refused with `409` when none waits, or when other places wait than `places` names: read them again. A paused reading takes the choice too. */
  @summary("Settle an overlap of ad spend")
  @action("ad-spend-reading/settle-overlap")
  @post
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.adSpendWrite
  ])
  @effect(Effect.remove)
  op settleOverlap(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
    @body body: SettleAdSpendOverlapInput,
  ): RateLimited<AdSpendReading> | ApiProblem;

  /** Read now, beside the daily read. Refused with `409` in the states `overlap` and `paused`. */
  @summary("Read ad spend now")
  @action("ad-spend-reading/read")
  @post
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.adSpendWrite
  ])
  @effect(Effect.change)
  op read(...IdempotencyKeyHeader, ...ResourceParameters<ConnectionResource>):
    | RateLimited<AdSpendReading>
    | ApiProblem;

  /** Read no more. The spend that was read stays. */
  @summary("Turn off reading ad spend")
  @action("ad-spend-reading/turn-off")
  @post
  @autoRoute
  @requiresScopes(#[
    ApiTokenScope.integrationsWrite,
    ApiTokenScope.adSpendWrite
  ])
  @effect(Effect.change)
  op turnOff(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): RateLimited<AdSpendReading> | ApiProblem;

  /** List the reads of the Connection's ad spend, newest first. A run is removed 30 days after it finished. */
  @summary("List the Sync runs of ad spend")
  @segment("ad-spend-reading/sync-runs")
  @get
  @list
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op listSyncRuns(...ResourceParameters<ConnectionResource>, ...NumberedQuery):
    | RateLimited<SyncRunPage>
    | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The Warehouse feed of a Connection: the app keeps a copy of the Workspace's data up to date in the
 * customer's own database (ADR 0417). Reading its state takes `integrations:read` and every change
 * `integrations:write`, as for the Connection itself. Its Sync runs take `integrations:write`, as those of an
 * import do, which also keeps them out of the tools an Agent connection lists by default (ADR 0016). */
@tag("Connections")
namespace WarehouseFeeds {
  /** Read the state of the Connection's Warehouse feed. */
  @summary("Read a Warehouse feed")
  @segment("warehouse-feed")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsRead])
  op get(...ResourceParameters<ConnectionResource>):
    | RateLimited<WarehouseFeed>
    | ApiProblem;

  /** Turn the Warehouse feed on and answer at once; poll the feed for its progress. The whole history goes first. The database is checked before: one that holds a table of the same name the feed did not make is refused with `409` and left as it is. A feed that was turned off loads everything once more into its own tables, without what was deleted here meanwhile. After about a month that is no longer known, and it starts over in new ones, which needs room for a second copy. */
  @summary("Turn on a Warehouse feed")
  @action("warehouse-feed/turn-on")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op turnOn(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
    @body body: TurnOnWarehouseFeedInput,
  ): RateLimited<WarehouseFeed> | ApiProblem;

  /** Change how often the tables are loaded. */
  @summary("Update a Warehouse feed")
  @segment("warehouse-feed")
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op update(
    ...ResourceParameters<ConnectionResource>,
    ...MergePatchBody<UpdateWarehouseFeedInput>,
  ): RateLimited<WarehouseFeed> | ApiProblem;

  /** Load what changed now, beside the interval, which stays as it is. A load under way is followed by another. Refused with `409` while the feed or its Connection is paused. */
  @summary("Load a Warehouse feed now")
  @action("warehouse-feed/load")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op load(...IdempotencyKeyHeader, ...ResourceParameters<ConnectionResource>):
    | RateLimited<WarehouseFeed>
    | ApiProblem;

  /** Load nothing until resumed. The call under way is carried out, and the position is kept. Pausing a paused feed changes nothing. */
  @summary("Pause a Warehouse feed")
  @action("warehouse-feed/pause")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op pause(...IdempotencyKeyHeader, ...ResourceParameters<ConnectionResource>):
    | RateLimited<WarehouseFeed>
    | ApiProblem;

  /** Go on from where the paused feed was, with nothing left out. Resuming one that runs changes nothing. Refused with `409` while its Connection is paused. */
  @summary("Resume a Warehouse feed")
  @action("warehouse-feed/resume")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op resume(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): RateLimited<WarehouseFeed> | ApiProblem;

  /** Load every table again from the start, each into a new table beside the present one, which stays readable until the new one is full and takes its place. The database needs room for both. Refused with `409` while the feed or its Connection is paused. */
  @summary("Start a Warehouse feed over")
  @action("warehouse-feed/start-over")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op startOver(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): RateLimited<WarehouseFeed> | ApiProblem;

  /** End the feed. Its tables stay in the customer's database as they are, and no Erasure reaches them any more. */
  @summary("Turn off a Warehouse feed")
  @action("warehouse-feed/turn-off")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  @effect(Effect.change)
  op turnOff(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<ConnectionResource>,
  ): RateLimited<WarehouseFeed> | ApiProblem;

  /** List the loads of one table, newest first. A run is removed 30 days after it finished. */
  @summary("List a Warehouse feed's Sync runs")
  @segment("warehouse-feed/sync-runs")
  @get
  @list
  @autoRoute
  @requiresScopes(#[ApiTokenScope.integrationsWrite])
  op listSyncRuns(
    ...ResourceParameters<ConnectionResource>,

    /** The table that was loaded. */
    @query table: WarehouseFeedTableName,

    ...NumberedQuery,
  ): RateLimited<SyncRunPage> | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Where the reading of a Connection's ad spend stands. */
enum SiteAdSpendReadingState {
  /** The history is being read for the first time. */
  history,

  /** The history is in, and the last 30 days are read anew each day. */
  following,

  /** The read waits for a choice about spend given in the places of `overlap`. */
  overlap,

  /** The Connection takes no calls, so nothing is read. */
  paused,
}

/** What becomes of ad spend given by hand, by file or through the API for the campaigns and days a Connection reads. It holds for the places of `overlap` and for every read from then on, and any other place is asked about. */
enum SiteAdSpendOverlapChoice {
  /** The given spend is deleted as the Connection's comes in, also spend given later. An entry by hand with such a day goes whole. */
  replace,

  /** Both are kept, and are added up. */
  add,
}

/** The reading of a Connection's ad spend that is turned on (ADR 0427). */
model SiteAdSpendReadingSettings {
  state: SiteAdSpendReadingState;

  /** When a period was last read whole; null before the first. */
  lastReadAt: Timestamp | null;

  /** When the next read or the next try is due; null while the reading waits or is paused. */
  nextReadAt: Timestamp | null;

  /** Why the last read failed; null once one succeeds. */
  error: SyncRunErrorCode | null;

  /** The first places that hold spend of the same campaigns and days, while the reading waits for a choice; a place met later is asked about then. */
  @maxItems(50)
  overlap: SiteAdSpendElsewhere[];
}

/** The reading of a Connection's ad spend. */
model SiteAdSpendReading {
  /** Null while it is not turned on. */
  reading: SiteAdSpendReadingSettings | null;
}

/** A place that spend was given in, as `overlap` names it. */
model SiteAdSpendPlace {
  origin: AdSpendOrigin;

  /** The ad account; null for the rows of none. */
  accountId: AdPlatformId | null;
}

model SiteSettleAdSpendOverlapInput {
  /** Every place of `overlap` that the person was shown, in any order. */
  @minItems(1)
  @maxItems(50)
  places: SiteAdSpendPlace[];

  choice: SiteAdSpendOverlapChoice;
}

@tag("Site Ad Spend")
namespace SiteAdSpendReadings {
  /** The state of the reading of the Connection's ad spend, for any Member */
  @segment("ad-spend-reading")
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<ConnectionResource>):
    | SiteAdSpendReading
    | SiteErrorResponse;

  /** Read the Connection's ad spend: the history the platform tells first, then the last 30 days anew each day. */
  @action("ad-spend-reading/turn-on")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.adSpendManage
  ])
  op turnOn(...ResourceParameters<ConnectionResource>):
    | SiteAdSpendReading
    | SiteErrorResponse;

  /** Go on with a read that waits, and say what becomes of the spend given in the places of `overlap`, now and in later reads. Refused with 409 while nothing waits, or when other places wait than `places` names. */
  @action("ad-spend-reading/settle-overlap")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.adSpendManage
  ])
  op settleOverlap(
    ...ResourceParameters<ConnectionResource>,
    @body body: SiteSettleAdSpendOverlapInput,
  ): SiteAdSpendReading | SiteErrorResponse;

  /** Read now, beside the daily read. Refused with 409 while the Connection takes no calls or the reading waits for a choice. */
  @action("ad-spend-reading/read")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.adSpendManage
  ])
  op read(...ResourceParameters<ConnectionResource>):
    | SiteAdSpendReading
    | SiteErrorResponse;

  /** Read no more. The spend that was read stays. */
  @action("ad-spend-reading/turn-off")
  @post
  @autoRoute
  @requiresPermissions(#[
    Permission.integrationsManage,
    Permission.adSpendManage
  ])
  op turnOff(...ResourceParameters<ConnectionResource>):
    | SiteAdSpendReading
    | SiteErrorResponse;

  /** List the Sync runs of the Connection's ad spend, newest first: its reads of the last 30 days, for any Member */
  @segment("ad-spend-reading/sync-runs")
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  op listSyncRuns(...ResourceParameters<ConnectionResource>, ...PageQuery):
    | Page<SyncRun>
    | SiteErrorResponse;
}

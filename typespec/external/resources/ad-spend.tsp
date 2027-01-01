using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** What an advertising platform calls an ad account or a campaign, such as `1234567890` */
@maxLength(100)
scalar AdPlatformId extends string;

/** A campaign's name at its advertising platform, trimmed */
@maxLength(400)
scalar AdCampaignName extends string;

/** How often the ads of a campaign were shown or clicked in a day */
@minValue(0)
scalar AdSpendCount extends int64;

/** Where a row of ad spend came from */
enum AdSpendOrigin {
  /** A CSV file a member loaded in the app */
  file,

  /** This API */
  api,

  /** An entry a member made by hand for a period: a row for each of its days */
  manual,

  /** A Connection that reads its ad account */
  connection,
}

/** What one advertising campaign spent on one day, as one origin gave it */
@resource("ad-spend")
@example(adSpendExample)
model AdSpendResource {
  /** Unique identifier: it stays when the row is sent again */
  @key("adSpendId")
  id: EntityId;

  /** Where the row came from. Rows of two origins stand side by side, unless a Connection replaces the others */
  origin: AdSpendOrigin;

  /** The ad account; null when the origin named none */
  accountId: string | null;

  /** The campaign's id at its platform; null when the origin gave only the name */
  campaignId: string | null;

  /** The campaign's name; null when the origin gave only the id */
  @untrusted
  campaignName: string | null;

  /** The day, in the ad account's own time zone */
  day: plainDate;

  /** The currency of `spend` */
  currency: CurrencyCode;

  /** What the campaign spent that day */
  spend: MoneyAmount;

  /** How often the ads were shown; null when unknown */
  impressions: int64 | null;

  /** How often the ads were clicked; null when unknown */
  clicks: int64 | null;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A page of the Workspace's ad spend, the latest day first, with the exact totals of the list */
@example(#{ items: #[adSpendExample], totalItems: 1, totalPages: 1 })
model AdSpendPage is NumberedPage<AdSpendResource>;

/** What one campaign spent on one day. The account, the campaign and the day name the row: sent again,
 * it replaces the one before whole */
model AdSpendInput {
  /** The ad account, when you know it. It is a part of the row's name: send it always or never */
  accountId?: AdPlatformId | null;

  /** The campaign's id at its platform, which names the campaign. Send it whenever you know it: a
   * campaign can be renamed */
  campaignId?: AdPlatformId | null;

  /** The campaign's name. Without `campaignId` it names the campaign, letter for letter: a row with an id
   * and the same name is the same campaign, and the one sent last replaces the other. A name that
   * several ids have that day is refused */
  campaignName?: AdCampaignName | null;

  /** The day, in the ad account's own time zone */
  day: plainDate;

  /** The currency of `spend` */
  currency: CurrencyCode;

  /** What the campaign spent that day, a decimal in the main unit of the currency with no more places
   * than the currency has: `12.50` for USD, `1250` for JPY. Never negative */
  spend: MoneyAmount;

  /** How often the ads were shown; unknown when omitted */
  impressions?: AdSpendCount | null;

  /** How often the ads were clicked; unknown when omitted */
  clicks?: AdSpendCount | null;
}

/** Request body for keeping ad spend in batch */
@example(#{
  rows: #[
    #{
      campaignId: "1234567890",
      campaignName: "Spring sale",
      day: plainDate.fromISO("2026-03-14"),
      currency: "USD",
      spend: "125.40",
      impressions: 5200,
      clicks: 140,
    }
  ],
})
model UpsertAdSpendInput {
  /** The rows to keep, at most 1000 */
  @minItems(1)
  @maxItems(1000)
  rows: AdSpendInput[];
}

/** Outcome of one row of an ad spend batch */
enum AdSpendBatchStatus {
  saved,
  failed,
}

/** Per-row result of an ad spend batch, in request order */
model AdSpendBatchItemResult {
  /** Zero-based position of the row in the request */
  index: int32;

  /** saved when the row is kept, new or in place of the one before; failed when it was refused */
  status: AdSpendBatchStatus;

  /** Why a `failed` row was refused, shaped like the problem the row alone would have been answered
   * with: its `code`, `status`, `detail` and `errors`, whose pointers are into the request
   * (`/rows/1/spend`). Null when the row is kept */
  error: ProblemDetails | null;
}

/** Per-row results of an ad spend batch */
@example(#{
  results: #[#{ index: 0, status: AdSpendBatchStatus.saved, error: null }],
})
model UpsertAdSpendResult {
  /** One result per request row, in request order */
  results: AdSpendBatchItemResult[];
}

/** One load of a CSV file of ad spend, which a member made in the app. A row is of the load that gave it
 * last, also when the values were the same, so a later file takes over the rows it has in common with an
 * earlier one */
@resource("ad-spend-loads")
@example(adSpendLoadExample)
model AdSpendLoadResource {
  /** Unique identifier */
  @key("adSpendLoadId")
  id: EntityId;

  /** The name of the member who loaded the file; null once they left the workspace */
  loadedBy: string | null;

  /** How many rows the file gave */
  rowCount: int32;

  /** How many rows are still of this load: what an undo deletes */
  rowsLeft: int32;

  /** How many of `rowsLeft` took the place of a row that was there before. An undo does not bring it back */
  replacedRows: int32;

  /** When the file was loaded */
  createdAt: Timestamp;
}

/** A page of the loads of ad spend, the latest first, with the exact totals of the list */
@example(#{ items: #[adSpendLoadExample], totalItems: 1, totalPages: 1 })
model AdSpendLoadPage is NumberedPage<AdSpendLoadResource>;

/** The undo of a load of ad spend */
@example(#{ confirmedRows: 1180 })
model UndoAdSpendLoadInput {
  /** The `rowsLeft` you read */
  confirmedRows: int32;
}

@tag("Ad spend")
interface AdSpend {
  /** List what advertising campaigns spent, a row for a campaign and a day, the latest day first */
  @summary("List ad spend")
  @list
  @listsResource(AdSpendResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.adSpendRead])
  list(
    ...ResourceCollectionParameters<AdSpendResource>,
    ...NumberedQuery,

    /** The first day to list */
    @query from?: plainDate,

    /** The last day to list */
    @query to?: plainDate,
  ): RateLimited<AdSpendPage> | ApiProblem;

  /** Delete one row of ad spend. A row of an entry made by hand is refused with 409: a member changes
   * the entry in the app */
  @summary("Delete a row of ad spend")
  @deletesResource(AdSpendResource)
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.adSpendWrite])
  @effect(Effect.remove)
  delete(...ResourceParameters<AdSpendResource>):
    | NoContentRateLimited
    | ApiProblem;
}

@tag("Ad spend")
interface AdSpendLoads {
  /** List the CSV files of ad spend that members loaded, the latest first */
  @summary("List the loads of ad spend")
  @list
  @listsResource(AdSpendLoadResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.adSpendRead])
  list(...ResourceCollectionParameters<AdSpendLoadResource>, ...NumberedQuery):
    | RateLimited<AdSpendLoadPage>
    | ApiProblem;

  /** Delete the rows that are still of a load, and the load. What they had replaced does not come back.
   * `409` when another number of rows is left than `confirmedRows` */
  @summary("Undo a load of ad spend")
  @action("undo")
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.adSpendWrite])
  @effect(Effect.remove)
  undo(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<AdSpendLoadResource>,
    @body body: UndoAdSpendLoadInput,
  ): NoContentRateLimited | ApiProblem;
}

// A batch of ad spend to a fixed noun, with no id of its own. The routes of its operations extend it.
@route("/ad-spend/batch")
@tag("Ad spend")
namespace AdSpendBatch {
  /**
   * Keep what advertising campaigns spent, up to 1000 rows of a campaign and a day. A row sent
   * again replaces the one before: send the last days again when the platform corrects them, and `0`
   * for a day it no longer reports. If a Connection reads the same campaigns and days, both add up,
   * unless a member chose that it deletes yours.
   *
   * A row that breaks this schema refuses the whole request; one refused for another reason does not
   * stop the others. Two rows of one request for the same account, campaign and day are both refused:
   * add them up first.
   */
  @summary("Create or replace many rows of ad spend")
  @post
  @requiresScopes(#[ApiTokenScope.adSpendWrite])
  @effect(Effect.change)
  op upsert(...IdempotencyKeyHeader, @body body: UpsertAdSpendInput):
    | RateLimited<UpsertAdSpendResult>
    | ApiProblem;
}

/** A row of ad spend as the API shows it */
const adSpendExample: AdSpendResource = #{
  id: "1042",
  origin: AdSpendOrigin.api,
  accountId: null,
  campaignId: "1234567890",
  campaignName: "Spring sale",
  day: plainDate.fromISO("2026-03-14"),
  currency: "USD",
  spend: "125.40",
  impressions: 5200,
  clicks: 140,
  createdAt: "2026-03-15T09:30:00Z",
  updatedAt: "2026-03-15T09:30:00Z",
};

/** A load of ad spend as the API shows it */
const adSpendLoadExample: AdSpendLoadResource = #{
  id: "87",
  loadedBy: "Ann Lee",
  rowCount: 1240,
  rowsLeft: 1180,
  replacedRows: 300,
  createdAt: "2026-03-15T09:30:00Z",
};

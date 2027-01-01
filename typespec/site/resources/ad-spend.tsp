using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** What an advertising platform calls an ad account or a campaign */
@maxLength(100)
scalar AdPlatformId extends string;

/** A campaign's name at its advertising platform, trimmed */
@maxLength(400)
scalar AdCampaignName extends string;

/** Where a row of ad spend came from (ADR 0427): a file, the external API, an entry by hand or a Connection */
enum AdSpendOrigin {
  file,
  api,
  manual,
  connection,
}

/** What one campaign spent on one day, as one origin gave it (ADR 0427) */
@resource("ad-spend")
@parentResource(SiteWorkspaceResource)
model SiteAdSpendResource {
  /** Unique identifier */
  @key("adSpendId")
  id: EntityId;

  origin: AdSpendOrigin;

  /** The ad account; null when the origin named none */
  accountId: string | null;

  /** The campaign's id at its platform; null when the origin gave only the name */
  campaignId: string | null;

  /** The campaign's name; null when the origin gave only the id */
  campaignName: string | null;

  /** The day, in the ad account's own time zone */
  day: plainDate;

  currency: CurrencyCode;
  spend: MoneyAmount;

  /** Null when unknown */
  impressions: int64 | null;

  /** Null when unknown */
  clicks: int64 | null;

  /** The entry by hand the row is a day of; null on a row of any other origin */
  entryId: EntityId | null;
}

/** The rows of ad spend to delete, a page of the list at most */
model SiteDeleteAdSpendInput {
  @minItems(1)
  @maxItems(100)
  ids: EntityId[];
}

/** What a campaign spent over a period, as a Member enters it (ADR 0427) */
model SiteAdSpendEntryInput {
  @minLength(1)
  campaignName: AdCampaignName;

  /** The campaign's id at its platform, empty when the Member does not give it */
  campaignId: AdPlatformId;

  firstDay: plainDate;

  /** The last day of the period, which counts in it: at most 366 days */
  lastDay: plainDate;

  currency: CurrencyCode;

  /** The whole amount of the period, which is spread evenly over its days */
  spend: MoneyAmount;
}

/** An entry of ad spend by hand (ADR 0427) */
@resource("ad-spend-entries")
@parentResource(SiteWorkspaceResource)
model SiteAdSpendEntryResource {
  /** Unique identifier */
  @key("entryId")
  id: EntityId;

  campaignName: string;

  /** Empty when the Member gave none */
  campaignId: string;

  firstDay: plainDate;
  lastDay: plainDate;
  currency: CurrencyCode;
  spend: MoneyAmount;
}

/** The ID of the entry made in the frontend. */
model SiteCreatedAdSpendEntry {
  id: EntityId;
}

/** How a file of ad spend writes its dates and its numbers, which the Member chooses */
model SiteAdSpendFileQuery {
  @query dateFormat: ContactImportDateFormat;
  @query decimalSeparator: ContactImportDecimalSeparator;
}

/** A row of a file of ad spend that is not kept, and why */
model SiteAdSpendWrongRow {
  /** The line of the file, its header the first */
  line: int32;

  /** Why the row is refused, in the frontend's language */
  reason: string;
}

/** What the right rows of a file spent in one currency */
model SiteAdSpendTotal {
  currency: CurrencyCode;
  spend: MoneyAmount;
}

/** A place, an origin and an ad account of it, that holds spend of the same campaigns on the same days
 * already. Spend of two places is added up, so one spend given to both counts twice, unless a Connection
 * replaces it, as a Member chose on its page (ADR 0427) */
model SiteAdSpendElsewhere {
  origin: AdSpendOrigin;

  /** The ad account; null for the rows of none */
  accountId: string | null;

  /** The first campaigns, in alphabetical order: the name of each, or its id where it has no name */
  @maxItems(10)
  campaigns: string[];

  /** How many campaigns there are beyond those */
  moreCampaigns: int32;
}

/** What to know of an entry before it is kept */
model SiteAdSpendEntryPreview {
  /** The first places that hold spend of the campaign on days of the period already */
  @maxItems(50)
  elsewhere: SiteAdSpendElsewhere[];
}

/** What a file of ad spend holds: the rows that are right, and the ones that are not (ADR 0427) */
model SiteAdSpendFile {
  /** How many rows are right */
  rightRows: int32;

  /** How many rows are wrong */
  wrongRows: int32;

  /** The first wrong rows, in the order of the file */
  @maxItems(100)
  wrong: SiteAdSpendWrongRow[];

  /** The first day of the right rows; null with none */
  firstDay: plainDate | null;

  /** The last day of the right rows; null with none */
  lastDay: plainDate | null;

  /** What the right rows spent, by currency */
  totals: SiteAdSpendTotal[];

  /** The columns of the file that hold nothing of ad spend, as its header names them */
  ignoredColumns: string[];

  /** The first places, besides a file's rows of the same account, that hold spend of the right rows'
   * campaigns on their days already. Only the preview says it: a load gives none */
  @maxItems(50)
  elsewhere: SiteAdSpendElsewhere[];
}

/** One load of a CSV file of ad spend. A row is of the load that gave it last, also when the values were
 * the same, so a later file takes over the rows it has in common with an earlier one (ADR 0427) */
@resource("ad-spend-loads")
@parentResource(SiteWorkspaceResource)
model SiteAdSpendLoadResource {
  /** Unique identifier */
  @key("adSpendLoadId")
  id: EntityId;

  /** When the file was loaded */
  createdAt: Timestamp;

  /** The name of the Member who loaded it; null once they left the Workspace */
  loadedBy: string | null;

  /** How many rows the file gave */
  rowCount: int32;

  /** How many rows are still of this load: what an undo deletes */
  rowsLeft: int32;

  /** How many of `rowsLeft` took the place of a row that was there before. An undo does not bring it back */
  replacedRows: int32;
}

/** The undo of a load, as the Member confirmed it */
model SiteUndoAdSpendLoadInput {
  /** The `rowsLeft` that the Member was shown */
  confirmedRows: int32;
}

@tag("Site Ad Spend")
interface SiteAdSpend {
  /** List the Workspace's ad spend, the latest day first. */
  @listsResource(SiteAdSpendResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SiteAdSpendResource>,
    ...PageQuery,
    ...SiteListSearch,

    /** Only the rows of one of these origins; every origin when absent */
    @query(#{ explode: true }) origin?: AdSpendOrigin[],
  ): Page<SiteAdSpendResource> | SiteErrorResponse;

  /** Delete rows of ad spend. Refused with 409 while a row of an entry by hand is among them: the
   * entry is changed or removed whole. */
  @post
  @autoRoute
  @collectionAction(SiteAdSpendResource, "delete")
  @requiresPermissions(#[Permission.adSpendManage])
  deleteMany(
    ...ResourceCollectionParameters<SiteAdSpendResource>,
    @body body: SiteDeleteAdSpendInput,
  ): NoContentResponse | SiteErrorResponse;

  /** Read a CSV file of ad spend and say what it holds. Nothing is kept. The file is UTF-8, its cells
   * separated by commas, semicolons or tabs, with a header row that names its columns. */
  @post
  @autoRoute
  @effect("read")
  @collectionAction(SiteAdSpendResource, "preview-file")
  @requiresPermissions(#[Permission.adSpendManage])
  previewFile(
    ...ResourceCollectionParameters<SiteAdSpendResource>,
    ...SiteAdSpendFileQuery,
    @header contentType: "text/csv",
    @body body: bytes,
  ): SiteAdSpendFile | SiteErrorResponse;

  /** Keep the right rows of a CSV file of ad spend, each in place of the one a file gave before for
   * its account, campaign and day. The wrong rows are left out and told. */
  @post
  @autoRoute
  @collectionAction(SiteAdSpendResource, "load-file")
  @requiresPermissions(#[Permission.adSpendManage])
  loadFile(
    ...ResourceCollectionParameters<SiteAdSpendResource>,
    ...SiteAdSpendFileQuery,
    @header contentType: "text/csv",
    @body body: bytes,
  ): SiteAdSpendFile | SiteErrorResponse;
}

@tag("Site Ad Spend")
interface SiteAdSpendEntries {
  /** Enter what a campaign spent over a period. Refused with 409 when an entry of the campaign has one
   * of the days. */
  @createsResource(SiteAdSpendEntryResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.adSpendManage])
  create(
    ...ResourceCollectionParameters<SiteAdSpendEntryResource>,
    @body body: SiteAdSpendEntryInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreatedAdSpendEntry;
      }
    | SiteErrorResponse;

  /** Check an entry before it is kept, and say where else spend of its campaign is held on its days.
   * Nothing is kept. */
  @post
  @autoRoute
  @effect("read")
  @collectionAction(SiteAdSpendEntryResource, "preview")
  @requiresPermissions(#[Permission.adSpendManage])
  preview(
    ...ResourceCollectionParameters<SiteAdSpendEntryResource>,
    @body body: SiteAdSpendEntryInput,
  ): SiteAdSpendEntryPreview | SiteErrorResponse;

  /** Read an entry as it was made. */
  @readsResource(SiteAdSpendEntryResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteAdSpendEntryResource>):
    | SiteAdSpendEntryResource
    | SiteErrorResponse;

  /** Correct an entry: its days are spread anew. */
  @updatesResource(SiteAdSpendEntryResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.adSpendManage])
  update(
    ...ResourceParameters<SiteAdSpendEntryResource>,
    @body body: SiteAdSpendEntryInput,
  ): NoContentResponse | SiteErrorResponse;

  /** Remove an entry with every day of it. */
  @deletesResource(SiteAdSpendEntryResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.adSpendManage])
  delete(...ResourceParameters<SiteAdSpendEntryResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

@tag("Site Ad Spend")
interface SiteAdSpendLoads {
  /** List the files of ad spend that were loaded, the latest first. A file that was loaded before the app
   * kept its loads is not among them. */
  @listsResource(SiteAdSpendLoadResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(...ResourceCollectionParameters<SiteAdSpendLoadResource>, ...PageQuery):
    | Page<SiteAdSpendLoadResource>
    | SiteErrorResponse;

  /** Undo a load: the rows that are still of it are deleted, and the load with them. The values they had
   * replaced do not come back. Refused with 409 when the load has another number of rows left than was
   * confirmed. */
  @post
  @autoRoute
  @action("undo")
  @requiresPermissions(#[Permission.adSpendManage])
  undo(
    ...ResourceParameters<SiteAdSpendLoadResource>,
    @body body: SiteUndoAdSpendLoadInput,
  ): NoContentResponse | SiteErrorResponse;
}

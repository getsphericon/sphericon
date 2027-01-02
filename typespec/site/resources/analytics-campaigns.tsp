import "./ad-spend.tsp";
import "./analytics.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** What a row of the report of campaigns is of (ADR 0427) */
enum SiteCampaignRowKind {
  /** A campaign */
  campaign,

  /** A campaign with spend that no visit or lead of the period names: its links carry no tags, or others.
   * A campaign with an Order by an earlier visit is none of them. Told only with `allVisitsRead`. */
  spend_without_visits,

  /** Everything that came by a visit or a lead that names no campaign */
  visits_without_campaign,

  /** The Orders with no visit or lead but a direct one in the Ad window before them */
  orders_without_source,
}

/** An amount of money in its currency */
model SiteCampaignAmount {
  currency: CurrencyCode;
  amount: MoneyAmount;
}

/** What campaigns cost and brought in the period (ADR 0427) */
model SiteCampaignFigures {
  /** What was spent, an amount for each currency, never added up. Empty when no spend is known, which is not zero. */
  spend: SiteCampaignAmount[];

  /** How often the ads were shown, as far as it is known; null when unknown */
  impressions: int64 | null;

  /** How often the ads were clicked, as far as it is known; null when unknown */
  clicks: int64 | null;

  /** Contacts whose first Source came in the period */
  newContacts: int32;

  /** Contacts whose first Order ever was placed in the period */
  newBuyers: int32;

  /** Orders placed in the period, in the Reporting currency */
  orders: int32;

  /** What those Orders came to, less their refunds and cancellations whenever they were, in the Reporting currency */
  revenue: MoneyAmount;
}

/** The spend of one campaign and day given by more than one origin, which is added up */
model SiteCampaignOverlap {
  origins: AdSpendOrigin[];

  /** The days more than one of them holds spend for, in runs of days without a gap */
  days: SiteReportPeriod[];
}

/** A row of the report of campaigns */
model SiteCampaignRow {
  kind: SiteCampaignRowKind;

  /** The campaign's id at its platform; null when it is known by its name alone, and in a row of no campaign */
  campaignId: string | null;

  /** The campaign's name, the latest one its spend has; null when it is known by its id alone, and in a row of no campaign */
  campaignName: string | null;

  ...SiteCampaignFigures;

  /** Spend divided by new buyers, in the Reporting currency; null with no new buyer, and unless all the
   * spend known is in that currency */
  costOfNewBuyer: MoneyAmount | null;

  /** Revenue divided by spend; null unless all the spend known is in the Reporting currency and is not zero */
  returnOnAdSpend: float64 | null;

  /** Null unless more than one origin holds spend of the campaign for one day */
  overlap: SiteCampaignOverlap | null;

  /** Several campaigns have this name, and a visit or a lead gave the name alone. What came by it is in the row of
   * the name, and once that has an Order, `costOfNewBuyer` and `returnOnAdSpend` of all of them are null. `utm_id` in
   * the links tells the campaigns apart. */
  nameShared: boolean;
}

/** What each campaign cost and brought (ADR 0427): an Order belongs to the last Source before it that is
 * not direct, within the Ad window. It is apart from the revenue credited to messages: an Order may stand
 * in both, and the two are never added up. The rows are the two of no campaign, when anything
 * came to them, then the campaigns, the most spent first. */
model SiteCampaignReport {
  ...Page<SiteCampaignRow>;

  /** The period asked for */
  period: SiteReportPeriod;

  /** The Ad window in force now, by which the whole period is read */
  adWindowDays: AdWindowDays;

  /** The Reporting currency; null until the first Order or an Owner or Admin sets it, and every revenue is zero */
  reportingCurrency: CurrencyCode | null;

  /** All the rows of every page together, each Order once */
  total: SiteCampaignFigures;

  /** How many campaigns more than one origin holds spend of for one day */
  overlappingCampaigns: int32;

  /** Orders placed in the period in another currency, which are in no figure */
  otherCurrencyOrders: SiteOrdersInCurrency[];

  /** False when the visits of the period, or its leads, name more than 10,000 campaigns: only the most visited of
   * them have a row then, and no campaign is told to have no visits */
  allVisitsRead: boolean;

  /** Up to when the Visitors nobody identified were deleted (ADR 0215), when the period starts before it: a
   * campaign only they came by has no row then, or is told to have no visits. Null when nothing is missing. */
  visitorsDeletedUpTo: Timestamp | null;
}

namespace SiteAnalytics {
  /** What each campaign cost and brought in the range (ADR 0427). Open to every member. */
  @list
  @get
  @route("/campaigns")
  @requiresPermissions(#[])
  op campaigns(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 30d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`30d`,

    ...SiteReportDates,
    ...PageQuery,
  ): SiteCampaignReport | SiteErrorResponse;
}

import "./ad-spend.tsp";
import "./analytics.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** What a row of the report of campaigns is of */
enum CampaignRowKind {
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
model CampaignAmount {
  currency: CurrencyCode;
  amount: MoneyAmount;
}

/** What campaigns cost and brought in the period */
model CampaignFigures {
  /** What was spent, by currency. Empty when unknown, which is not zero. */
  spend: CampaignAmount[];

  /** How often the ads were shown, as far as known; null when unknown */
  impressions: int64 | null;

  /** How often the ads were clicked, as far as known; null when unknown */
  clicks: int64 | null;

  /** Contacts whose first source came in the period */
  newContacts: int32;

  /** Contacts whose first Order ever was placed in the period */
  newBuyers: int32;

  /** Orders placed in the period, in the Reporting currency */
  orders: int32;

  /** What those Orders came to, less their refunds and cancellations to date, in the Reporting currency */
  revenue: MoneyAmount;
}

/** The days more than one origin holds spend of a campaign for, which is added up */
model CampaignOverlap {
  origins: AdSpendOrigin[];

  /** Runs of days without a gap */
  days: AnalyticsDays[];
}

/** A row of the report of campaigns */
model CampaignRow {
  kind: CampaignRowKind;

  /** The campaign's id at its platform; null when only its name is known, or the row is of no campaign */
  @untrusted
  campaignId: string | null;

  /** The campaign's name; null when only its id is known, or the row is of no campaign */
  @untrusted
  campaignName: string | null;

  ...CampaignFigures;

  /** Spend ÷ new buyers, in the Reporting currency; null with no new buyer, or unless all the spend is in it */
  costOfNewBuyer: MoneyAmount | null;

  /** Revenue ÷ spend; null unless all the spend is in the Reporting currency and above zero */
  returnOnAdSpend: float64 | null;

  /** The spend may be counted twice on these days; null with none */
  overlap: CampaignOverlap | null;

  /** Several campaigns have this name, and visits gave it without `utm_id`. What came by it is in the row of the
   * name; with an Order there, `costOfNewBuyer` and `returnOnAdSpend` of all of them are null. Add `utm_id` to the links */
  nameShared: boolean;
}

/** What each campaign cost and brought. The two rows of no campaign come first, when anything
 * came to them, then the campaigns, the most spent first */
@example(#{
  items: #[
    #{
      kind: CampaignRowKind.campaign,
      campaignId: "1234567890",
      campaignName: "Spring sale",
      spend: #[#{ currency: "USD", amount: "400.00" }],
      impressions: 52000,
      clicks: 1400,
      newContacts: 60,
      newBuyers: 8,
      orders: 10,
      revenue: "1200.00",
      costOfNewBuyer: "50.00",
      returnOnAdSpend: 3,
      overlap: null,
      nameShared: false,
    }
  ],
  totalItems: 1,
  totalPages: 1,
  period: #{ from: "2026-11-01", to: "2026-11-30" },
  adWindowDays: 30,
  reportingCurrency: "USD",
  total: #{
    spend: #[#{ currency: "USD", amount: "400.00" }],
    impressions: 52000,
    clicks: 1400,
    newContacts: 60,
    newBuyers: 8,
    orders: 10,
    revenue: "1200.00",
  },
  overlappingCampaigns: 0,
  otherCurrencyOrders: #[],
  allVisitsRead: true,
  visitorsDeletedUpTo: null,
})
model CampaignReport {
  ...NumberedPage<CampaignRow>;

  /** The period asked for */
  period: AnalyticsDays;

  /** How many days before an Order its source may be */
  adWindowDays: int32;

  /** The currency of every `revenue`; null until the first Order or an owner or admin sets it */
  reportingCurrency: CurrencyCode | null;

  /** The rows of every page together, each Order once */
  total: CampaignFigures;

  /** How many campaigns have an `overlap` */
  overlappingCampaigns: int32;

  /** Orders placed in the period in another currency, in no figure */
  otherCurrencyOrders: CampaignOrdersInCurrency[];

  /** False when the visits of the period, or its leads, name more than 10,000 campaigns: only the most visited of
   * them have a row then, and no campaign is told to have no visits */
  allVisitsRead: boolean;

  /** Set when the period starts before it: the Visitors nobody identified were deleted up to this moment with
   * their Events, so a campaign only they came by has no row before it, or is told to have no visits. Null when
   * nothing is missing */
  visitorsDeletedUpTo: Timestamp | null;
}

/** Orders in a currency other than the Reporting currency */
model CampaignOrdersInCurrency {
  currency: CurrencyCode;
  orders: int32;
}

@tag("Analytics")
@route("/analytics/campaigns")
interface AnalyticsCampaigns {
  /** Read what each campaign cost and brought over a period, the last 30 days without dates. An Order
   * belongs to the last source before it that is not direct, within the Ad window. This is another rule
   * than that of `attributedRevenue`, the credit of messages: an Order may stand in both, so never add
   * the two up. Never add up amounts of two currencies. */
  @summary("Read the report of campaigns")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.analyticsRead, ApiTokenScope.adSpendRead])
  list(
    ...NumberedQuery,

    /** The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`. */
    @query from?: plainDate,

    /** The last Report day, included, at most 366 days from `from`. Not after today, and today without it. */
    @query to?: plainDate,
  ): RateLimited<CampaignReport> | ApiProblem;
}

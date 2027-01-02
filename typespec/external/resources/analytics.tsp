import "../transport/result-figures.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** The step of a report's series: a Report day, a week from Monday, or a calendar month */
enum AnalyticsInterval {
  day,
  week,
  month,
}

/** A run of Report days, calendar days in the Workspace time zone (ADR 0057) */
model AnalyticsDays {
  /** The first Report day, `YYYY-MM-DD` */
  from: string;

  /** The last Report day, included */
  to: string;
}

/** The Contacts of the Workspace */
model AnalyticsContacts {
  /** All Contacts now */
  total: int32;

  /** Contacts created in the period */
  created: int32;

  /** Contacts created in the period before */
  previousCreated: int32;
}

/** The revenue of the Orders the Workspace sent, over some Report days, in the Reporting
 * currency. Each sale, refund and cancellation counts on the day it
 * happened. Orders in another currency are in no figure. */
model AnalyticsRevenueFigures {
  ...AnalyticsDays;

  /** Net revenue of every Order, whether or not a message led to it */
  revenue: MoneyAmount;

  /** The part of `revenue` from Orders credited to a click of a Broadcast's or an Automation's message */
  attributedRevenue: MoneyAmount;

  /** Orders completed */
  orders: int32;

  /** The part of `orders` credited to a Broadcast or an Automation */
  attributedOrders: int32;
}

/** Revenue of the whole Workspace */
model AnalyticsRevenue {
  /** The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then */
  reportingCurrency: CurrencyCode | null;

  current: AnalyticsRevenueFigures;
  previous: AnalyticsRevenueFigures;

  /** The period by `interval`, oldest first; absent without `interval` */
  series?: AnalyticsRevenueFigures[];
}

/** What a Channel sent, by what asked for it */
model AnalyticsSurfaces {
  broadcast: int32;
  automation: int32;
  transactional: int32;
}

/** The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking */
model AnalyticsClickCohort {
  /** Tracked messages: the denominator of the click rate and, on email, of the open rate */
  tracked: int32;

  /** Tracked messages a person clicked, each once */
  clicked: int32;

  /** Broadcast and Automation messages with no tracking, in no rate */
  untracked: int32;

  /** Clicked ÷ tracked (0–1) */
  clickRate: float32;
}

/** What every Channel has over some Report days. `sent`, `surfaces`, `unconfirmed` and `cohort` are of
 * the messages sent on those days, whenever they were clicked, so a recent period's rates still grow;
 * `subscribed` and `unsubscribed` are of the day they happened. */
model AnalyticsChannelFigures {
  ...AnalyticsDays;

  /** Messages sent */
  sent: int32;

  /** `sent` by what asked for it */
  surfaces: AnalyticsSurfaces;

  /** Messages handed to the provider whose answer never came: in no other figure, never sent again */
  unconfirmed: int32;

  cohort: AnalyticsClickCohort;

  /** Times a person confirmed a subscription to the Channel, or on Telegram started the bot again. A Contact added without a confirmation and a return to email are not counted here, and are in `reachable`. */
  subscribed: int32;

  /** Times a person unsubscribed on the Channel */
  unsubscribed: int32;
}

/** Email over some Report days; every figure of its own is of the emails sent on them */
model AnalyticsEmailFigures {
  ...AnalyticsChannelFigures;

  /** Tracked emails a person opened, each once */
  opened: OpenCount;

  /** Tracked emails a machine opened, in no rate */
  machineOpened: OpenCount;

  /** Opened ÷ tracked (0–1) */
  openRate: OpenRate;

  /** Clicked ÷ opened (0–1) */
  clickToOpenRate: OpenRate;

  /** Emails that bounced, confirmation emails included */
  bounced: int32;

  /** Emails a person marked as spam, confirmation emails included */
  complained: int32;
}

/** SMS over some Report days */
model AnalyticsSmsFigures {
  ...AnalyticsChannelFigures;

  /** Of the texts sent, those the provider reported delivered */
  delivered: int32;

  /** Of the texts sent, those the provider reported undelivered */
  undelivered: int32;

  /** Undelivered ÷ sent (0–1) */
  undeliveredRate: float32;

  /** Texts received from people on those days */
  received: int32;
}

/** Telegram over some Report days. Telegram reports no delivery and no opens. */
model AnalyticsTelegramFigures {
  ...AnalyticsChannelFigures;

  /** Messages received from people on those days */
  received: int32;
}

/** WhatsApp over some Report days. A read is no open. */
model AnalyticsWhatsAppFigures {
  ...AnalyticsChannelFigures;

  /** Of the messages sent, those delivered, a read one with no delivery report among them */
  delivered: int32;

  /** Of the messages sent, those read; read receipts can be off, so the rest are not known unread */
  read: int32;

  /** Of the messages sent, those reported undelivered */
  undelivered: int32;

  /** Undelivered ÷ sent (0–1) */
  undeliveredRate: float32;

  /** Messages that failed to send, of the day their send was taken up */
  failed: int32;

  /** Messages skipped at send time, of the day their send was taken up */
  skipped: int32;

  /** Messages received from people on those days */
  received: int32;
}

/** What a Channel's row holds beside its figures */
model AnalyticsChannelRow {
  /** Contacts a marketing Broadcast on the Channel would reach now */
  reachable: int32;

  /** What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order. */
  revenuePerRecipient: RevenuePerRecipient;

  /** The same of the messages sent in the period before */
  previousRevenuePerRecipient: RevenuePerRecipient;
}

model AnalyticsEmailRow {
  channel: "email";
  ...AnalyticsChannelRow;
  current: AnalyticsEmailFigures;
  previous: AnalyticsEmailFigures;

  /** The period by `interval`, oldest first; absent without `interval` */
  series?: AnalyticsEmailFigures[];
}

model AnalyticsSmsRow {
  channel: "sms";
  ...AnalyticsChannelRow;
  current: AnalyticsSmsFigures;
  previous: AnalyticsSmsFigures;

  /** The period by `interval`, oldest first; absent without `interval` */
  series?: AnalyticsSmsFigures[];
}

model AnalyticsTelegramRow {
  channel: "telegram";
  ...AnalyticsChannelRow;
  current: AnalyticsTelegramFigures;
  previous: AnalyticsTelegramFigures;

  /** The period by `interval`, oldest first; absent without `interval` */
  series?: AnalyticsTelegramFigures[];
}

model AnalyticsWhatsAppRow {
  channel: "whatsapp";
  ...AnalyticsChannelRow;
  current: AnalyticsWhatsAppFigures;
  previous: AnalyticsWhatsAppFigures;

  /** The period by `interval`, oldest first; absent without `interval` */
  series?: AnalyticsWhatsAppFigures[];
}

/** One Channel's results, with the figures that Channel has */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union AnalyticsChannel {
  email: AnalyticsEmailRow,
  sms: AnalyticsSmsRow,
  telegram: AnalyticsTelegramRow,
  whatsapp: AnalyticsWhatsAppRow,
}

/** The Events of one Result over some Report days: a count is by the day of the Event */
model AnalyticsResultCounts {
  ...AnalyticsDays;

  /** Events that matched the Result, credited to a message or not */
  total: int32;

  /** Those of them that followed a click of a message */
  credited: int32;
}

/** A Channel a Result's figures are split by */
enum AnalyticsResultChannelName {
  ...ConsentChannel,
}

/** What one Channel's messages led to. The count is by the day of the Event, the rate is of the
 * tracked messages sent on those days, whenever the Event came: do not divide one by the other. */
model AnalyticsResultChannel {
  channel: AnalyticsResultChannelName;

  /** Tracked messages sent in the period: the rate's denominator */
  tracked: int32;

  previousTracked: int32;
  current: WorkspaceResultFigure;
  previous: WorkspaceResultFigure;
}

/** One Result of the Workspace's list. A credit says which message was clicked before the Event,
 * not that it caused it. */
model AnalyticsResult {
  resultId: EntityId;
  name: Name;

  /** Share of the past credited, while partial */
  counting: float32 | null;

  current: AnalyticsResultCounts;
  previous: AnalyticsResultCounts;

  /** The period by `interval`, oldest first; absent without `interval` */
  series?: AnalyticsResultCounts[];

  /** Their credited counts add up to `credited` */
  channels: AnalyticsResultChannel[];

  /** Set when either period starts before it: the Visitors nobody identified were deleted up to this moment with
   * their Events, so the totals before it are too low. Do not compare them with later ones. Null when nothing
   * is missing */
  visitorsDeletedUpTo: Timestamp | null;
}

/** The results of the whole Workspace over a period and over the one before it (ADR 0370) */
@example(#{
  asOf: "2026-12-01T09:30:00Z",
  period: #{ from: "2026-11-01", to: "2026-11-30" },
  previousPeriod: #{ from: "2026-10-02", to: "2026-10-31" },
  contacts: #{ total: 12840, created: 610, previousCreated: 540 },
  revenue: #{
    reportingCurrency: "USD",
    current: #{
      from: "2026-11-01",
      to: "2026-11-30",
      revenue: "48200.00",
      attributedRevenue: "13100.00",
      orders: 964,
      attributedOrders: 262,
    },
    previous: #{
      from: "2026-10-02",
      to: "2026-10-31",
      revenue: "41000.00",
      attributedRevenue: "9800.00",
      orders: 820,
      attributedOrders: 196,
    },
  },
  channels: #[],
  result: null,
})
model AnalyticsOverviewResource {
  /** The moment the figures are of. A period that ends today holds a day that is not over. */
  asOf: Timestamp;

  /** The period asked for */
  period: AnalyticsDays;

  /** As many Report days just before it: each `previous` */
  previousPeriod: AnalyticsDays;

  contacts: AnalyticsContacts;
  revenue: AnalyticsRevenue;

  /** A row for each Channel the Workspace can send on, or sent on in either period */
  channels: AnalyticsChannel[];

  /** The Result asked for by `resultId`, else the first of the list; null while the list is empty */
  result: AnalyticsResult | null;
}

@tag("Analytics")
@route("/analytics/overview")
interface AnalyticsOverview {
  /** Read how the Workspace did over a period and over as many days just before it: Contacts,
   * revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates it
   * is the last 30 days, today included. Never add up or average a rate of two Channels, and tell
   * `revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendar
   * months, ask once for all of them with `interval=month`. Needs the analytics:read scope. */
  @summary("Read the analytics overview")
  @get
  @requiresScopes(#[ApiTokenScope.analyticsRead])
  get(
    /** The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`. */
    @query from?: plainDate,

    /** The last Report day, included, at most 366 days from `from`. Not after today, and today without it. */
    @query to?: plainDate,

    /** Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period. */
    @query interval?: AnalyticsInterval,

    /** The Result `result` is of. Without it, the first of the list. */
    @query resultId?: EntityId,
  ): RateLimited<AnalyticsOverviewResource> | ApiProblem;
}

/** What a person does with a link suffix in its ad platform */
enum AdLinkStep {
  /** Paste it into the field */
  paste,

  /** Paste it, and set each campaign's name in the custom parameter `campaignname` */
  nameCampaigns: "name_campaigns",

  /** Add it to the website address of each ad, with the field turned off */
  addToAddress: "add_to_address",
}

/** The query parameters to paste into one ad platform, with the platform's own placeholders */
model AdLink {
  id: string;

  /** The platform's name */
  name: string;

  /** The field the step is about, in the platform's own words */
  field: string;

  step: AdLinkStep;
  suffix: string;
}

/** Paid visits of one tagging that came without a `utm_id` */
model UntaggedPaidVisits {
  /** `utm_source`, empty when the address had none */
  @untrusted
  source: string;

  /** `utm_medium`, empty when the address had none */
  @untrusted
  medium: string;

  /** `utm_campaign`, empty when the address had none */
  @untrusted
  campaign: string;

  /** `gclid`, `msclkid` or `ttclid` when the ad's platform added that click ID, else empty */
  clickId: string;

  visits: int32;
  lastAt: Timestamp;
}

/** The link suffixes of the ad platforms, and whether visits tagged by them arrive */
@example(#{
  links: #[
    #{
      id: "example_ads",
      name: "Example Ads",
      field: "Final URL suffix",
      step: AdLinkStep.paste,
      suffix: "utm_source=bing&utm_medium=cpc&utm_campaign={Campaign}&utm_id={CampaignId}",
    }
  ],
  period: #{ from: "2026-02-28", to: "2026-03-29" },
  lastTaggedAt: "2026-03-29T14:05:00Z",
  untaggedVisits: 12,
  untagged: #[
    #{
      source: "",
      medium: "",
      campaign: "",
      clickId: "gclid",
      visits: 12,
      lastAt: "2026-03-28T09:30:00Z",
    }
  ],
  visitorsDeletedUpTo: null,
})
model AdLinksResource {
  links: AdLink[];

  /** The Report days the arrivals are read over: the last 30 */
  period: AnalyticsDays;

  /** When the last visit of the period with a `utm_id` came; null when none did */
  lastTaggedAt: Timestamp | null;

  /** The paid visits of the period that came without a `utm_id` */
  untaggedVisits: int32;

  /** The largest groups of them, 20 at most */
  untagged: UntaggedPaidVisits[];

  /** Set when the period starts before it: the Visitors nobody identified were deleted up to this moment with
   * their Events, so the visits before it are too few, the tagged ones too. Null when nothing is missing */
  visitorsDeletedUpTo: Timestamp | null;
}

@tag("Analytics")
@route("/analytics/ad-links")
interface AdLinks {
  /** Read the query parameters to paste into each ad platform, and whether visits tagged by them have arrived in the last 30 days. Needs the analytics:read
   * scope. */
  @summary("Read the ad link suffixes")
  @get
  @requiresScopes(#[ApiTokenScope.analyticsRead])
  get(): RateLimited<AdLinksResource> | ApiProblem;
}

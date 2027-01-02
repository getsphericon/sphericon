import "../transport/rates.tsp";
import "../transport/mailbox-providers.tsp";
import "../transport/abuse.tsp";
import "../transport/result-figures.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** A period of Report days that ends today, whichever day that is */
enum SiteAnalyticsRange {
  `7d`,
  `30d`,
  `90d`,
}

/** The Report days a period of a report runs over, spread into each period model */
model SiteReportPeriod {
  /** The period's first Report day, `YYYY-MM-DD` in the Workspace time zone */
  from: string;

  /** The period's last Report day, included */
  to: string;
}

/** The step of a report's series a point is of (ADR 0377): a Report day, or in a period longer than
 * 92 days a week from Monday, of which the first and the last may be cut by the period */
model SiteReportStep {
  /** The step's first Report day, `YYYY-MM-DD` in the Workspace time zone */
  from: string;

  /** The step's last Report day, included: `from` itself when the step is a day */
  to: string;
}

/** The dates of a report's period, spread into its operation beside `range` */
model SiteReportDates {
  /** The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`. With either date, `range` is not read. */
  @query from?: plainDate;

  /** The last Report day, included, at most 366 days from `from`. Not after today, and today without it. */
  @query to?: plainDate;
}

/**
 * What one Channel sent in a period, by the surface that asked for it. Every Channel's report
 * splits its sent this way (ADR 0211).
 */
model SiteAnalyticsSurfaces {
  /** Messages of Broadcasts sent in the period */
  broadcast: int32;

  /** Messages of Automations sent in the period */
  automation: int32;

  /** Transactional messages sent in the period */
  transactional: int32;
}

/**
 * One Channel's send cohort in a period (ADR 0120): its tracked Broadcast and Automation messages
 * and those a person clicked, with the click rate over them. The rate is the Channel's own, never
 * pooled with another Channel's (ADR 0211). The untracked messages are counted beside it.
 */
model SiteAnalyticsClickCohort {
  /** Tracked Broadcast and Automation messages sent in the period: the click rate's denominator */
  tracked: int32;

  /** Tracked messages sent in the period that were clicked */
  clicked: int32;

  /** Broadcast and Automation messages sent in the period that are not tracked: sent untracked, or whose tracking was withdrawn since. They are in no rate. */
  untracked: int32;

  /** Clicked ÷ tracked (0–1) */
  clickRate: float32;
}

/** The Contacts now (a point-in-time snapshot, not range-scoped). Whether a Contact is subscribed
 * is a Channel's: Subscribed people counts it per Channel. */
model SiteAnalyticsContacts {
  /** All contacts in the workspace */
  total: int32;
}

/** Automation counts (point-in-time snapshot) */
model SiteAnalyticsAutomations {
  /** All automations in the workspace */
  total: int32;

  /** Automations with status = active */
  active: int32;

  /** Runs currently in progress */
  runsActive: int32;

  /** Runs that have completed */
  runsCompleted: int32;
}

/** The figures of one period of Report days that belong to no Channel */
model SiteAnalyticsPeriod {
  ...SiteReportPeriod;

  /** Contacts created in the period */
  newContacts: int32;
}

/**
 * What every Channel has of one period (ADR 0211). The click rate is the Channel's own, never
 * pooled with another Channel's.
 */
model SiteAnalyticsChannelFigures {
  /** Messages of the Channel sent in the period, through every surface */
  sent: int32;

  /** Tracked Broadcast and Automation messages of the Channel sent in the period: its send cohort and the click rate's denominator */
  tracked: int32;

  /** Tracked messages sent in the period that were clicked */
  clicked: int32;

  /** Clicked ÷ tracked (0–1) */
  clickRate: float32;

  /** People who unsubscribed from the Channel in the period (`<channel>.unsubscribed`) */
  unsubscribed: int32;

  /** What the send cohort earned (ADR 0191): the revenue credited to clicks of the tracked messages sent in the period, whenever it was paid, over the same messages */
  revenuePerRecipient: RevenuePerRecipient;
}

/** One step of a Channel's row, zero-filled across the range */
model SiteAnalyticsChannelPoint {
  ...SiteReportStep;

  /** Messages of the Channel sent in it, through every surface */
  sent: int32;

  /** Tracked messages of the Channel sent in it that were clicked */
  clicked: int32;
}

/** One Channel's row of the overview: its figures of the range and of the period just before it, and the range by step */
model SiteAnalyticsOverviewChannel {
  /** The Channel */
  channel: SiteAnalyticsChannel;

  /** The period asked for */
  current: SiteAnalyticsChannelFigures;

  /** As many Report days just before it */
  previous: SiteAnalyticsChannelFigures;

  /** One point per step of the range, oldest first */
  timeseries: SiteAnalyticsChannelPoint[];
}

/** The counts of the rows summed for one period. There is no rate: a rate over several Channels moves with their mix, not with how the messages did. */
model SiteAnalyticsTotalFigures {
  /** Messages sent in the period on the Channels that have a row */
  sent: int32;

  /** Tracked messages sent in the period on the Channels that have a row */
  tracked: int32;

  /** Tracked messages sent in the period that were clicked, on the Channels that have a row */
  clicked: int32;

  /** People who unsubscribed in the period from a Channel that has a row; one who left two Channels counts twice */
  unsubscribed: int32;
}

/** The totals row of the overview: the rows' counts summed */
model SiteAnalyticsOverviewTotals {
  /** The period asked for */
  current: SiteAnalyticsTotalFigures;

  /** As many Report days just before it */
  previous: SiteAnalyticsTotalFigures;
}

/** Workspace analytics overview powering the dashboard (ADR 0211): the snapshots, and a row per
 * Channel of the figures every Channel has, for the range and the period just before it, with
 * their totals */
model SiteAnalyticsOverview {
  contacts: SiteAnalyticsContacts;
  automations: SiteAnalyticsAutomations;

  /** The period asked for */
  current: SiteAnalyticsPeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsPeriod;

  /** A row per Channel the Workspace has a live Integration of or sent through in the range or in the period before it, in the order email, Telegram, SMS */
  channels: SiteAnalyticsOverviewChannel[];

  /** The rows' counts summed */
  totals: SiteAnalyticsOverviewTotals;
}

/**
 * One step of the New people report: the Contacts created in it by the door they
 * came through, zero-filled across the range.
 */
model SiteNewPeoplePoint {
  ...SiteReportStep;

  /** Contacts created by hand in it */
  manual: int32;

  /** Contacts created through the API in it */
  api: int32;

  /** Contacts created by the tracker in it */
  tracker: int32;

  /** Contacts a customer data platform created through an Event source in it */
  eventSource: int32;

  /** Contacts created by a connected Data source in it */
  dataSource: int32;

  /** Contacts created by a CSV import in it */
  `import`: int32;
}

/** New people: Contacts created in the selected range, per step and by Created via */
model SiteNewPeopleReport {
  /** Sign-ups within the range, excluding Contacts supplied by CSV imports and connected Data sources */
  total: int32;

  /** One point per step in the range, oldest first */
  timeseries: SiteNewPeoplePoint[];
}

/** One step of a Channel's Subscribed people, zero-filled across the range */
model SiteAnalyticsSubscribedPoint {
  ...SiteReportStep;

  /** People who subscribed to the Channel in it: `email.confirmed` on email,
   * `sms.confirmed` on SMS, `telegram.bound` and `telegram.resubscribed` on Telegram */
  subscribed: int32;

  /** People who unsubscribed from the Channel in it (`<channel>.unsubscribed`) */
  unsubscribed: int32;

  /** Subscribed minus unsubscribed; negative when more people left than joined */
  net: int32;
}

/** The Subscribed people of one Channel (ADR 0211) */
model SiteAnalyticsChannelSubscribers {
  /** The Channel */
  channel: SiteAnalyticsChannel;

  /** The Contacts a marketing Broadcast on the Channel would reach now, read from current state
   * and never reconstructed from the flow: they have the Channel's address, consent and no stop or
   * Suppression. On Telegram a Contact with an eligible Binding on any enabled bot counts once. */
  current: int32;

  /** The flow, oldest first, one point per step in the range */
  series: SiteAnalyticsSubscribedPoint[];
}

/** The Subscribed people report, per Channel: there is no number of the people reachable on any
 * Channel */
model SiteAnalyticsSubscribedPeople {
  /** One entry per Channel, in the order email, Telegram, SMS */
  channels: SiteAnalyticsChannelSubscribers[];
}

/** The clicks of one link in the messages of one Broadcast */
model SiteAnalyticsBroadcastLinkOwner {
  /** The Broadcast report, its Channel's, is the one to open */
  kind: "broadcast";

  /** The Broadcast's id */
  id: EntityId;

  /** The Broadcast's name */
  name: string;

  /** The Channel the Broadcast sends on */
  channel: BroadcastChannel;

  /** Human clicks on the link in its messages during the range */
  clicks: int32;
}

/** The clicks of one link in the messages of one Automation */
model SiteAnalyticsAutomationLinkOwner {
  /** The Automation report is the one to open */
  kind: "automation";

  /** The Automation's id */
  id: EntityId;

  /** The Automation's name */
  name: string;

  /** Human clicks on the link in its messages during the range */
  clicks: int32;
}

/** The clicks of one link in the messages of one Broadcast or Automation, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteAnalyticsLinkOwner {
  broadcast: SiteAnalyticsBroadcastLinkOwner,
  automation: SiteAnalyticsAutomationLinkOwner,
}

/** One clicked link with its clicks in the range, split by the Broadcast or Automation that carried it */
model SiteAnalyticsLink {
  /** The link's destination URL */
  url: string;

  /** Human clicks on the link during the range (every click counted, not unique per contact) */
  clicks: int32;

  /** Where the clicks came from, most clicked first */
  owners: SiteAnalyticsLinkOwner[];
}

/** The Clicks by link report */
model SiteAnalyticsClicksByLink {
  /** Each link with clicks in the range, most clicked first; machine clicks are left out */
  links: SiteAnalyticsLink[];
}

/** One action of the Events report */
model SiteAnalyticsEventAction {
  /** The Event action: a System event of any Channel, such as `message.clicked` or
   * `telegram.received`, or one tracked by the customer */
  action: string;

  /** How many times it happened in the range */
  count: int32;

  /** How many distinct Contacts it happened to; anonymous Events count in `count` only */
  contacts: int32;

  /** When it last happened in the range */
  lastAt: Timestamp;
}

/** The Events report: each action in the range, most frequent first. Machine opens and
 * clicks are left out. */
model SiteAnalyticsEvents {
  /** One row per action */
  actions: SiteAnalyticsEventAction[];

  /** Up to when the Visitors nobody identified were deleted (ADR 0215), when the period starts before it: the
   * counts are without their Events there. Null when nothing is missing. */
  visitorsDeletedUpTo: Timestamp | null;
}

/** One step of the Workspace's revenue (ADR 0064): the sum of the Movements of the Orders
 * counted in the Reporting currency that fell on its days in the Workspace time zone. A step
 * with none is there with zeros. */
model SiteRevenuePoint {
  ...SiteReportStep;

  /** The net change of revenue in it; a refund makes it negative */
  amount: MoneyAmount;

  /** Orders completed in it */
  orders: int32;
}

/** Orders completed in a period in one currency other than the Reporting currency */
model SiteOrdersInCurrency {
  /** The currency the Orders are in */
  currency: CurrencyCode;

  /** Orders completed in the period in that currency */
  orders: int32;
}

/** A Channel the Workspace's analytics report on (ADR 0211) */
enum SiteAnalyticsChannel {
  email,
  telegram,
  sms,
  whatsapp,
}

/** The part of a period's credited revenue whose credited click was on one Channel (ADR 0211) */
model SiteAnalyticsChannelCredit {
  /** The Channel of the clicked message the Orders are credited to */
  channel: SiteAnalyticsChannel;

  /** The sum of the Movements of the Orders credited through a click on the Channel */
  credited: MoneyAmount;

  /** Orders completed in the period that are credited through a click on the Channel */
  creditedOrders: int32;
}

/** The revenue of one period of Report days, in the Reporting currency */
model SiteAnalyticsRevenuePeriod {
  ...SiteReportPeriod;

  /** Revenue over the period */
  total: MoneyAmount;

  /** The part of `total` credited to messages (ADR 0064): the sum of the Movements of the Orders
   * credited to a Broadcast or an Automation.
   * `total` minus `credited` is the revenue of unattributed Orders. */
  credited: MoneyAmount;

  /** Orders completed in the period, in the Reporting currency */
  orders: int32;

  /** Orders completed in the period that are credited to a Broadcast or an Automation */
  creditedOrders: int32;

  /** `credited` and `creditedOrders` split by the Channel of the click each Order is credited to:
   * one entry per Channel, in the order email, Telegram, SMS, and a Channel nothing was credited
   * through at zero. The entries sum to `credited` and `creditedOrders`. */
  creditedByChannel: SiteAnalyticsChannelCredit[];

  /** Orders completed in the period in another currency, one entry per currency ordered by its
   * code: they are listed with the Workspace's Events but counted in no sum */
  otherCurrencyOrders: SiteOrdersInCurrency[];
}

/** The revenue of the orders the Workspace sent to Sphericon (ADR 0064), not of its shop: the
 * sum of Order Movements over the range and over the period just before it, both in the Reporting
 * currency. Until the first Order sets that currency, or an Owner or Admin chooses it,
 * `reportingCurrency` is null and every figure is zero. */
model SiteAnalyticsRevenue {
  /** The Reporting currency, null until the first Order or an Owner or Admin sets it */
  reportingCurrency: CurrencyCode | null;

  /** When the Workspace's first Order was completed, in any currency and whatever the range; null
   * while it has sent none. A Reporting currency chosen before any Order leaves it null. */
  firstOrderAt: Timestamp | null;

  /** The period asked for */
  current: SiteAnalyticsRevenuePeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsRevenuePeriod;

  /** One point per step of the current period, oldest first, zero-filled */
  series: SiteRevenuePoint[];
}

/** The Events of one Result over some Report days (ADR 0404): a count is by the day of the Event */
model SiteAnalyticsResultCounts {
  ...SiteReportPeriod;

  /** Events that matched the Result, credited or not */
  total: int32;

  /** Those of them credited to a click of a message */
  credited: int32;
}

/** What one Channel's messages led to of a Result. Its count is by the day of the Event, and its
 * rate is of the tracked messages sent on those days, whenever the Event came. */
model SiteAnalyticsResultChannel {
  channel: SiteAnalyticsChannel;

  /** Tracked messages sent in the period: the rate's denominator */
  tracked: int32;

  /** Tracked messages sent in the period before */
  previousTracked: int32;

  current: WorkspaceResultFigure;
  previous: WorkspaceResultFigure;
}

/** One Result of the Workspace's list over a period and over the one before it (ADR 0404) */
model SiteAnalyticsResult {
  resultId: EntityId;
  name: Name;

  /** Share of the past credited, while partial */
  counting: float32 | null;

  current: SiteAnalyticsResultCounts;

  /** As many Report days just before it */
  previous: SiteAnalyticsResultCounts;

  /** One point per step of the current period, oldest first, zero-filled */
  series: SiteAnalyticsResultCounts[];

  /** A row per Channel of the Channels table, and per Channel with a credited Event. Their
   * credited counts add up to `credited`. */
  channels: SiteAnalyticsResultChannel[];

  /** Up to when the Visitors nobody identified were deleted (ADR 0215), when the period or the one before it
   * starts before it: the totals are without their Events there. Null when nothing is missing. */
  visitorsDeletedUpTo: Timestamp | null;
}

// Not a CRUD resource — a single workspace-scoped aggregate with no key, so it
// keeps an explicit nested route rather than @parentResource/@autoRoute.
@route("/workspaces/{workspaceId}/analytics")
@tag("Site Analytics")
namespace SiteAnalytics {
  /** Aggregate metrics for the workspace dashboard */
  @get
  @route("/overview")
  @requiresPermissions(#[])
  op overview(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteAnalyticsOverview | SiteErrorResponse;

  /** Revenue of the Workspace's Orders over the range, in its Reporting currency (ADR 0064).
   * Open to every member. */
  @get
  @route("/revenue")
  @requiresPermissions(#[])
  op revenue(
    @path workspaceId: EntityId,

    /** Window to sum over (defaults to 30d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`30d`,

    ...SiteReportDates,
  ): SiteAnalyticsRevenue | SiteErrorResponse;

  /** One Result of the Workspace's list over the range (ADR 0404): how many there were, how many
   * followed a click, and the Channels. Open to every member. */
  @get
  @route("/results/{resultId}")
  @requiresPermissions(#[])
  op result(
    @path workspaceId: EntityId,
    @path resultId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteAnalyticsResult | SiteErrorResponse;

  /** New people report: Contacts created per step, split by Created via */
  @get
  @route("/new-people")
  @requiresPermissions(#[])
  op newPeople(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteNewPeopleReport | SiteErrorResponse;

  /** Subscribed people report, per Channel: who subscribed and unsubscribed per step, and how many are subscribed now */
  @get
  @route("/subscribed-people")
  @requiresPermissions(#[])
  op subscribedPeople(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteAnalyticsSubscribedPeople | SiteErrorResponse;

  /** Clicks by link over the whole workspace, split by the Broadcast or Automation that carried each link */
  @get
  @route("/clicks-by-link")
  @requiresPermissions(#[])
  op clicksByLink(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteAnalyticsClicksByLink | SiteErrorResponse;

  /** Events in the range, grouped by action */
  @get
  @route("/events")
  @requiresPermissions(#[])
  op events(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteAnalyticsEvents | SiteErrorResponse;
}

/** The last qualifying action of one identified Contact on the chosen Report day. */
model SiteRecentActivityItem {
  contactId: EntityId;
  contactLabel: string;
  action: string;
  occurredAt: Timestamp;
}

model SiteRecentActivity {
  day: string;
  items: SiteRecentActivityItem[];
}

namespace SiteAnalytics {
  /** Latest human activity by Contact, ordered by occurrence, on the Workspace's calendar day. */
  @get
  // A report or list computed from stored data: a noun with no id, so there is nothing to `@key`.
  @route("/recent-activity")
  @requiresPermissions(#[])
  op recentActivity(@path workspaceId: EntityId, @query day?: string):
    | SiteRecentActivity
    | SiteErrorResponse;
}

/** What a person does with a link suffix in its ad platform */
enum SiteAdLinkStep {
  /** Paste it into the field */
  paste,

  /** Paste it, and set each campaign's name in the custom parameter `campaignname` */
  nameCampaigns: "name_campaigns",

  /** Add it to the website address of each ad, with the field turned off */
  addToAddress: "add_to_address",
}

/** The query parameters to paste into one ad platform, with the platform's own placeholders */
model SiteAdLink {
  id: string;

  /** The platform's name */
  name: string;

  /** The field the step is about, in the platform's own words */
  field: string;

  step: SiteAdLinkStep;
  suffix: string;
}

/** Paid visits of one tagging that came without a `utm_id` */
model SiteUntaggedPaidVisits {
  /** `utm_source`, empty when the address had none */
  source: string;

  /** `utm_medium`, empty when the address had none */
  medium: string;

  /** `utm_campaign`, empty when the address had none */
  campaign: string;

  /** The parameter of the click ID the ad's platform added (`gclid`, `msclkid` or `ttclid`), empty when none did */
  clickId: string;

  visits: int32;
  lastAt: Timestamp;
}

/** The link suffixes of the ad platforms, and whether visits tagged by them arrive */
model SiteAdLinks {
  links: SiteAdLink[];

  /** The Report days the arrivals are read over */
  period: SiteReportPeriod;

  /** When the last visit of the period with a `utm_id` came; null when none did */
  lastTaggedAt: Timestamp | null;

  /** The paid visits of the period that came without a `utm_id` */
  untaggedVisits: int32;

  /** The largest groups of them, 20 at most */
  untagged: SiteUntaggedPaidVisits[];

  /** Up to when the Visitors nobody identified were deleted (ADR 0215), when the period starts before it: their
   * visits are missing there, the tagged ones too. Null when nothing is missing. */
  visitorsDeletedUpTo: Timestamp | null;
}

namespace SiteAnalytics {
  /** The link suffix of each ad platform, and the arrivals of the last 30 Report days. */
  @get
  // A report or list computed from stored data: a noun with no id, so there is nothing to `@key`.
  @route("/ad-links")
  @requiresPermissions(#[])
  op adLinks(@path workspaceId: EntityId): SiteAdLinks | SiteErrorResponse;
}

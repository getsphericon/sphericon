import "../../common/rates.tsp";
import "../../common/mailbox-providers.tsp";
import "../../common/abuse.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** Selectable window for the analytics overview */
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

/** Current contact counts (point-in-time snapshot, not range-scoped) */
model SiteAnalyticsContacts {
  /** All contacts in the workspace */
  total: int32;

  /** Contacts with status = active */
  active: int32;

  /** Contacts with status = unsubscribed */
  unsubscribed: int32;
}

/**
 * The messages sent in the range through every surface, read from the Outbound messages
 * themselves (ADR 0053): what went out and what the provider said became of it. A Workspace that
 * only runs Automations or Transactional sends has its sends here, not in `email`.
 */
model SiteAnalyticsSending {
  /** Messages of Broadcasts sent in the range */
  broadcast: int32;

  /** Messages of Automations sent in the range */
  automation: int32;

  /** Transactional messages sent in the range */
  transactional: int32;

  /** Of all the messages sent in the range, those the provider reported delivered */
  delivered: int32;

  /** Of all the messages sent in the range, those the provider reported bounced */
  bounced: int32;

  /** Of all the messages sent in the range, those a recipient marked as spam */
  complained: int32;
}

/**
 * Email engagement for the tracked Broadcast and Automation messages sent in the selected range
 * (the send cohort; a Transactional message is not in it, and neither is a message sent untracked
 * or whose tracking was withdrawn since, ADR 0120), from delivery logs. Each message counts once,
 * not each person. Opens/clicks are the first human open/click stamped on the message and are
 * counted among that cohort, so the counts reconcile and the rates stay in [0,1]. The untracked
 * messages are counted beside it.
 */
model SiteAnalyticsEmail {
  /** Tracked messages sent within the range: the rates' denominator */
  sentCount: int32;

  /** Tracked messages sent in the range that were opened */
  openedCount: OpenCount;

  /** Tracked messages sent in the range with a machine open, or null when the first Report day predates Event retention. Machine opens enter no rate. */
  machineOpenedCount: OpenCount | null;

  /** Event retention in whole days, 0 when Events are kept forever */
  eventsRetentionDays: int32;

  /** Tracked messages sent in the range that were clicked */
  clickedCount: int32;

  /** Broadcast and Automation messages sent in the range that are not tracked: sent untracked, or whose tracking was withdrawn since. They are in no rate. */
  untrackedCount: int32;

  /** Opened ÷ sent (0–1) */
  openRate: OpenRate;

  /** Clicked ÷ sent (0–1) */
  clickRate: float32;

  /** Clicked ÷ opened (0–1) */
  clickToOpenRate: OpenRate;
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

/**
 * One Report day of the cohort (ADR 0057), zero-filled across the range. Opened/clicked
 * count the tracked messages sent that day that were later opened/clicked.
 */
model SiteAnalyticsPoint {
  /** The Report day, `YYYY-MM-DD` in the Workspace time zone */
  date: string;

  /** Tracked messages sent that day */
  sent: int32;

  /** Tracked messages sent that day that were opened */
  opened: OpenCount;

  /** Tracked messages sent that day that were clicked */
  clicked: int32;

  /** Broadcast and Automation messages sent that day that are not tracked */
  untracked: int32;
}

/** The Complaint and Bounce rates of one Sending domain over a window */
model SiteSendingDomainRates {
  /** Sending domain id */
  sendingDomainId: EntityId;

  /** The domain the rates are for */
  domain: string;

  /** Complaints over deliveries, both to the mailbox providers that report complaints; the rate
   * is null while those deliveries are under the volume floor */
  complaintRate: RateTriple;

  /** The share of the window's deliveries the Complaint rate counts: its deliveries over every
   * delivery; the rate is null when nothing was delivered */
  complaintCoverage: RateTriple;

  /** Hard bounces over sent */
  bounceRate: RateTriple;
}

/** The Sending domains' deliverability over a window: one entry per domain that had sends or
 * deliveries in it, archived ones included (ADR 0049), oldest first. Numbers only: the core
 * sets no limit on them, and holds back only a Complaint rate under its volume floor. */
model SiteAnalyticsDeliverability {
  /** Length of the window, in hours */
  windowHours: int32;

  /** The domains with traffic in the window */
  domains: SiteSendingDomainRates[];
}

/** The Deliverability report: the Sending domains' rates over the range, and beside them the email
 * messages sent in it split by Mailbox provider (ADR 0185), which the overview does not show */
model SiteAnalyticsDeliverabilityReport {
  ...SiteAnalyticsDeliverability;

  /** The email messages sent in the window, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up */
  mailboxProviders: MailboxProviderFigures[];
}

/** The figures of one period of Report days */
model SiteAnalyticsPeriod {
  ...SiteReportPeriod;
  sending: SiteAnalyticsSending;
  email: SiteAnalyticsEmail;

  /** Contacts created in the period */
  newContacts: int32;
}

/** Workspace analytics overview powering the dashboard: the snapshots, and the figures of the range
 * with those of the period just before it to compare with */
model SiteAnalyticsOverview {
  contacts: SiteAnalyticsContacts;
  automations: SiteAnalyticsAutomations;

  /** The range ending today */
  current: SiteAnalyticsPeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsPeriod;

  /** Daily engagement series of the current period, oldest first, one point per day in the range */
  timeseries: SiteAnalyticsPoint[];

  /** The Sending domains' rates over the trailing 24 hours; the range does not change them */
  deliverability: SiteAnalyticsDeliverability;
}

/**
 * One Report day of the New people report: the Contacts created that day by the door they
 * came through, zero-filled across the range.
 */
model SiteNewPeoplePoint {
  /** Report day, YYYY-MM-DD in the Workspace time zone */
  date: string;

  /** Contacts created by hand that day */
  manual: int32;

  /** Contacts created through the API that day */
  api: int32;

  /** Contacts created by the tracker that day */
  tracker: int32;

  /** Contacts created by a CSV import that day */
  `import`: int32;
}

/** New people: Contacts created in the selected range, per Report day and by Contact source */
model SiteNewPeopleReport {
  /** Contacts who signed up within the range: those a CSV import created are in the series, not here */
  total: int32;

  /** One point per Report day in the range, oldest first */
  timeseries: SiteNewPeoplePoint[];
}

/** One Report day of a Channel's Subscribed people, zero-filled across the range */
model SiteAnalyticsSubscribedPoint {
  /** Report day, YYYY-MM-DD in the Workspace time zone */
  date: string;

  /** People who subscribed to the Channel that day: `marketing.confirmed` on email,
   * `sms.confirmed` on SMS, `telegram.bound` and `telegram.resubscribed` on Telegram */
  subscribed: int32;

  /** People who unsubscribed from the Channel that day (`<channel>.unsubscribed`) */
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

  /** Daily flow, oldest first, one point per Report day in the range */
  series: SiteAnalyticsSubscribedPoint[];
}

/** The Subscribed people report, per Channel: there is no number of the people reachable on any
 * Channel */
model SiteAnalyticsSubscribedPeople {
  /** One entry per Channel, in the order email, Telegram, SMS */
  channels: SiteAnalyticsChannelSubscribers[];
}

/** What carried a clicked link: a Broadcast or an Automation */
enum SiteAnalyticsOwnerKind {
  broadcast,
  automation,
}

/** The clicks of one link in the emails of one Broadcast or Automation */
model SiteAnalyticsLinkOwner {
  /** Whether the Broadcast report or the Automation report is the one to open */
  kind: SiteAnalyticsOwnerKind;

  /** The Broadcast's or Automation's id */
  id: EntityId;

  /** The Broadcast's or Automation's name */
  name: string;

  /** Human clicks on the link in its emails during the range */
  clicks: int32;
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

  /** The configured Event retention in whole days (SPHERICON_EVENTS_RETENTION); 0 means Events
   * are kept forever. Clicks are Events, so a range longer than this is counted only over the
   * retained days. */
  eventsRetentionDays: int32;
}

/** Human opens of one weekday and hour of day in the Workspace time zone */
model SiteAnalyticsOpensCell {
  /** ISO weekday: 1 is Monday, 7 is Sunday */
  weekday: int32;

  /** Hour of day, 0-23 */
  hour: int32;

  /** Human opens in that hour of that weekday within the range */
  opens: OpenCount;
}

/** Opens by hour report: a cell for every weekday and hour, Monday 00:00 first; machine opens are left out */
model SiteAnalyticsOpensByHour {
  cells: SiteAnalyticsOpensCell[];

  /** Human opens in the range */
  opens: OpenCount;
}

/** One action of the Events report */
model SiteAnalyticsEventAction {
  /** The Event action, reserved `email.*` or tracked by the customer */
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
}

/** One Report day of the Workspace's revenue (ADR 0064): the sum of the Movements of the Orders
 * counted in the Reporting currency that fell on that day in the Workspace time zone. A day
 * with none is there with zeros. */
model SiteRevenuePoint {
  /** The Report day, `YYYY-MM-DD` in the Workspace time zone */
  date: string;

  /** The net change of revenue that day, in the minor unit of the Reporting currency (cents
   * for USD, whole yen for JPY); a refund makes it negative */
  amount: int64;

  /** Orders completed that day */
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
}

/** The part of a period's credited revenue whose credited click was on one Channel (ADR 0211) */
model SiteAnalyticsChannelCredit {
  /** The Channel of the clicked message the Orders are credited to */
  channel: SiteAnalyticsChannel;

  /** The sum of the Movements of the Orders credited through a click on the Channel, in the minor
   * unit of the Reporting currency */
  credited: int64;

  /** Orders completed in the period that are credited through a click on the Channel */
  creditedOrders: int32;
}

/** The revenue of one period of Report days, in the Reporting currency */
model SiteAnalyticsRevenuePeriod {
  ...SiteReportPeriod;

  /** Revenue over the period, in the minor unit of the Reporting currency */
  total: int64;

  /** The part of `total` credited to messages (ADR 0064): the sum of the Movements of the Orders
   * credited to a Broadcast or an Automation, in the minor unit of the Reporting currency.
   * `total` minus `credited` is the revenue of unattributed Orders. */
  credited: int64;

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
 * currency. Until the first Order Completed sets that currency, or an Owner or Admin chooses it,
 * `reportingCurrency` is null and every figure is zero. */
model SiteAnalyticsRevenue {
  /** The Reporting currency, null until the first Order or an Owner or Admin sets it */
  reportingCurrency: CurrencyCode | null;

  /** When the Workspace's first Order was completed, in any currency and whatever the range; null
   * while it has sent none. A Reporting currency chosen before any Order leaves it null. */
  firstOrderAt: Timestamp | null;

  /** The range ending today */
  current: SiteAnalyticsRevenuePeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsRevenuePeriod;

  /** One point per Report day of the current period, oldest first, zero-filled */
  series: SiteRevenuePoint[];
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
    @query range?: SiteAnalyticsRange,
  ): SiteAnalyticsOverview | Problem;

  /** Revenue of the Workspace's Orders over the range, in its Reporting currency (ADR 0064).
   * Open to every member. */
  @get
  @route("/revenue")
  @requiresPermissions(#[])
  op revenue(
    @path workspaceId: EntityId,

    /** Window to sum over (defaults to 30d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`30d`,
  ): SiteAnalyticsRevenue | Problem;

  /** New people report: Contacts created per Report day, split by Contact source */
  @get
  @route("/new-people")
  @requiresPermissions(#[])
  op newPeople(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange,
  ): SiteNewPeopleReport | Problem;

  /** Subscribed people report, per Channel: who subscribed and unsubscribed per Report day, and how many are subscribed now */
  @get
  @route("/subscribed-people")
  @requiresPermissions(#[])
  op subscribedPeople(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange,
  ): SiteAnalyticsSubscribedPeople | Problem;

  /** Clicks by link over the whole workspace, split by the Broadcast or Automation that carried each link */
  @get
  @route("/clicks-by-link")
  @requiresPermissions(#[])
  op clicksByLink(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange,
  ): SiteAnalyticsClicksByLink | Problem;

  /** Human opens by hour of day and day of week in the Workspace time zone */
  @get
  @route("/opens-by-hour")
  @requiresPermissions(#[])
  op opensByHour(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange,
  ): SiteAnalyticsOpensByHour | Problem;

  /** Deliverability report: the Complaint and Bounce rates of each Sending domain over the range */
  @get
  @route("/deliverability")
  @requiresPermissions(#[])
  op deliverability(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange,
  ): SiteAnalyticsDeliverabilityReport | Problem;

  /** Events in the range, grouped by action */
  @get
  @route("/events")
  @requiresPermissions(#[])
  op events(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange,
  ): SiteAnalyticsEvents | Problem;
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
  @route("/recent-activity")
  @requiresPermissions(#[])
  op recentActivity(@path workspaceId: EntityId, @query day?: string):
    | SiteRecentActivity
    | Problem;
}

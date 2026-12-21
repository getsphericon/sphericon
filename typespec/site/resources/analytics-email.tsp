using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * The emails sent in one period of Report days. A confirmation email is no surface of the
 * Workspace's and is in no figure but bounced and complained, which count every email. Opens are counted among the send cohort, from the first human
 * open stamped on each message, so opened never exceeds tracked and every rate is within [0, 1].
 */
model SiteAnalyticsEmailPeriod {
  ...SiteReportPeriod;

  /** Emails sent in the period, through every surface */
  sent: int32;

  /** Messages handed to the provider in the period whose answer never came (ADR 0245): in no other figure, never sent again */
  unconfirmed: int32;

  /** The emails sent, by surface */
  surfaces: SiteAnalyticsSurfaces;

  /** The tracked emails and their clicks */
  cohort: SiteAnalyticsClickCohort;

  /** Tracked emails sent in the period that were opened */
  opened: OpenCount;

  /** Tracked emails sent in the period with a machine open. Machine opens enter no rate. */
  machineOpened: OpenCount;

  /** Opened ÷ tracked (0–1) */
  openRate: OpenRate;

  /** Clicked ÷ opened (0–1) */
  clickToOpenRate: OpenRate;

  /** Emails sent in the period the provider reported bounced, confirmation emails included */
  bounced: int32;

  /** Emails sent in the period a recipient marked as spam, confirmation emails included */
  complained: int32;
}

/** One Report day of the emails sent on it, zero-filled across the range */
model SiteAnalyticsEmailPoint {
  /** The Report day, `YYYY-MM-DD` in the Workspace time zone */
  date: string;

  /** Emails sent that day, through every surface */
  sent: int32;

  /** Tracked emails sent that day that were opened */
  opened: OpenCount;

  /** Tracked emails sent that day that were clicked */
  clicked: int32;
}

/** The email report: the range ending today, the period just before it, and the range by Report day */
model SiteAnalyticsEmailReport {
  /** The range ending today */
  current: SiteAnalyticsEmailPeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsEmailPeriod;

  /** One point per Report day of the range, oldest first */
  timeseries: SiteAnalyticsEmailPoint[];
}

/** The Complaint, Bounce and sender rejection rates of one Sending domain over a window */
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

  /** Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving side
   * refused because of the sender or the message, not the address. They are in no Bounce rate. The
   * rate is null only when nothing was sent. */
  senderRejectionRate: RateTriple;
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
 * messages sent in it split by Mailbox provider (ADR 0185) */
model SiteAnalyticsDeliverabilityReport {
  ...SiteAnalyticsDeliverability;

  /** The email messages sent in the window, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up */
  mailboxProviders: MailboxProviderFigures[];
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

namespace SiteAnalytics {
  /** The email report: what the Workspace's emails did over the range */
  @get
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/email")
  @requiresPermissions(#[])
  op emailReport(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,
  ): SiteAnalyticsEmailReport | SiteErrorResponse;

  /** A page of the email report: human opens by hour of day and day of week in the Workspace time zone */
  @get
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/email/opens-by-hour")
  @requiresPermissions(#[])
  op opensByHour(
    @path workspaceId: EntityId,

    /** Window to aggregate over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,
  ): SiteAnalyticsOpensByHour | SiteErrorResponse;

  /** A page of the email report: the Complaint and Bounce rates of each Sending domain over the range, and the emails sent in it by Mailbox provider */
  @get
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/email/deliverability")
  @requiresPermissions(#[])
  op deliverability(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,
  ): SiteAnalyticsDeliverabilityReport | SiteErrorResponse;
}

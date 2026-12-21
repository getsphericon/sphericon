using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * The Telegram messages sent in one period of Report days. Telegram reports no delivery and no
 * open, so the period has no delivered, failed or opened figure.
 */
model SiteAnalyticsTelegramPeriod {
  ...SiteReportPeriod;

  /** Telegram messages sent in the period, through every surface */
  sent: int32;

  /** Messages handed to the provider in the period whose answer never came (ADR 0245): in no other figure, never sent again */
  unconfirmed: int32;

  /** The messages sent, by surface */
  surfaces: SiteAnalyticsSurfaces;

  /** The tracked messages and their clicks */
  cohort: SiteAnalyticsClickCohort;

  /** People who left the Workspace's Telegram messages in the period */
  unsubscribed: int32;

  /** Telegram messages received from people in the period */
  received: int32;
}

/** One Report day of the Telegram messages sent on it, zero-filled across the range */
model SiteAnalyticsTelegramPoint {
  /** The Report day, `YYYY-MM-DD` in the Workspace time zone */
  date: string;

  /** Telegram messages sent that day, through every surface */
  sent: int32;

  /** Tracked Telegram messages sent that day that were clicked */
  clicked: int32;
}

/** The Telegram report: the range ending today, the period just before it, and the range by Report day */
model SiteAnalyticsTelegramReport {
  /** The range ending today */
  current: SiteAnalyticsTelegramPeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsTelegramPeriod;

  /** One point per Report day of the range, oldest first */
  timeseries: SiteAnalyticsTelegramPoint[];
}

namespace SiteAnalytics {
  /** The Telegram report: what the Workspace's Telegram messages did over the range */
  @get
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/telegram")
  @requiresPermissions(#[])
  op telegramReport(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,
  ): SiteAnalyticsTelegramReport | SiteErrorResponse;
}

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** The undelivered texts of one code their provider reported */
model SiteAnalyticsUndeliveredCode {
  /** The provider's error code stored with the undelivered stamp, or null when it reported none */
  code: string | null;

  /** Undelivered texts sent in the period with that code */
  messages: int32;
}

/**
 * The texts sent in one period of Report days. Delivered and undelivered are the final delivery
 * stamps of those texts; SMS has no opens, bounces or complaints.
 */
model SiteAnalyticsSmsPeriod {
  ...SiteReportPeriod;

  /** Texts sent in the period, through every surface */
  sent: int32;

  /** Messages handed to the provider in the period whose answer never came (ADR 0245): in no other figure, never sent again */
  unconfirmed: int32;

  /** The texts sent, by surface */
  surfaces: SiteAnalyticsSurfaces;

  /** The tracked texts and their clicks */
  cohort: SiteAnalyticsClickCohort;

  /** Texts sent in the period the provider reported delivered */
  delivered: int32;

  /** Texts sent in the period the provider reported undelivered */
  undelivered: int32;

  /** Undelivered ÷ sent (0–1) */
  undeliveredRate: float32;

  /** The undelivered texts split by their code, the most texts first, then by code, the texts with no code last */
  undeliveredCodes: SiteAnalyticsUndeliveredCode[];

  /** People who stopped texts from the Workspace in the period, by STOP or otherwise */
  unsubscribed: int32;

  /** Texts received from people in the period */
  received: int32;
}

/** One Report day of the texts sent on it, zero-filled across the range */
model SiteAnalyticsSmsPoint {
  /** The Report day, `YYYY-MM-DD` in the Workspace time zone */
  date: string;

  /** Texts sent that day, through every surface */
  sent: int32;

  /** Tracked texts sent that day that were clicked */
  clicked: int32;

  /** Texts sent that day the provider reported undelivered */
  undelivered: int32;
}

/** The SMS report: the range ending today, the period just before it, and the range by Report day */
model SiteAnalyticsSmsReport {
  /** The range ending today */
  current: SiteAnalyticsSmsPeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsSmsPeriod;

  /** One point per Report day of the range, oldest first */
  timeseries: SiteAnalyticsSmsPoint[];
}

namespace SiteAnalytics {
  /** The SMS report: what the Workspace's texts did over the range */
  @get
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/sms")
  @requiresPermissions(#[])
  op smsReport(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,
  ): SiteAnalyticsSmsReport | SiteErrorResponse;
}

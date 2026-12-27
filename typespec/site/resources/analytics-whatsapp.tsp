using TypeSpec.Http;

namespace Sphericon;

/**
 * The WhatsApp messages sent in one period of Report days. Delivered, read and undelivered are of
 * those messages; a read is no open, and a person can switch read receipts off, so a message without
 * one is not unread.
 */
model SiteAnalyticsWhatsAppPeriod {
  ...SiteReportPeriod;

  /** WhatsApp messages sent in the period, through every surface */
  sent: int32;

  /** Messages handed to the provider in the period whose answer never came (ADR 0245): in no other figure, never sent again */
  unconfirmed: int32;

  /** The messages sent, by surface */
  surfaces: SiteAnalyticsSurfaces;

  /** The tracked messages and their clicks */
  cohort: SiteAnalyticsClickCohort;

  /** Messages sent in the period that Meta reported delivered, or that were read with no delivery report */
  delivered: int32;

  /** Messages sent in the period that were read */
  read: int32;

  /** Messages sent in the period that Meta reported undelivered */
  undelivered: int32;

  /** Undelivered ÷ sent (0–1) */
  undeliveredRate: float32;

  /** The undelivered messages split by their code, the most messages first, then by code, those with no code last */
  undeliveredCodes: SiteAnalyticsUndeliveredCode[];

  /** Messages that failed to send, of the day their send was taken up: in no other figure */
  failed: int32;

  /** Messages skipped at send time, of the day their send was taken up: in no other figure */
  skipped: int32;

  /** People who stopped WhatsApp messages from the Workspace in the period */
  unsubscribed: int32;

  /** WhatsApp messages received from people in the period */
  received: int32;
}

/** One step of the WhatsApp messages sent in it, zero-filled across the range */
model SiteAnalyticsWhatsAppPoint {
  ...SiteReportStep;

  /** WhatsApp messages sent in it, through every surface */
  sent: int32;

  /** Tracked WhatsApp messages sent in it that were clicked */
  clicked: int32;

  /** WhatsApp messages sent in it that Meta reported undelivered */
  undelivered: int32;
}

/** The WhatsApp report: the period asked for, the period just before it, and the range by step */
model SiteAnalyticsWhatsAppReport {
  /** The period asked for */
  current: SiteAnalyticsWhatsAppPeriod;

  /** As many Report days just before it */
  previous: SiteAnalyticsWhatsAppPeriod;

  /** One point per step of the range, oldest first */
  timeseries: SiteAnalyticsWhatsAppPoint[];
}

namespace SiteAnalytics {
  /** The WhatsApp report: what the Workspace's WhatsApp messages did over the range */
  @get
  // A report or list computed from stored data: a noun with no id, so there is nothing to `@key`.
  @route("/whatsapp")
  @requiresPermissions(#[])
  op whatsAppReport(
    @path workspaceId: EntityId,

    /** Window to report over (defaults to 7d) */
    @query range?: SiteAnalyticsRange = SiteAnalyticsRange.`7d`,

    ...SiteReportDates,
  ): SiteAnalyticsWhatsAppReport | SiteErrorResponse;
}

// The deliverability warning (ADR 0273): /site and the Staff console show the same.

namespace Sphericon;

/** The metric of a Sending domain that is over a limit of the deliverability warning */
enum AbuseMetric {
  complaint,
  bounce,
}

/** A Sending domain over a limit of the deliverability warning (ADR 0273): at least 10 hard
 * bounces that are at least 5% of what it sent, or a Complaint rate of 0.1% where it is defined,
 * over the last 7 days. Computed live, never stored. */
model AbuseWarning {
  /** The Sending domain over the limit */
  domain: string;

  /** Which rate is over */
  metric: AbuseMetric;

  /** The rate, 0–1 */
  rate: float64;

  /** The hard bounces, or the complaints, behind the rate */
  count: int32;

  /** What the rate is over: the messages sent, or the deliveries to the Mailbox providers that
   * report complaints */
  total: int32;
}

/** The hard bounces behind a Broadcast held for them (ADR 0269), as they stand when it is read */
model AttentionBounces {
  /** The Broadcast's messages that bounced hard */
  hardBounces: int32;

  /** The messages the Broadcast has sent */
  sent: int32;

  /** The Recipients not sent to yet */
  left: int32;
}

/** Counts for an SMS broadcast held for content refusals (ADR 0290). */
model AttentionContentRefusals {
  /** Distinct texts refused for their content, at send time or in a delivery report */
  refused: int32;

  /** Texts accepted by the provider */
  sent: int32;

  /** Pending recipients */
  left: int32;
}

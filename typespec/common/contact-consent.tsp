// A Contact's consent on every Channel (ADR 0141, ADR 0213): one read that /site and /api answer
// alike, from the consent rows, Send eligibility's Channel state and the consent Events.

namespace Sphericon;

/** The Confirmation a Destination holds (ADR 0077): when and how it consented, with the evidence an imported one carries */
model DestinationConfirmation {
  /** How the consent was obtained */
  provenance: ConfirmationProvenance;

  /** The consent wording the person was shown, as an import or the API brought it; null when the Confirmation carries no evidence */
  @untrusted
  wording: string | null;

  /** Where the consent was collected, as an import or the API brought it; null when the Confirmation carries no evidence */
  @untrusted
  source: string | null;

  /** The brand the person agreed to hear from, as an import or the API brought it; null when the Confirmation carries no evidence */
  @untrusted
  brand: string | null;

  /** When the person consented */
  confirmedAt: Timestamp;
}

/** The Suppression standing on a Destination: why, and since when */
model DestinationSuppression {
  /** Why the Destination is suppressed */
  reason: SuppressionReason;

  /** When the Suppression was made */
  suppressedAt: Timestamp;
}

/** The message an opt-out answered, by its Broadcast or its Automation */
model OptOutMessage {
  /** The Broadcast whose message the person answered; null when the message was an Automation's */
  broadcastId: EntityId | null;

  /** The Automation whose message the person answered; null when the message was a Broadcast's */
  automationId: EntityId | null;
}

/** An opt-out that stands on a Destination: the Sending source the person left, when, how, and the message it answered */
model StandingOptOut {
  /** The Sending source opted out of */
  sendingSource: SendingSource;

  /** When the person opted out */
  optedOutAt: Timestamp;

  /** How the person stopped; null on an opt-out recorded before the way was kept */
  via: OptOutVia | null;

  /** The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named */
  message: OptOutMessage | null;
}

/** A Contact's consent on one Channel it has a Destination on */
model ChannelConsent {
  /** The Channel */
  channel: ChannelStateChannel;

  /** The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best */
  destination: string;

  /** The Destination's standing as a Broadcast meets it */
  state: ChannelState;

  /** The Destination's Confirmation; null when it holds none */
  confirmation: DestinationConfirmation | null;

  /** The Suppression standing on the Destination; null when none stands */
  suppression: DestinationSuppression | null;

  /** Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive` */
  optOuts: StandingOptOut[];

  /** The Engagement tracking consent of each of the Contact's Destinations on the Channel: on `telegram` the Telegram user of each of its chats */
  engagementTracking: EngagementTrackingConsent[];
}

/** A Contact's consent on every Channel it has a Destination on */
model ContactConsent {
  /** One entry per Channel the Contact has a Destination on, in the order email, sms, telegram; empty when it has none */
  channels: ChannelConsent[];
}

// A Contact's consent on every Channel (ADR 0141, ADR 0213): one read that /ui and /api answer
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

  /** Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures */
  captured: boolean;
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

  /** Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other */
  returnedByCapture: boolean;
}

/** What a fact of a Destination's Consent history is (ADR 0141): a Confirmation given, an opt-out of a Sending source, a return to one, a Suppression made or lifted, and an Engagement tracking consent granted or denied */
enum ConsentHistoryKind {
  confirmed,
  opted_out,
  returned,
  suppressed,
  suppression_lifted,
  tracking_granted,
  tracking_denied,
}

/** One fact of a Destination's Consent history, at the time it occurred. The fields beside the kind are set on the kinds they describe and null on the rest */
model ConsentHistoryEntry {
  /** What the fact is */
  kind: ConsentHistoryKind;

  /** When it occurred */
  occurredAt: Timestamp;

  /** An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect */
  changedNothing: boolean;

  /** How a Confirmation was obtained; null on every other kind */
  provenance: ConfirmationProvenance | null;

  /** Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say */
  liftedRefusal: boolean | null;

  /** The consent wording a Confirmation's evidence carries, as an import or the API brought it; null without one */
  @untrusted
  wording: string | null;

  /** Where a Confirmation's consent was collected, as an import or the API brought it; null without one */
  @untrusted
  source: string | null;

  /** The brand a Confirmation's evidence names, as an import or the API brought it; null without one */
  @untrusted
  brand: string | null;

  /** The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which */
  sendingSource: SendingSource | null;

  /** How the person stopped, on an opt-out; on a return `api` where the customer's server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say */
  via: OptOutVia | null;

  /** How the opt-out was lifted, if the Event records a return origin */
  returnVia: ConsentReturnVia | null;

  /** The message whose link or button an opt-out used; null when it names none */
  message: OptOutMessage | null;

  /** Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind */
  suppressionReason: SuppressionReason | null;

  /** Who recorded an Engagement tracking consent; null on every other kind */
  trackingProvenance: EngagementTrackingProvenance | null;

  /** Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact */
  captured: boolean;
}

/** The Consent history of one Destination of the Contact's on a Channel, current or past */
model DestinationConsentHistory {
  /** The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names */
  destination: string | null;

  /** Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped */
  current: boolean;

  /** The Destination's facts in the order they occurred */
  entries: ConsentHistoryEntry[];
}

/** A Contact's consent on one Channel it has, or had, a Destination on */
model ChannelConsent {
  /** The Channel */
  channel: ChannelStateChannel;

  /** The Destination: the lower-cased email address on `email`, the number in E.164 on `sms`, on `telegram` the Telegram user id of the chat that fares best; null when the Contact has none on the Channel now and only its history is read */
  destination: string | null;

  /** The Destination's standing as a Broadcast meets it; `none` on an entry of history only */
  state: ChannelState;

  /** The Destination's Confirmation; null when it holds none */
  confirmation: DestinationConfirmation | null;

  /** The Suppression standing on the Destination; null when none stands */
  suppression: DestinationSuppression | null;

  /** Every opt-out that stands on the Destination, one per Sending source, whatever the state: an opt-out of one Automation is listed though the state reads `may_receive` */
  optOuts: StandingOptOut[];

  /** The opt-out that puts the Destination in `opted_out`: of `everything`, else of `broadcasts`; null in every other state */
  optedOutBy: StandingOptOut | null;

  /** The Engagement tracking consent of each of the Contact's Destinations on the Channel: on `telegram` the Telegram user of each of its chats */
  engagementTracking: EngagementTrackingConsent[];

  /** The Consent history of each Destination whose consent rows or consent Events name it, the current one first, then past ones by their latest fact */
  history: DestinationConsentHistory[];
}

/** An Automation the consent read names, archived or not */
model ConsentAutomation {
  /** The Automation */
  id: EntityId;

  /** Its name */
  name: string;
}

/** A Connection the consent read names, deleted or not */
model ConsentConnection {
  /** The Connection */
  id: EntityId;

  /** Its name */
  name: string;
}

/** A Topic the consent read names, archived or not */
model ConsentTopic {
  /** The Topic */
  id: EntityId;

  /** Its name */
  name: string;
}

/** A Broadcast the consent read names, archived or not */
model ConsentBroadcast {
  /** The Broadcast */
  id: EntityId;

  /** Its name */
  name: string;

  /** The Channel it sends on */
  channel: BroadcastChannel;
}

/** A Contact's consent on every Channel it has, or had, a Destination on */
@example(#{
  channels: #[
    #{
      channel: ChannelStateChannel.email,
      destination: "ann@example.com",
      state: ChannelState.may_receive,
      confirmation: #{
        provenance: ConfirmationProvenance.double_opt_in,
        wording: null,
        source: null,
        brand: null,
        confirmedAt: "2026-03-14T09:30:00Z",
        captured: false,
      },
      suppression: null,
      optOuts: #[],
      optedOutBy: null,
      engagementTracking: #[],
      history: #[],
    }
  ],
  automations: #[],
  broadcasts: #[],
  topics: #[],
  emailVerifiedThrough: null,
})
model ContactConsent {
  /** One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history */
  channels: ChannelConsent[];

  /** Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each */
  automations: ConsentAutomation[];

  /** Every Broadcast a message of the read names, by id */
  broadcasts: ConsentBroadcast[];

  /** Every Topic a Sending source of the read names, by id, with the name it has now */
  topics: ConsentTopic[];

  /** The Connection the verified email address rests on, when an Owner or Admin vouched for the subscribers of its service (ADR 0428); null otherwise. It is no consent */
  emailVerifiedThrough: ConsentConnection | null;
}

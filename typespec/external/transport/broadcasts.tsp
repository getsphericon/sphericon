// The Broadcast write bodies, its content and send state: /ui and /api take and show the same.

namespace Sphericon;

/** Where a Broadcast is in its sending */
enum BroadcastSendState {
  draft,
  scheduled,
  sending,
  sent,
  failed,

  /** Cancelled while sending (ADR 0150): final, its Recipients without a message were never sent */
  cancelled,
}

/** The Channel a Broadcast sends on, fixed when it is created (ADR 0080) */
enum BroadcastChannel {
  ...ConsentChannel,
}

/**
 * The content of an Email Broadcast's Variant (ADR 0078, ADR 0152). On create an omitted field takes its default; on
 * update an omitted field keeps its value and null clears it.
 */
model EmailBroadcastVariantInput {
  /** The Channel the content is for: the Broadcast's own, which an update cannot change */
  channel: "email";

  /** Email subject line */
  subject?: string;

  /** The line an inbox shows after the subject; empty for none. Omitted on create is none, on update keeps the stored one. */
  previewText?: PreviewText;

  /** The message's style; omitted on create takes the Workspace's Brand kit, on update keeps the stored one */
  style?: MessageStyleInput;

  /** Sender display name; null or omitted on create means the integration's default, null on update goes back to it */
  fromName?: string | null;

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. Omitted on update keeps the stored one. */
  doc?: EmailBlock[];
}

/**
 * The content of a Telegram Broadcast's Variant (ADR 0078, ADR 0152), the same Message content as a Telegram step. On
 * create an omitted field takes its default (an empty text, no image, no buttons, the link preview
 * on, no unsubscribe button); on update an omitted field keeps its value.
 */
model TelegramBroadcastVariantInput {
  /** The Channel the content is for: the Broadcast's own, which an update cannot change */
  channel: "telegram";

  /** The message text in Telegram's HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one). Nothing is appended to it. */
  text?: string;

  /** An https image sent with the message; the text becomes its caption, of at most 1024 characters as written. An empty string removes the image. */
  imageUrl?: string;

  /** Up to 8 link buttons under the message, one per row, in order. An empty list removes them. */
  @maxItems(8)
  buttons?: TelegramButtonInput[];

  /** Whether a link in the text unfolds a preview. On when omitted; no effect with an image. */
  linkPreview?: boolean;

  /** The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out. An empty string removes the button. */
  @maxLength(64)
  unsubscribeButton?: string;
}

/**
 * The content of an SMS Broadcast's Variant (ADR 0078, ADR 0152), the same Message content as an SMS step. On create an
 * omitted field takes its default (an empty text, link tracking on); on update an omitted field
 * keeps its value.
 */
model SmsBroadcastVariantInput {
  /** The Channel the content is for: the Broadcast's own, which an update cannot change */
  channel: "sms";

  /** The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on. */
  text?: string;

  /** Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083). On when omitted. */
  linkTracking?: boolean;
}

/** The content of a WhatsApp Broadcast's Variant: a template and its values. Omitted on create is none yet, which Schedule refuses; omitted on update keeps it */
model WhatsAppBroadcastVariantInput {
  /** The Channel the content is for: the Broadcast's own */
  channel: "whatsapp";

  /** The template and the values it takes, written whole */
  content?: WhatsAppContent;
}

/** The Variant of a WhatsApp Broadcast as an update writes it */
model UpdateWhatsAppBroadcastVariantInput {
  /** The id of the Variant to write; omitted is the Variant at its place in the list when no Variant names an id, else a new one */
  id?: EntityId;

  ...WhatsAppBroadcastVariantInput;
}

/** A Variant of a WhatsApp Broadcast as stored */
model WhatsAppBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  /** The Channel the content is for */
  channel: "whatsapp";

  /** The template and the values it takes; null while none is chosen */
  content: StoredWhatsAppContent | null;
}

/** The Variant of an email Broadcast as an update writes it: an omitted field keeps its value */
model UpdateEmailBroadcastVariantInput {
  /** The id of the Variant to write; omitted is the Variant at its place in the list when no Variant names an id, else a new one. An id the Broadcast has no Variant of is refused with 400. */
  id?: EntityId;

  ...EmailBroadcastVariantInput;
}

/** The Variant of a Telegram Broadcast as an update writes it: an omitted field keeps its value */
model UpdateTelegramBroadcastVariantInput {
  /** The id of the Variant to write; omitted is the Variant at its place in the list when no Variant names an id, else a new one. An id the Broadcast has no Variant of is refused with 400. */
  id?: EntityId;

  ...TelegramBroadcastVariantInput;
}

/** The Variant of an SMS Broadcast as an update writes it: an omitted field keeps its value */
model UpdateSmsBroadcastVariantInput {
  /** The id of the Variant to write; omitted is the Variant at its place in the list when no Variant names an id, else a new one. An id the Broadcast has no Variant of is refused with 400. */
  id?: EntityId;

  ...SmsBroadcastVariantInput;
}

/** A Variant of an Email Broadcast as stored: Email's content (ADR 0152) */
model EmailBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  /** The Channel the content is for */
  channel: "email";

  /** Email subject line */
  @untrusted
  subject: string;

  /** The line an inbox shows after the subject; empty for none */
  @untrusted
  previewText: string;

  /** The message's style, copied from the Brand kit when the broadcast was made */
  style: MessageStyle;

  /** Sender display name (defaults to the integration's) */
  @untrusted
  fromName: string | null;

  /** HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null */
  @untrusted
  body: string;

  /** The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written */
  @untrusted
  doc: EmailBlock[] | null;
}

/** A Variant of a Telegram Broadcast as stored: Telegram's content (ADR 0152) */
model TelegramBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  /** The Channel the content is for */
  channel: "telegram";

  /** The message text in Telegram's HTML subset, with Liquid merge tags */
  @untrusted
  text: string;

  /** The https image sent with the message, its caption being the text; null for a text message */
  @untrusted
  imageUrl: string | null;

  /** The link buttons under the message, one per row, in order */
  buttons: TelegramButton[];

  /** Whether a link in the text unfolds a preview */
  linkPreview: boolean;

  /** The label of the unsubscribe button under the message; null for none */
  @untrusted
  unsubscribeButton: string | null;
}

/** A Variant of an SMS Broadcast as stored: SMS's content (ADR 0152) */
model SmsBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  /** The Channel the content is for */
  channel: "sms";

  /** The text, plain, with Liquid merge tags */
  @untrusted
  text: string;

  /** Whether each link of the text goes out as a short tracked link */
  linkTracking: boolean;
}

/** A Broadcast scheduled at one moment (ADR 0157) */
model MomentSchedule {
  kind: "moment";

  /** The instant the broadcast sends at */
  at: Timestamp;
}

/** A Broadcast scheduled for a local time in each Recipient's time zone (ADR 0157): every Recipient is sent at the time on the date where it is, in the Contact's time zone, else the Workspace's, else UTC */
model LocalTimeSchedule {
  kind: "localTime";

  /** The date the local time is on */
  date: plainDate;

  /** The local time of day, in whole minutes */
  time: LocalTime;

  /** When the send starts: the moment the time comes in UTC+14, the first time zone to reach it. The plan runs then */
  startsAt: Timestamp;

  /** When the send ends: the moment the time comes in UTC−12, the last time zone to reach it. A send held or paced later ends later */
  endsAt: Timestamp;
}

/** A Broadcast's schedule, by `kind`: the moment it sends at, or the local time it sends at in each Recipient's time zone (ADR 0157) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BroadcastSchedule {
  moment: MomentSchedule,
  localTime: LocalTimeSchedule,
}

/** The moment form of a request's schedule, as an absolute instant */
model MomentScheduleInput {
  kind: "moment";

  /** The instant the broadcast should be sent at */
  at: Timestamp;
}

/** The local-time form of a request's schedule (ADR 0157): a date and a time of day reached in each Recipient's time zone. A time that has already come in UTC+14 is a 409 `local_time_passed` naming the earliest date the time of day can still take */
model LocalTimeScheduleInput {
  kind: "localTime";

  /** The date the local time is on */
  date: plainDate;

  /** The local time of day, in whole minutes */
  time: LocalTime;
}

/** What a request schedules a Broadcast by, by `kind` (ADR 0157) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BroadcastScheduleInput {
  moment: MomentScheduleInput,
  localTime: LocalTimeScheduleInput,
}

/** Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled. */
@example(#{ schedule: #{ kind: "moment", at: "2026-04-01T08:00:00Z" } })
model ScheduleBroadcastInput {
  /** When the broadcast should be sent */
  schedule: BroadcastScheduleInput;
}

/** A Split test's group size against the size needed */
model SplitTestSampleSize {
  /** Test recipients per Variant */
  perVariant: int32;

  /** Messages per Variant needed to see `lift` on the recent click rate (two-sided alpha 0.05, power 0.8); absent without recent clicks */
  needed?: int32;

  /** The relative lift `needed` is for (0–1) */
  lift: float64;
}

/** How the Winner was picked */
enum WinnerVerdict {
  /** By a person */
  picked_by_hand,

  /** At 95% confidence */
  significant,

  /** Below 95% confidence */
  no_significant_winner,
}

/** Picks by */
enum WinnerMetric {
  /** Clicked messages over tracked ones */
  click_rate,

  /** The revenue of the orders credited to a Variant over its tracked messages */
  revenue_per_recipient,
}

/** Percent */
@minValue(10)
@maxValue(100)
scalar SplitTestShare extends int32;

/** Hours */
@minValue(1)
@maxValue(72)
scalar SplitTestHours extends int32;

/** The Variant picked as the Winner of a Split test */
@example(#{ variantId: "bv_01HZX3K8M2Q7V4N9P5R6T1WYAB" })
model PickBroadcastWinnerInput {
  /** A Variant's id */
  variantId: EntityId;
}

/**
 * What one Variant of a Split test did (ADR 0152), counted as the broadcast's own figures are.
 * Recipients of the rest that wait for a Winner belong to no Variant yet.
 */
model BroadcastVariantFigures {
  /** The Variant the figures are of */
  variantId: EntityId;

  ...BroadcastFigures;

  /** Tracked messages that were opened; null on a Channel that cannot tell */
  openedCount: OpenCount | null;

  /** Unique opens over tracked messages sent (0-1); null on a Channel that reports no opens */
  openRate: OpenRate | null;

  /** Orders credited to the broadcast by a click on this Variant, and their net revenue (ADR 0064) */
  revenue: MessageRevenue;

  /** The Variant's attributed revenue over its tracked messages (ADR 0191) */
  revenuePerRecipient: RevenuePerRecipient;

  /** Each Result after a click on this Variant (ADR 0404), in the list's order. No Winner is picked by one */
  @maxItems(20)
  results: WorkspaceResultNamedFigure[];
}

/**
 * The delivery figures every Channel reports of a broadcast, derived from its recipients and their
 * messages: a Broadcast's summary answers them, and each Channel's figures on /ui spread them beside
 * the figures of its own (ADR 0210).
 */
model BroadcastFigures {
  /** Number of recipients the broadcast targets */
  recipientsTotal: int32;

  /** Messages successfully handed to the provider */
  sentCount: int32;

  /** Recipients skipped at send time: no destination any more, or an opt-out that landed after planning */
  skippedCount: int32;

  /** The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount` */
  skippedByReason: SkippedReasonCount[];

  /** The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending */
  waitingByCause: DeferralCauseCount[];

  /** Messages that failed to send */
  failedCount: int32;

  /** Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount` */
  unconfirmedCount: int32;

  /** Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over */
  pendingCount: int32;

  /** Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled. */
  cancelledCount: int32;

  /** Tracked messages that were clicked */
  clickedCount: int32;

  /** Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no click figure, and the tracked messages are the sent count less these. */
  untrackedCount: int32;

  /** Recipients that unsubscribed via this broadcast */
  unsubscribedCount: int32;

  /** Unique clicks ÷ tracked messages sent (0–1) */
  clickRate: float32;

  /** Unsubscribes ÷ messages sent (0–1) */
  unsubscribeRate: float32;

  /** Send failures ÷ recipients targeted (0–1) */
  failureRate: float32;
}

/**
 * How a Local-time schedule spread a broadcast's sending (ADR 0157): when its first and its last
 * recipient were due, and how many are not yet. Every field is empty for a broadcast not scheduled
 * by a local time, and `firstDueAt` and `lastDueAt` until its recipients are frozen at the start.
 */
model BroadcastDue {
  /** When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen */
  firstDueAt: Timestamp | null;

  /** When the last recipient is due; null unless a local-time broadcast has been frozen */
  lastDueAt: Timestamp | null;

  /** The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule */
  notYetDueCount: int32;
}

/** The sender that made a Test send (ADR 0256, ADR 0041) */
enum TestSendSender {
  /** The System sender stood in: the Workspace has no verified Sending domain and its Integration delivers outside */
  system,

  /** The Workspace's own Integration made it, whether it delivered outside or a Test inbox captured it */
  integration,
}

/** What the Test send of an email broadcast did */
@example(#{
  from: "hello@example.com",
  captured: false,
  sender: TestSendSender.integration,
})
model TestSendEmailBroadcastResult {
  /**
   * The From address of the preview: the Workspace's own on a verified Sending domain, or else the
   * System sender, which is not the address Contacts will see (ADR 0041). It is the System
   * sender's address exactly when `sender` is `system`.
   */
  from: EmailAddress;

  /** The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256) */
  sender: TestSendSender;

  /**
   * true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):
   * the preview was captured there, not sent to the address named.
   */
  captured: boolean;
}

/** An example message style, shared by the examples of an email broadcast */
const EXAMPLE_MESSAGE_STYLE: MessageStyle = #{
  backgroundColor: "#f4f4f5",
  textColor: "#18181b",
  accentColor: "#2563eb",
  buttonTextColor: "#ffffff",
  headingFont: "Georgia, serif",
  bodyFont: "Arial, Helvetica, sans-serif",
  buttonRadius: 6,
};

/** An example document of one paragraph, shared by the examples of an email broadcast */
const EXAMPLE_EMAIL_DOC: EmailBlock[] = #[
  #{
    id: "blk-1",
    type: "paragraph",
    props: #{},
    content: #[
      #{ type: "text", text: "Spring sale starts today.", styles: #{} }
    ],
    children: #[],
  }
];

/** The skipped recipients of an example report, every reason of the closed list in its order */
const EXAMPLE_SKIPPED_BY_REASON: SkippedReasonCount[] = #[
  #{ reason: SkippedReason.suppressed, count: 2 },
  #{ reason: SkippedReason.unsubscribed_everything, count: 1 },
  #{ reason: SkippedReason.unsubscribed_source, count: 0 },
  #{ reason: SkippedReason.control_group, count: 0 },
  #{ reason: SkippedReason.no_confirmation, count: 0 },
  #{ reason: SkippedReason.address_not_verified, count: 0 },
  #{ reason: SkippedReason.no_destination, count: 0 },
  #{ reason: SkippedReason.contact_erased, count: 0 },
  #{ reason: SkippedReason.no_local_time, count: 0 },
  #{ reason: SkippedReason.frequency_cap, count: 0 }
];

/** The waiting recipients of an example report, every cause of the closed list in its order */
const EXAMPLE_WAITING_BY_CAUSE: DeferralCauseCount[] = #[
  #{ cause: DeferralCause.provider_limit, count: 0 },
  #{ cause: DeferralCause.send_cap, count: 0 },
  #{ cause: DeferralCause.provider, count: 0 },
  #{ cause: DeferralCause.sending_window, count: 0 },
  #{ cause: DeferralCause.frequency_cap, count: 0 }
];

/** The delivery figures of an example sent broadcast */
const EXAMPLE_BROADCAST_FIGURES: BroadcastFigures = #{
  recipientsTotal: 1200,
  sentCount: 1197,
  skippedCount: 3,
  skippedByReason: EXAMPLE_SKIPPED_BY_REASON,
  waitingByCause: EXAMPLE_WAITING_BY_CAUSE,
  failedCount: 0,
  unconfirmedCount: 0,
  pendingCount: 0,
  cancelledCount: 0,
  clickedCount: 140,
  untrackedCount: 0,
  unsubscribedCount: 4,
  clickRate: 0.117,
  unsubscribeRate: 0.0033,
  failureRate: 0,
};

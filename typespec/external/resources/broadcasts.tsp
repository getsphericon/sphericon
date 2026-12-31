import "../transport/mailbox-providers.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The start a review is asked about (ADR 0272) */
model ReviewPlannedStart {
  /** The instant the broadcast is planned to start at: the Send cap and the Provider limit are judged at it, and the scheduled broadcasts that start earlier count. Absent judges a draft now and a scheduled broadcast at its own time; a time in the past counts as now. A local-time schedule starts when its date and time come at the offset +14:00 */
  @query at?: Timestamp;
}

/** One reason Schedule and Send would refuse a broadcast now (ADR 0272): the code, the message and the field at fault they refuse with */
@example(#{
  code: ProblemCode.unverifiedFrom,
  message: "from email must be on a verified sending domain: news@example.com",
  field: "/fromEmail",
})
model ReviewRefusal {
  /** The code Schedule refuses with */
  code: ProblemCode;

  /** What is wrong, as Schedule words it */
  message: string;

  /** A JSON Pointer (RFC 6901) to the field of the broadcast's body at fault; absent when the refusal is about no one field */
  field?: string;
}

/** What a person approves when they schedule or send a broadcast (ADR 0132, ADR 0272): who wrote it since it was last scheduled or sent, who last changed its segment, how many recipients it would take and every reason Schedule would refuse it now. It is answered for any broadcast that can be read, ready or not, and sends nothing. */
@example(#{
  revision: 4,
  authors: #[
    #{
      kind: AuthorKind.user,
      user: #{ id: "us_01HZX3K8M2Q7V4N9P5R6T1WYAD", name: "Ann Lee" },
      firstWriteAt: "2026-03-14T09:30:00Z",
      lastWriteAt: "2026-03-19T16:00:00Z",
    }
  ],
  segmentAuthor: #{
    kind: AuthorKind.user,
    user: #{ id: "us_01HZX3K8M2Q7V4N9P5R6T1WYAD", name: "Ann Lee" },
    firstWriteAt: "2026-03-14T09:30:00Z",
    lastWriteAt: "2026-03-14T09:40:00Z",
  },
  hosts: #[#{ host: "example.com", new: false, uses: #[HostUse.link] }],
  recipients: 1204,
  refusals: #[],
  warnings: #[],
})
model BroadcastReview {
  /** The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve */
  revision: Revision;

  /** Every author of a change to the broadcast since it was last scheduled or sent, earliest first */
  authors: Author[];

  /** Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment */
  segmentAuthor?: Author;

  /** The version of the segment `recipients` was counted on, the one Schedule would pin (ADR 0316): absent while no segment is chosen */
  segmentVersion?: VersionNumber;

  /** Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient */
  hosts: ReviewHost[];

  /** The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted */
  recipients?: int32;

  /** Of `recipients`, how many the test share of a Split test would take; absent for a broadcast that is no Split test */
  testRecipients?: int32;

  /** How many contacts of the segment are left out of `recipients` for one reason alone: their email address is not a Verified address (ADR 0428). A contact left out for an earlier reason, such as an opt-out, is not in it. Absent when nobody is, and on a channel other than email */
  leftOutUnverified?: int32;

  /** The size of a Split test's groups; absent for a broadcast that is no Split test or has no countable audience */
  sampleSize?: SplitTestSampleSize;

  /** Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready */
  refusals: ReviewRefusal[];

  /** Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap or the Provider limit, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap, the Provider limit and the Variants of a Split test */
  warnings: ReviewWarning[];
}

/** Where a broadcast is in its lifecycle: what its summary and its resource show of it */
model BroadcastLifecycle {
  /** Where the broadcast is in its sending. Broadcasts created here are always drafts. */
  sendState: BroadcastSendState;

  /** The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one */
  segmentVersion: VersionNumber | null;

  /** When the broadcast is scheduled to send, or null while it is not scheduled */
  schedule: BroadcastSchedule | null;

  /** The percent of the audience that receives the test share; null for a broadcast that was never a Split test */
  testShare: int32 | null;

  /** What the Split test's Winner is picked by; null for a broadcast that was never a Split test */
  winnerMetric: WinnerMetric | null;

  /** How many hours the test window stays open; null for a broadcast that was never a Split test */
  testDuration: int32 | null;

  /** When the Split test's window ends: the test duration after the last message of the test share went out. Null until it did, and for a broadcast that is no Split test */
  testEndsAt: Timestamp | null;

  /** The Variant picked as the Winner of the Split test; null while none is */
  winnerVariantId: EntityId | null;

  /** How it was picked, read once; null while no Winner is */
  winnerVerdict: WinnerVerdict | null;

  /** When the broadcast finished sending */
  sentAt: Timestamp | null;

  /** When the broadcast failed */
  failedAt: Timestamp | null;

  /** When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived. */
  archivedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/**
 * A broadcast of any Channel, as the list, its shared read and every operation every Channel shares
 * answer it (ADR 0210): its Channel, its lifecycle and the figures every Channel reports, without
 * its content, which `GET /<channel>-broadcasts/{broadcastId}` answers.
 */
@resource("broadcasts")
@segment("broadcasts")
@example(EXAMPLE_BROADCAST_SUMMARY)
model BroadcastSummary {
  /** Unique identifier */
  @key("broadcastId")
  id: EntityId;

  /** Internal broadcast name */
  name: string;

  /** The Channel the broadcast sends on, fixed when it was created */
  channel: BroadcastChannel;

  /** Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0149). Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment's own, current one (ADR 0316): a rename shows at once. */
  segment: SegmentRef | null;

  /** The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content. */
  topicId: EntityId | null;

  ...BroadcastLifecycle;

  /** Why sending is currently held, when it is */
  holdReason: HoldReason | null;

  /** The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316). */
  recipients?: int32;

  /** Of `recipients`, how many the test share of a Split test would take; absent for a broadcast that is no Split test */
  testRecipients?: int32;

  /** The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only. */
  unsent?: int32;

  /** The delivery figures every Channel reports; the report adds the rest */
  stats: BroadcastFigures;
}

/** A broadcast as `/<channel>-broadcasts/{broadcastId}` reads and writes it: what every Channel has, and its Variants in the shape of its Channel */
model BroadcastOf<Variant> {
  /** Unique identifier */
  @key("broadcastId")
  id: EntityId;

  /** Internal broadcast name */
  name: string;

  /** What the broadcast says: its Variants, each in the shape of its Channel (ADR 0152). One, or up to 8 for a Split test. */
  @minItems(1)
  @maxItems(8)
  variants: Variant[];

  /** Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0149). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. */
  segmentId: EntityId | null;

  /** The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content. */
  topicId: EntityId | null;

  ...BroadcastLifecycle;
}

/** An email broadcast */
@example(EXAMPLE_EMAIL_BROADCAST)
@resource("email-broadcasts")
@segment("email-broadcasts")
model EmailBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "email";

  /** Sender email address; null is the integration's default */
  fromEmail: EmailAddress | null;

  ...BroadcastOf<EmailBroadcastVariant>;
}

/** An SMS broadcast */
@example(EXAMPLE_SMS_BROADCAST)
@resource("sms-broadcasts")
@segment("sms-broadcasts")
model SmsBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "sms";

  ...BroadcastOf<SmsBroadcastVariant>;
}

/** A Telegram broadcast */
@example(EXAMPLE_TELEGRAM_BROADCAST)
@resource("telegram-broadcasts")
@segment("telegram-broadcasts")
model TelegramBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "telegram";

  ...BroadcastOf<TelegramBroadcastVariant>;
}

/** A WhatsApp broadcast */
@resource("whatsapp-broadcasts")
@segment("whatsapp-broadcasts")
@example(EXAMPLE_WHATSAPP_BROADCAST)
model WhatsAppBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "whatsapp";

  ...BroadcastOf<WhatsAppBroadcastVariant>;
}

/** The fields every Channel's create takes beside its content */
model CreateBroadcastFields {
  /** Internal broadcast name */
  name: Name;

  /** The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0149): Send and Schedule refuse the draft with 400 until an update or a change of its segment names one. An archived segment is refused with 400. */
  segmentId?: EntityId;

  /** The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400. */
  topicId?: EntityId | null;

  /** Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400. */
  integrationId?: EntityId | null;

  /** Test share %, default 20 */
  testShare?: SplitTestShare | null;

  /** Default click_rate */
  winnerMetric?: WinnerMetric | null;

  /** Test hours; default 4, 24 on revenue */
  testDuration?: SplitTestHours | null;
}

/** Request body for creating an email broadcast: an omitted field takes its default */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  variants: #[
    #{
      channel: "email",
      subject: "Spring sale starts today",
      doc: EXAMPLE_EMAIL_DOC,
    }
  ],
})
model CreateEmailBroadcastInput {
  ...CreateBroadcastFields;

  /** Sender email address: it must be on a verified Sending domain of the workspace, or the create is a 400. Null or omitted means the integration's default. */
  fromEmail?: EmailAddress | null;

  /** Its content: one Variant, or up to 8 to split test; omitted is an empty subject and body from the integration's default sender */
  @minItems(1)
  @maxItems(8)
  variants?: EmailBroadcastVariantInput[];
}

/** Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400. */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  variants: #[
    #{ channel: "sms", text: "Spring sale starts today: example.com/sale" }
  ],
})
model CreateSmsBroadcastInput {
  ...CreateBroadcastFields;

  /** Its content: one Variant, or up to 8 to split test; omitted is an empty text with link tracking on */
  @minItems(1)
  @maxItems(8)
  variants?: SmsBroadcastVariantInput[];
}

/** Request body for creating a Telegram broadcast: an omitted field takes its default */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  variants: #[#{ channel: "telegram", text: "Spring sale starts today." }],
})
model CreateTelegramBroadcastInput {
  ...CreateBroadcastFields;

  /** Its content: one Variant, or up to 8 to split test; omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button */
  @minItems(1)
  @maxItems(8)
  variants?: TelegramBroadcastVariantInput[];
}

/** Request body for creating a WhatsApp broadcast: an omitted field takes its default. A Workspace with no WhatsApp integration is refused with 400. */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  variants: #[
    #{
      channel: "whatsapp",
      content: #{
        templateName: "spring_sale",
        templateLanguage: "en_US",
        body: #[
          #{ placeholder: "1", parameterName: "", value: "{{ first_name }}" }
        ],
        buttons: #[],
      },
    }
  ],
})
model CreateWhatsAppBroadcastInput {
  ...CreateBroadcastFields;

  /** Its content: one Variant, or up to 8 to split test */
  @minItems(1)
  @maxItems(8)
  variants?: WhatsAppBroadcastVariantInput[];
}

/** The fields every Channel's update takes beside its content: an omitted field keeps its value, null clears it. The broadcast's Revision is the request's `If-Match`, not a field. */
model UpdateBroadcastFields {
  /** Internal broadcast name */
  name?: Name;

  /** The segment the broadcast goes to. A change to an archived segment is refused with 400; the stored one written again is kept, archived or not. */
  segmentId?: EntityId;

  /** The topic the broadcast belongs to (ADR 0276), chosen while it is a draft; null removes it, omitted keeps it. An unknown or archived topic is refused with 400; the stored one written again is kept. */
  topicId?: EntityId | null;

  /** Test share %, default 20 */
  testShare?: SplitTestShare | null;

  /** Default click_rate */
  winnerMetric?: WinnerMetric | null;

  /** Test hours; default 4, 24 on revenue */
  testDuration?: SplitTestHours | null;

  /** Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept. */
  integrationId?: EntityId | null;
}

/** Request body for updating a draft email broadcast */
@example(#{
  name: "Spring sale",
  variants: #[#{ channel: "email", subject: "Spring sale starts today" }],
})
model UpdateEmailBroadcastInput {
  ...UpdateBroadcastFields;

  /** Sender email address: a new value must be on a verified Sending domain of the workspace, or the write is a 400. An unchanged one is not re-checked, so a draft whose domain lost verification stays editable. Null goes back to the integration's default, omitted keeps it. */
  fromEmail?: EmailAddress | null;

  /** Its content: one Variant, or up to 8 to split test; an omitted field of it keeps its value. Omitted keeps the content. */
  @minItems(1)
  @maxItems(8)
  variants?: UpdateEmailBroadcastVariantInput[];
}

/** Request body for updating a draft SMS broadcast */
@example(#{
  name: "Spring sale",
  variants: #[
    #{ channel: "sms", text: "Spring sale starts today: example.com/sale" }
  ],
})
model UpdateSmsBroadcastInput {
  ...UpdateBroadcastFields;

  /** Its content: one Variant, or up to 8 to split test; an omitted field of it keeps its value. Omitted keeps the content. */
  @minItems(1)
  @maxItems(8)
  variants?: UpdateSmsBroadcastVariantInput[];
}

/** Request body for updating a draft Telegram broadcast */
@example(#{
  name: "Spring sale",
  variants: #[#{ channel: "telegram", text: "Spring sale starts today." }],
})
model UpdateTelegramBroadcastInput {
  ...UpdateBroadcastFields;

  /** Its content: one Variant, or up to 8 to split test; an omitted field of it keeps its value. Omitted keeps the content. */
  @minItems(1)
  @maxItems(8)
  variants?: UpdateTelegramBroadcastVariantInput[];
}

/** Request body for updating a draft WhatsApp broadcast */
@example(#{
  name: "Spring sale",
  variants: #[
    #{
      channel: "whatsapp",
      content: #{
        templateName: "spring_sale",
        templateLanguage: "en_US",
        body: #[
          #{ placeholder: "1", parameterName: "", value: "{{ first_name }}" }
        ],
        buttons: #[],
      },
    }
  ],
})
model UpdateWhatsAppBroadcastInput {
  ...UpdateBroadcastFields;

  /** Its content: one Variant, or up to 8 to split test. Omitted keeps the content. */
  @minItems(1)
  @maxItems(8)
  variants?: UpdateWhatsAppBroadcastVariantInput[];
}

/** Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`. */
@example(#{ segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB" })
model SetBroadcastSegmentInput {
  /** The Segment to send to */
  segmentId: EntityId;
}

/** Request body for the Test send of an email broadcast */
@example(#{ email: "ann@example.com" })
model TestSendEmailBroadcastInput {
  /** Address to send the rendered preview to */
  email: EmailAddress;
}

/** Request body for the Test send of an SMS broadcast */
@example(#{ phone: "+14155550100" })
model TestSendSmsBroadcastInput {
  /** Phone number to send the rendered text to, in international format with its country code (+14155550100); a value that is no such number is a 400 */
  phone: string;
}

/**
 * Delivery report of a broadcast, per Channel (ADR 0080). A figure the broadcast's Channel does
 * not report is null, never zero: Telegram reports no delivered, opened, bounced or complained
 * count and so no open rate; SMS reports delivered and undelivered, and no opened, bounced or
 * complained count or open rate; only SMS reports undelivered.
 */
@example(#{
  sendState: BroadcastSendState.sent,
  holdReason: null,
  recipientsTotal: 1200,
  sentCount: 1197,
  skippedCount: 3,
  skippedByReason: EXAMPLE_SKIPPED_BY_REASON,
  waitingByCause: EXAMPLE_WAITING_BY_CAUSE,
  resumesAt: null,
  singleZoneCount: null,
  failedCount: 0,
  unconfirmedCount: 0,
  pendingCount: 0,
  cancelledCount: 0,
  openedCount: #{ value: 560, confidence: FigureConfidence.low },
  machineOpenedCount: #{ value: 90, confidence: FigureConfidence.low },
  clickedCount: 140,
  untrackedCount: 0,
  unsubscribedCount: 4,
  deliveredCount: 1190,
  undeliveredCount: null,
  readCount: null,
  bouncedCount: 7,
  complainedCount: 1,
  capturedCount: 0,
  firstDueAt: null,
  lastDueAt: null,
  notYetDueCount: 0,
  openRate: #{ value: 0.468, confidence: FigureConfidence.low },
  clickRate: 0.117,
  revenue: #{ reportingCurrency: "USD", orders: 18, amount: "1234.00" },
  revenuePerRecipient: #{
    reportingCurrency: "USD",
    amount: "1234.00",
    trackedMessages: 1197,
    value: 1.0309,
    creditClosesAt: "2026-03-28T09:30:00Z",
  },
  mailboxProviders: #[
    #{
      provider: MailboxProvider.gmail,
      delivered: #{ numerator: 700, denominator: 705, rate: 0.993 },
      bounced: #{ numerator: 5, denominator: 705, rate: 0.007 },
      clicked: #{ numerator: 90, denominator: 705, rate: 0.128 },
      complainedCount: 1,
      unconfirmedCount: 0,
      complaintRate: null,
    }
  ],
  results: #[],
  variants: #[],
})
model BroadcastReport {
  /** Where the broadcast is in its sending */
  sendState: BroadcastSendState;

  /** Why sending is currently held, when it is */
  holdReason: HoldReason | null;

  /** Recipients the broadcast targets */
  recipientsTotal: int32;

  /** Messages handed to the provider */
  sentCount: int32;

  /** Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning) */
  skippedCount: int32;

  /** The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount` */
  skippedByReason: SkippedReasonCount[];

  /** The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending */
  waitingByCause: DeferralCauseCount[];

  /** About when sending goes on, while broadcasts have used their part of a maximum per 24 hours (ADR 0406), the workspace's send cap or the provider limit; null while the broadcast waits for neither */
  resumesAt: Timestamp | null;

  /** Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window */
  singleZoneCount: int32 | null;

  /** Messages that failed to send */
  failedCount: int32;

  /** Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount` */
  unconfirmedCount: int32;

  /** Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over */
  pendingCount: int32;

  /** Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled. */
  cancelledCount: int32;

  /** Tracked messages that were opened; null on a Channel that cannot tell */
  openedCount: OpenCount | null;

  /** Distinct tracked messages opened by a machine; null only on a Channel that does not report opens */
  machineOpenedCount: OpenCount | null;

  /** Tracked messages that were clicked */
  clickedCount: int32;

  /** Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these. */
  untrackedCount: int32;

  /** Recipients that unsubscribed via this broadcast */
  unsubscribedCount: int32;

  /** Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none */
  deliveredCount: int32 | null;

  /** Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none */
  undeliveredCount: int32 | null;

  /** Messages the person read; null off WhatsApp. Read receipts can be off, so no read does not mean unread. It is no open. */
  readCount: int32 | null;

  /** Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none */
  bouncedCount: int32 | null;

  /** Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none */
  complainedCount: int32 | null;

  /** Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email. */
  capturedCount: int32 | null;

  /** Unique opens ÷ tracked messages sent (0-1); null on a Channel that reports no opens */
  openRate: OpenRate | null;

  /** Unique clicks ÷ tracked messages sent (0-1) */
  clickRate: float32;

  /** Orders credited to the broadcast and their net revenue (ADR 0064) */
  revenue: MessageRevenue;

  /** The broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact */
  revenuePerRecipient: RevenuePerRecipient;

  /** The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email. */
  mailboxProviders: MailboxProviderFigures[] | null;

  /** The figures of each Variant of a Split test, in the Variants' order; empty for a broadcast that is no Split test */
  @maxItems(8)
  variants: BroadcastVariantFigures[];

  /** Each Result after a click (ADR 0404) */
  @maxItems(20)
  results: WorkspaceResultNamedFigure[];

  ...BroadcastDue;
}

/** Filter of the broadcast list */
model BroadcastsListFilter {
  /** true lists the archived broadcasts instead of the kept ones; the default hides them */
  @query archived?: boolean;

  /** Only the broadcasts on this Channel; every Channel when absent */
  @query channel?: BroadcastChannel;
}

/** A page of the Workspace's Broadcasts of every Channel, each as its summary, with the exact totals of the list (ADR 0342) */
@example(EXAMPLE_BROADCAST_LIST)
model BroadcastPage is NumberedPage<BroadcastSummary>;

/** A broadcast is archived, never deleted (ADR 0100). An archived broadcast is read-only until it
 * is unarchived: an update, a change of its Segment or a schedule of one is a 409. */
@tag("Broadcasts")
interface Broadcasts {
  /** List the broadcasts of every Channel, each as its summary. A broadcast is created, read and updated at `/<channel>-broadcasts` (ADR 0330). */
  @summary("List Broadcasts")
  @list
  @listsResource(BroadcastSummary)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  list(
    ...ResourceCollectionParameters<BroadcastSummary>,
    ...NumberedQuery,
    ...BroadcastsListFilter,
  ): RateLimited<BroadcastPage> | ApiProblem;
}

/** The operations of a Broadcast's lifecycle every Channel shares, at that Channel's own address (ADR 0344): each answers the Broadcast's summary. A Broadcast of another Channel is a 404 here, as one that does not exist. `One` names the Broadcast in the titles of its operations. */
interface ChannelBroadcastLifecycle<R extends {}, One extends valueof string> {
  /** Archive a draft, sent, failed or cancelled broadcast: it leaves the list but keeps its report and figures, and can be unarchived. A scheduled or sending broadcast is work in flight and cannot be archived (409). Archiving an archived broadcast changes nothing. */
  @summary("Archive ${One}")
  @action("archive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  archive(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Bring an archived broadcast back to the list, in the send state it had */
  @summary("Restore ${One}")
  @action("unarchive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  unarchive(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment's latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the app, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the app, ADR 0268). An email broadcast whose From (its own, else the integration's) is on no verified sending domain is a 400 naming `fromEmail` (ADR 0233). The schedule is a moment (`{kind: "moment", at}`) or a local time reached in each recipient's time zone (`{kind: "localTime", date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC−12, each recipient is sent at the time in its own zone (its Contact's, else the Workspace's, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @summary("Schedule ${One}")
  @action("schedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  schedule(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<R>,
    ...IfMatch,
    @body body: ScheduleBroadcastInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment's version: scheduling again pins the segment's latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @summary("Unschedule ${One}")
  @action("unschedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  unschedule(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Cancel a sending broadcast (ADR 0150): it moves to `cancelled`, final, and no recipient without a message gets one afterwards. A message already handed to the provider goes out, since a provider cannot be called back. The answer carries `unsent`, the recipients left unsent. A held broadcast is sending and is cancelled like any other. Anything but a sending broadcast is a 409. Not send-class: it only narrows reach, so it needs broadcasts:write, and over MCP no mcp:send. */
  @summary("Cancel ${One}")
  @action("cancel")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  cancel(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Pick a Split test's Winner once it is sending; the rest gets its content. Final. */
  @summary("Pick the Winner of ${One}")
  @action("pick-winner")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  pickWinner(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<R>,
    @body body: PickBroadcastWinnerInput,
  ): ETagged<BroadcastSummary> | ApiProblem;
}

/** An email broadcast's create, read and update, which sends on email from then on (ADR 0222, ADR 0330). What every Channel shares (the lifecycle, the report, the review and the segment) is under the same address. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface EmailBroadcasts
  extends ChannelBroadcastLifecycle<
      EmailBroadcastResource,
      "an email Broadcast"
    > {
  /** Create a draft email broadcast */
  @summary("Create an email Broadcast")
  @createsResource(EmailBroadcastResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<EmailBroadcastResource>,
    @body body: CreateEmailBroadcastInput,
  ): CreatedETagged<EmailBroadcastResource> | ApiProblem;

  /** Read an email broadcast with its content. The answer's `ETag` is its Revision */
  @summary("Read an email Broadcast")
  @readsResource(EmailBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<EmailBroadcastResource>):
    | ETagged<EmailBroadcastResource>
    | ApiProblem;

  /** Update a draft email broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
  @summary("Update an email Broadcast")
  @updatesResource(EmailBroadcastResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<EmailBroadcastResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateEmailBroadcastInput>,
  ): ETagged<EmailBroadcastResource> | ApiProblem;

  /** Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. It is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 400 (ADR 0132). */
  @summary("Send a test of an email Broadcast")
  @action("test-send")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  testSend(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<EmailBroadcastResource>,
    @body body: TestSendEmailBroadcastInput,
  ): RateLimited<TestSendEmailBroadcastResult> | ApiProblem;

  /** Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision */
  @summary("Read the Segment of an email Broadcast")
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<EmailBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
  @summary("Set the Segment of an email Broadcast")
  @action("segment")
  @put
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...ResourceParameters<EmailBroadcastResource>,
    ...IfMatch,
    @body body: SetBroadcastSegmentInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409. */
  @summary("Clear the Segment of an email Broadcast")
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<EmailBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @summary("Review an email Broadcast before it is sent")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<EmailBroadcastResource>, ...ReviewPlannedStart):
    | RateLimited<BroadcastReview>
    | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @summary("Read the report of an email Broadcast")
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<EmailBroadcastResource>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** An SMS broadcast's create, read and update, which sends on SMS from then on (ADR 0222, ADR 0330). What every Channel shares (the lifecycle, the report, the review and the segment) is under the same address. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface SmsBroadcasts
  extends ChannelBroadcastLifecycle<SmsBroadcastResource, "an SMS Broadcast"> {
  /** Create a draft SMS broadcast */
  @summary("Create an SMS Broadcast")
  @createsResource(SmsBroadcastResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<SmsBroadcastResource>,
    @body body: CreateSmsBroadcastInput,
  ): CreatedETagged<SmsBroadcastResource> | ApiProblem;

  /** Read an SMS broadcast with its content. The answer's `ETag` is its Revision */
  @summary("Read an SMS Broadcast")
  @readsResource(SmsBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<SmsBroadcastResource>):
    | ETagged<SmsBroadcastResource>
    | ApiProblem;

  /** Update a draft SMS broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
  @summary("Update an SMS Broadcast")
  @updatesResource(SmsBroadcastResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<SmsBroadcastResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateSmsBroadcastInput>,
  ): ETagged<SmsBroadcastResource> | ApiProblem;

  /** Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Answers 204. Through an Agent connection without mcp:send, any phone number is refused with 400 (ADR 0132). */
  @summary("Send a test of an SMS Broadcast")
  @action("test-send")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  testSend(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<SmsBroadcastResource>,
    @body body: TestSendSmsBroadcastInput,
  ): NoContentRateLimited | ApiProblem;

  /** Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision */
  @summary("Read the Segment of an SMS Broadcast")
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<SmsBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
  @summary("Set the Segment of an SMS Broadcast")
  @action("segment")
  @put
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...ResourceParameters<SmsBroadcastResource>,
    ...IfMatch,
    @body body: SetBroadcastSegmentInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409. */
  @summary("Clear the Segment of an SMS Broadcast")
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<SmsBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @summary("Review an SMS Broadcast before it is sent")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<SmsBroadcastResource>, ...ReviewPlannedStart):
    | RateLimited<BroadcastReview>
    | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @summary("Read the report of an SMS Broadcast")
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<SmsBroadcastResource>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** A WhatsApp broadcast's create, read and update, which sends on WhatsApp from then on (ADR 0222, ADR 0330). What every Channel shares (the lifecycle, the report, the review and the segment) is under the same address. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface WhatsappBroadcasts
  extends ChannelBroadcastLifecycle<
      WhatsAppBroadcastResource,
      "a WhatsApp Broadcast"
    > {
  /** Create a draft WhatsApp broadcast */
  @summary("Create a WhatsApp Broadcast")
  @createsResource(WhatsAppBroadcastResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<WhatsAppBroadcastResource>,
    @body body: CreateWhatsAppBroadcastInput,
  ): CreatedETagged<WhatsAppBroadcastResource> | ApiProblem;

  /** Read a WhatsApp broadcast with its content. The answer's `ETag` is its Revision */
  @summary("Read a WhatsApp Broadcast")
  @readsResource(WhatsAppBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<WhatsAppBroadcastResource>):
    | ETagged<WhatsAppBroadcastResource>
    | ApiProblem;

  /** Update a draft WhatsApp broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
  @summary("Update a WhatsApp Broadcast")
  @updatesResource(WhatsAppBroadcastResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<WhatsAppBroadcastResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateWhatsAppBroadcastInput>,
  ): ETagged<WhatsAppBroadcastResource> | ApiProblem;

  /** Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision */
  @summary("Read the Segment of a WhatsApp Broadcast")
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<WhatsAppBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
  @summary("Set the Segment of a WhatsApp Broadcast")
  @action("segment")
  @put
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...ResourceParameters<WhatsAppBroadcastResource>,
    ...IfMatch,
    @body body: SetBroadcastSegmentInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409. */
  @summary("Clear the Segment of a WhatsApp Broadcast")
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<WhatsAppBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @summary("Review a WhatsApp Broadcast before it is sent")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(
    ...ResourceParameters<WhatsAppBroadcastResource>,
    ...ReviewPlannedStart,
  ): RateLimited<BroadcastReview> | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @summary("Read the report of a WhatsApp Broadcast")
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<WhatsAppBroadcastResource>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** A Telegram broadcast's create, read and update, which sends on Telegram from then on (ADR 0222, ADR 0330). What every Channel shares (the lifecycle, the report, the review and the segment) is under the same address. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface TelegramBroadcasts
  extends ChannelBroadcastLifecycle<
      TelegramBroadcastResource,
      "a Telegram Broadcast"
    > {
  /** Create a draft Telegram broadcast */
  @summary("Create a Telegram Broadcast")
  @createsResource(TelegramBroadcastResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<TelegramBroadcastResource>,
    @body body: CreateTelegramBroadcastInput,
  ): CreatedETagged<TelegramBroadcastResource> | ApiProblem;

  /** Read a Telegram broadcast with its content. The answer's `ETag` is its Revision */
  @summary("Read a Telegram Broadcast")
  @readsResource(TelegramBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<TelegramBroadcastResource>):
    | ETagged<TelegramBroadcastResource>
    | ApiProblem;

  /** Update a draft Telegram broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
  @summary("Update a Telegram Broadcast")
  @updatesResource(TelegramBroadcastResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<TelegramBroadcastResource>,
    ...IfMatch,
    ...MergePatchBody<UpdateTelegramBroadcastInput>,
  ): ETagged<TelegramBroadcastResource> | ApiProblem;

  /** Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision */
  @summary("Read the Segment of a Telegram Broadcast")
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<TelegramBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
  @summary("Set the Segment of a Telegram Broadcast")
  @action("segment")
  @put
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...ResourceParameters<TelegramBroadcastResource>,
    ...IfMatch,
    @body body: SetBroadcastSegmentInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409. */
  @summary("Clear the Segment of a Telegram Broadcast")
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<TelegramBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @summary("Review a Telegram Broadcast before it is sent")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(
    ...ResourceParameters<TelegramBroadcastResource>,
    ...ReviewPlannedStart,
  ): RateLimited<BroadcastReview> | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @summary("Read the report of a Telegram Broadcast")
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<TelegramBroadcastResource>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** An example sent broadcast as its summary */
const EXAMPLE_BROADCAST_SUMMARY: BroadcastSummary = #{
  id: "bc_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  name: "Spring sale",
  channel: BroadcastChannel.email,
  segment: #{
    id: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
    name: "Subscribers",
    archivedAt: null,
    version: 1,
  },
  topicId: null,
  sendState: BroadcastSendState.sent,
  segmentVersion: 1,
  schedule: #{ kind: "moment", at: "2026-03-20T08:00:00Z" },
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  testEndsAt: null,
  winnerVariantId: null,
  winnerVerdict: null,
  sentAt: "2026-03-20T08:05:00Z",
  failedAt: null,
  archivedAt: null,
  revision: 4,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-20T08:05:00Z",
  holdReason: null,
  stats: EXAMPLE_BROADCAST_FIGURES,
};

/** An example page of broadcasts */
const EXAMPLE_BROADCAST_LIST: BroadcastPage = #{
  items: #[EXAMPLE_BROADCAST_SUMMARY],
  totalItems: 1,
  totalPages: 1,
};

/** An example email broadcast, a draft */
const EXAMPLE_EMAIL_BROADCAST: EmailBroadcastResource = #{
  channel: "email",
  id: "bc_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  name: "Spring sale",
  fromEmail: "hello@example.com",
  variants: #[
    #{
      id: "bv_01HZX3K8M2Q7V4N9P5R6T1WYAB",
      channel: "email",
      subject: "Spring sale starts today",
      previewText: "Twenty percent off everything",
      style: EXAMPLE_MESSAGE_STYLE,
      fromName: "Acme",
      body: "<p>Spring sale starts today.</p>",
      doc: EXAMPLE_EMAIL_DOC,
    }
  ],
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  testEndsAt: null,
  winnerVariantId: null,
  winnerVerdict: null,
  sentAt: null,
  failedAt: null,
  archivedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** An example SMS broadcast, a draft */
const EXAMPLE_SMS_BROADCAST: SmsBroadcastResource = #{
  channel: "sms",
  id: "bc_01HZX3K8M2Q7V4N9P5R6T1WYAC",
  name: "Spring sale",
  variants: #[
    #{
      id: "bv_01HZX3K8M2Q7V4N9P5R6T1WYAB",
      channel: "sms",
      text: "Spring sale starts today: example.com/sale",
      linkTracking: true,
    }
  ],
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  testEndsAt: null,
  winnerVariantId: null,
  winnerVerdict: null,
  sentAt: null,
  failedAt: null,
  archivedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** An example Telegram broadcast, a draft */
const EXAMPLE_TELEGRAM_BROADCAST: TelegramBroadcastResource = #{
  channel: "telegram",
  id: "bc_01HZX3K8M2Q7V4N9P5R6T1WYAC",
  name: "Spring sale",
  variants: #[
    #{
      id: "bv_01HZX3K8M2Q7V4N9P5R6T1WYAB",
      channel: "telegram",
      text: "Spring sale starts today.",
      imageUrl: null,
      buttons: #[#{ label: "Shop now", url: "https://example.com/sale" }],
      linkPreview: true,
      unsubscribeButton: null,
    }
  ],
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  testEndsAt: null,
  winnerVariantId: null,
  winnerVerdict: null,
  sentAt: null,
  failedAt: null,
  archivedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** An example WhatsApp broadcast, a draft */
const EXAMPLE_WHATSAPP_BROADCAST: WhatsAppBroadcastResource = #{
  channel: "whatsapp",
  id: "bc_01HZX3K8M2Q7V4N9P5R6T1WYAD",
  name: "Spring sale",
  variants: #[
    #{
      id: "bv_01HZX3K8M2Q7V4N9P5R6T1WYAC",
      channel: "whatsapp",
      content: #{
        templateName: "spring_sale",
        templateLanguage: "en_US",
        body: #[
          #{ placeholder: "1", parameterName: "", value: "{{ first_name }}" }
        ],
        buttons: #[],
      },
    }
  ],
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  testEndsAt: null,
  winnerVariantId: null,
  winnerVerdict: null,
  sentAt: null,
  failedAt: null,
  archivedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

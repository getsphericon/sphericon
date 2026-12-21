import "../transport/mailbox-providers.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** One reason Schedule and Send would refuse a broadcast now (ADR 0272): the code, the message and the field at fault they refuse with */
@example(#{
  code: ProblemCode.unverifiedFrom,
  message: "from email must be on a verified sending domain: news@example.com",
  field: "/content/fromEmail",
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

  /** Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient */
  hosts: ReviewHost[];

  /** The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted */
  recipients?: int32;

  /** Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready */
  refusals: ReviewRefusal[];

  /** Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap */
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

  /** Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment's own, current one (ADR 0316): a rename shows at once. */
  segment: SegmentRef | null;

  /** The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content. */
  topicId: EntityId | null;

  ...BroadcastLifecycle;

  /** Why sending is currently held, when it is */
  holdReason: HoldReason | null;

  /** The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316). */
  recipients?: int32;

  /** The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only. */
  unsent?: int32;

  /** The delivery figures every Channel reports; the report adds the rest */
  stats: BroadcastFigures;
}

/** A broadcast as `/<channel>-broadcasts/{broadcastId}` reads and writes it: what every Channel has, and its content in the shape of its Channel */
model BroadcastOf<Content> {
  /** Unique identifier */
  @key("broadcastId")
  id: EntityId;

  /** Internal broadcast name */
  name: string;

  /** What the broadcast says, in the shape of its Channel */
  content: Content;

  /** Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. */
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

  ...BroadcastOf<EmailBroadcastContent>;
}

/** An SMS broadcast */
@example(EXAMPLE_SMS_BROADCAST)
@resource("sms-broadcasts")
@segment("sms-broadcasts")
model SmsBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "sms";

  ...BroadcastOf<SmsBroadcastContent>;
}

/** A Telegram broadcast */
@example(EXAMPLE_TELEGRAM_BROADCAST)
@resource("telegram-broadcasts")
@segment("telegram-broadcasts")
model TelegramBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "telegram";

  ...BroadcastOf<TelegramBroadcastContent>;
}

/** The fields every Channel's create takes beside its content */
model CreateBroadcastFields {
  /** Internal broadcast name */
  name: Name;

  /** The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 400 until an update or a change of its segment names one. An archived segment is refused with 400. */
  segmentId?: EntityId;

  /** The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400. */
  topicId?: EntityId | null;

  /** Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400. */
  integrationId?: EntityId | null;
}

/** Request body for creating an email broadcast: an omitted field takes its default */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  content: #{
    channel: "email",
    subject: "Spring sale starts today",
    doc: EXAMPLE_EMAIL_DOC,
  },
})
model CreateEmailBroadcastInput {
  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty subject and body from the integration's default sender */
  content?: EmailBroadcastContentInput;
}

/** Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400. */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  content: #{
    channel: "sms",
    text: "Spring sale starts today: example.com/sale",
  },
})
model CreateSmsBroadcastInput {
  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with link tracking on */
  content?: SmsBroadcastContentInput;
}

/** Request body for creating a Telegram broadcast: an omitted field takes its default */
@example(#{
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  content: #{ channel: "telegram", text: "Spring sale starts today." },
})
model CreateTelegramBroadcastInput {
  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button */
  content?: TelegramBroadcastContentInput;
}

/** The fields every Channel's update takes beside its content: an omitted field keeps its value, null clears it. The broadcast's Revision is the request's `If-Match`, not a field. */
model UpdateBroadcastFields {
  /** Internal broadcast name */
  name?: Name;

  /** The segment the broadcast goes to. A change to an archived segment is refused with 400; the stored one written again is kept, archived or not. */
  segmentId?: EntityId;

  /** The topic the broadcast belongs to (ADR 0276), chosen while it is a draft; null removes it, omitted keeps it. An unknown or archived topic is refused with 400; the stored one written again is kept. */
  topicId?: EntityId | null;

  /** Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept. */
  integrationId?: EntityId | null;
}

/** Request body for updating a draft email broadcast */
@example(#{
  name: "Spring sale",
  content: #{ channel: "email", subject: "Spring sale starts today" },
})
model UpdateEmailBroadcastInput {
  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: EmailBroadcastContentInput;
}

/** Request body for updating a draft SMS broadcast */
@example(#{
  name: "Spring sale",
  content: #{
    channel: "sms",
    text: "Spring sale starts today: example.com/sale",
  },
})
model UpdateSmsBroadcastInput {
  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: SmsBroadcastContentInput;
}

/** Request body for updating a draft Telegram broadcast */
@example(#{
  name: "Spring sale",
  content: #{ channel: "telegram", text: "Spring sale starts today." },
})
model UpdateTelegramBroadcastInput {
  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: TelegramBroadcastContentInput;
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
  bouncedCount: 7,
  complainedCount: 1,
  capturedCount: 0,
  firstDueAt: null,
  lastDueAt: null,
  notYetDueCount: 0,
  openRate: #{ value: 0.468, confidence: FigureConfidence.low },
  clickRate: 0.117,
  revenue: #{ reportingCurrency: "USD", orders: 18, amount: 123400 },
  revenuePerRecipient: #{
    reportingCurrency: "USD",
    amount: 123400,
    trackedMessages: 1197,
    value: 103.09,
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

  /** Read a broadcast of any Channel as its summary: its Channel, lifecycle and figures, without its content, which `/<channel>-broadcasts/{broadcastId}` answers. The answer's `ETag` is its Revision */
  @readsResource(BroadcastSummary)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Archive a draft, sent, failed or cancelled broadcast: it leaves the list but keeps its report and figures, and can be unarchived. A scheduled or sending broadcast is work in flight and cannot be archived (409). Archiving an archived broadcast changes nothing. */
  @action("archive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  archive(...IdempotencyKeyHeader, ...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Bring an archived broadcast back to the list, in the send state it had */
  @action("unarchive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  unarchive(...IdempotencyKeyHeader, ...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Read the Segment a broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision */
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
  @action("segment")
  @put
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...ResourceParameters<BroadcastSummary>,
    ...IfMatch,
    @body body: SetBroadcastSegmentInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409. */
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<BroadcastSummary>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment's latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration's) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: "moment", at}`) or a local time reached in each recipient's time zone (`{kind: "localTime", date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC−12, each recipient is sent at the time in its own zone (its Contact's, else the Workspace's, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @action("schedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  schedule(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<BroadcastSummary>,
    ...IfMatch,
    @body body: ScheduleBroadcastInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

  /** Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment's version: scheduling again pins the segment's latest one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @action("unschedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  unschedule(...IdempotencyKeyHeader, ...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Cancel a sending broadcast (ADR 0150): it moves to `cancelled`, final, and no recipient without a message gets one afterwards. A message already handed to the provider goes out, since a provider cannot be called back. The answer carries `unsent`, the recipients left unsent. A held broadcast is sending and is cancelled like any other. Anything but a sending broadcast is a 409. Not send-class: it only narrows reach, so it needs broadcasts:write, and over MCP no mcp:send. */
  @action("cancel")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  cancel(...IdempotencyKeyHeader, ...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Schedule and Send keep all their own checks. Not send-class: over MCP no mcp:send. */
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<BroadcastSummary>):
    | RateLimited<BroadcastReview>
    | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<BroadcastSummary>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** The operations of a Broadcast's lifecycle every Channel shares, at that Channel's own address (ADR 0344): each is the flat operation of `/broadcasts/{broadcastId}` with its scopes, effects and `If-Match` rule, and answers the Broadcast's summary. A Broadcast of another Channel is a 404 here, as one that does not exist. */
interface ChannelBroadcastLifecycle<R extends {}> {
  /** Archive a draft, sent, failed or cancelled broadcast: it leaves the list but keeps its report and figures, and can be unarchived. A scheduled or sending broadcast is work in flight and cannot be archived (409). Archiving an archived broadcast changes nothing. */
  @action("archive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  archive(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Bring an archived broadcast back to the list, in the send state it had */
  @action("unarchive")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  unarchive(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Schedule a draft or scheduled broadcast to send to its audience at a future time, with the checks, the `If-Match` rule and the refusals of `POST /broadcasts/{broadcastId}/schedule`. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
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

  /** Cancel a scheduled broadcast and return it to draft, dropping its pin of the segment's version. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @action("unschedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  unschedule(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Cancel a sending broadcast (ADR 0150): it moves to `cancelled`, final. The answer carries `unsent`, the recipients left unsent. Anything but a sending broadcast is a 409. Not send-class: it only narrows reach, so it needs broadcasts:write, and over MCP no mcp:send. */
  @action("cancel")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  cancel(...IdempotencyKeyHeader, ...ResourceParameters<R>):
    | ETagged<BroadcastSummary>
    | ApiProblem;
}

/** An email broadcast's create, read and update, which sends on email from then on (ADR 0222, ADR 0330). What every Channel shares stays on `/broadcasts/{broadcastId}`. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface EmailBroadcasts
  extends ChannelBroadcastLifecycle<EmailBroadcastResource> {
  /** Create a draft email broadcast */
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
  @readsResource(EmailBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<EmailBroadcastResource>):
    | ETagged<EmailBroadcastResource>
    | ApiProblem;

  /** Update a draft email broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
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
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<EmailBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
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
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<EmailBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<EmailBroadcastResource>):
    | RateLimited<BroadcastReview>
    | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<EmailBroadcastResource>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** An SMS broadcast's create, read and update, which sends on SMS from then on (ADR 0222, ADR 0330). What every Channel shares stays on `/broadcasts/{broadcastId}`. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface SmsBroadcasts
  extends ChannelBroadcastLifecycle<SmsBroadcastResource> {
  /** Create a draft SMS broadcast */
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
  @readsResource(SmsBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<SmsBroadcastResource>):
    | ETagged<SmsBroadcastResource>
    | ApiProblem;

  /** Update a draft SMS broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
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
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<SmsBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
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
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<SmsBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<SmsBroadcastResource>):
    | RateLimited<BroadcastReview>
    | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<SmsBroadcastResource>):
    | RateLimited<BroadcastReport>
    | ApiProblem;
}

/** A Telegram broadcast's create, read and update, which sends on Telegram from then on (ADR 0222, ADR 0330). What every Channel shares stays on `/broadcasts/{broadcastId}`. A broadcast of another Channel is a 404 here, as one that does not exist. */
@tag("Broadcasts")
interface TelegramBroadcasts
  extends ChannelBroadcastLifecycle<TelegramBroadcastResource> {
  /** Create a draft Telegram broadcast */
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
  @readsResource(TelegramBroadcastResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<TelegramBroadcastResource>):
    | ETagged<TelegramBroadcastResource>
    | ApiProblem;

  /** Update a draft Telegram broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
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
  @action("segment")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  getSegment(...ResourceParameters<TelegramBroadcastResource>):
    | ETagged<BroadcastSummary>
    | ApiProblem;

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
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
  @action("segment")
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.remove)
  deleteSegment(...ResourceParameters<TelegramBroadcastResource>, ...IfMatch):
    | NoContentRateLimited
    | ApiProblem;

  /** Read what scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a change to it since it was last scheduled or sent, the revision that was read on, the `recipients` it would take now (absent while no audience is chosen) and every reason Schedule would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault. A broadcast that cannot be sent is still answered with 200; only an unknown broadcast is a 404. Not send-class: over MCP no mcp:send. */
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<TelegramBroadcastResource>):
    | RateLimited<BroadcastReview>
    | ApiProblem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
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
  content: #{
    channel: "email",
    subject: "Spring sale starts today",
    previewText: "Twenty percent off everything",
    style: EXAMPLE_MESSAGE_STYLE,
    fromName: "Acme",
    fromEmail: "hello@example.com",
    body: "<p>Spring sale starts today.</p>",
    doc: EXAMPLE_EMAIL_DOC,
  },
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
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
  content: #{
    channel: "sms",
    text: "Spring sale starts today: example.com/sale",
    linkTracking: true,
  },
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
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
  content: #{
    channel: "telegram",
    text: "Spring sale starts today.",
    imageUrl: null,
    buttons: #[#{ label: "Shop now", url: "https://example.com/sale" }],
    linkPreview: true,
    unsubscribeButton: null,
  },
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  topicId: null,
  sendState: BroadcastSendState.draft,
  segmentVersion: null,
  schedule: null,
  sentAt: null,
  failedAt: null,
  archivedAt: null,
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

import "../../common/mailbox-providers.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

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
 * its content, which `GET /broadcasts/{broadcastId}` answers.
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

/** A broadcast as `/broadcasts/{broadcastId}` reads and writes it: what every Channel has, and its content in the shape of its Channel */
model BroadcastOf<Content> {
  /** Unique identifier */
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
model EmailBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "email";

  ...BroadcastOf<EmailBroadcastContent>;
}

/** An SMS broadcast */
@example(EXAMPLE_SMS_BROADCAST)
model SmsBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "sms";

  ...BroadcastOf<SmsBroadcastContent>;
}

/** A Telegram broadcast */
@example(EXAMPLE_TELEGRAM_BROADCAST)
model TelegramBroadcastResource {
  /** The Channel the broadcast sends on, fixed when it was created */
  channel: "telegram";

  ...BroadcastOf<TelegramBroadcastContent>;
}

/** A broadcast of any Channel, by its `channel` (ADR 0222): it has one address, `/broadcasts/{broadcastId}`, and its `content` is its Channel's */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union BroadcastResource {
  email: EmailBroadcastResource,
  sms: SmsBroadcastResource,
  telegram: TelegramBroadcastResource,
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
  channel: "email",
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  content: #{
    channel: "email",
    subject: "Spring sale starts today",
    doc: EXAMPLE_EMAIL_DOC,
  },
})
model CreateEmailBroadcastInput {
  /** The Channel the broadcast sends on: `content` is email's */
  channel: "email";

  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty subject and body from the integration's default sender */
  content?: EmailBroadcastContentInput;
}

/** Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400. */
@example(#{
  channel: "sms",
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  content: #{
    channel: "sms",
    text: "Spring sale starts today: example.com/sale",
  },
})
model CreateSmsBroadcastInput {
  /** The Channel the broadcast sends on: `content` is SMS's */
  channel: "sms";

  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with link tracking on */
  content?: SmsBroadcastContentInput;
}

/** Request body for creating a Telegram broadcast: an omitted field takes its default */
@example(#{
  channel: "telegram",
  name: "Spring sale",
  segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  content: #{ channel: "telegram", text: "Spring sale starts today." },
})
model CreateTelegramBroadcastInput {
  /** The Channel the broadcast sends on: `content` is Telegram's */
  channel: "telegram";

  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button */
  content?: TelegramBroadcastContentInput;
}

/** Request body for creating a broadcast, by its `channel` (ADR 0222). A field that is not its Channel's is refused with 400 and a pointer to it. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union CreateBroadcastInput {
  email: CreateEmailBroadcastInput,
  sms: CreateSmsBroadcastInput,
  telegram: CreateTelegramBroadcastInput,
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
  channel: "email",
  name: "Spring sale",
  content: #{ channel: "email", subject: "Spring sale starts today" },
})
model UpdateEmailBroadcastInput {
  /** The broadcast's Channel, which an update cannot change: another is refused with 400 */
  channel: "email";

  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: EmailBroadcastContentInput;
}

/** Request body for updating a draft SMS broadcast */
@example(#{
  channel: "sms",
  name: "Spring sale",
  content: #{
    channel: "sms",
    text: "Spring sale starts today: example.com/sale",
  },
})
model UpdateSmsBroadcastInput {
  /** The broadcast's Channel, which an update cannot change: another is refused with 400 */
  channel: "sms";

  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: SmsBroadcastContentInput;
}

/** Request body for updating a draft Telegram broadcast */
@example(#{
  channel: "telegram",
  name: "Spring sale",
  content: #{ channel: "telegram", text: "Spring sale starts today." },
})
model UpdateTelegramBroadcastInput {
  /** The broadcast's Channel, which an update cannot change: another is refused with 400 */
  channel: "telegram";

  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: TelegramBroadcastContentInput;
}

/** Request body for updating a draft broadcast, a JSON Merge Patch (ADR 0222) by the broadcast's `channel`: a field it leaves out keeps its value and `null` clears it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union UpdateBroadcastInput {
  email: UpdateEmailBroadcastInput,
  sms: UpdateSmsBroadcastInput,
  telegram: UpdateTelegramBroadcastInput,
}

/** Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`. */
@example(#{ segmentId: "sg_01HZX3K8M2Q7V4N9P5R6T1WYAB" })
model SetBroadcastSegmentInput {
  /** The Segment to send to */
  segmentId: EntityId;
}

/** Request body for the Test send of an email broadcast */
@example(#{ channel: "email", email: "ann@example.com" })
model TestSendEmailBroadcastInput {
  /** The Channel of the broadcast: email */
  channel: "email";

  /** Address to send the rendered preview to */
  email: EmailAddress;
}

/** Request body for the Test send of an SMS broadcast */
@example(#{ channel: "sms", phone: "+14155550100" })
model TestSendSmsBroadcastInput {
  /** The Channel of the broadcast: SMS */
  channel: "sms";

  /** Phone number to send the rendered text to, in international format with its country code (+14155550100); a value that is no such number is a 400 */
  phone: string;
}

/** Request body for a Test send, by the broadcast's `channel`. Telegram has no Test send: the author would need a Binding of their own (ADR 0080). */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union TestSendBroadcastInput {
  email: TestSendEmailBroadcastInput,
  sms: TestSendSmsBroadcastInput,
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

/** A page of the Workspace's Broadcasts of every Channel, each as its summary. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(EXAMPLE_BROADCAST_LIST)
model BroadcastList is CursorPage<BroadcastSummary>;

/** A broadcast is archived, never deleted (ADR 0100). An archived broadcast is read-only until it
 * is unarchived: an update, a change of its Segment or a schedule of one is a 409. */
@tag("Broadcasts")
interface Broadcasts {
  /** List the broadcasts of every Channel, each as its summary */
  @list
  @listsResource(BroadcastSummary)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  list(
    ...ResourceCollectionParameters<BroadcastSummary>,
    ...CursorQuery,
    ...BroadcastsListFilter,
  ): RateLimited<BroadcastList> | ApiProblem;

  /** Create a draft broadcast. Its `channel` chooses what the body and the answer look like, and what it sends on from then on. */
  @createsResource(BroadcastSummary)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<BroadcastSummary>,
    @body body: CreateBroadcastInput,
  ): CreatedETagged<BroadcastResource> | ApiProblem;

  /** Read a broadcast of any Channel, with its content in its Channel's shape. The answer's `ETag` is its Revision */
  @readsResource(BroadcastSummary)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(...ResourceParameters<BroadcastSummary>):
    | ETagged<BroadcastResource>
    | ApiProblem;

  /** Update a draft broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. The body names the broadcast's `channel`, which cannot change (400). Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision */
  @updatesResource(BroadcastSummary)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<BroadcastSummary>,
    ...IfMatch,
    ...MergePatchBody<UpdateBroadcastInput>,
  ): ETagged<BroadcastResource> | ApiProblem;

  /** Send a rendered preview of a broadcast with sample merge data to the address or phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Email is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it; SMS answers 204. Telegram has no Test send. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address, and any phone number, is refused with 400 (ADR 0132). */
  @action("test-send")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  testSend(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<BroadcastSummary>,
    @body body: TestSendBroadcastInput,
  ):
    | RateLimited<TestSendEmailBroadcastResult>
    | NoContentRateLimited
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

  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409. */
  @action("segment")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<BroadcastSummary>,
    ...IfMatch,
    @body body: SetBroadcastSegmentInput,
  ): ETagged<BroadcastSummary> | ApiProblem;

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
const EXAMPLE_BROADCAST_LIST: BroadcastList = #{
  items: #[EXAMPLE_BROADCAST_SUMMARY],
  nextCursor: null,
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

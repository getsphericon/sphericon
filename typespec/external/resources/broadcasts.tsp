import "../../common/mailbox-providers.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Broadcast resource */
@resource("broadcasts")
@segment("broadcasts")
model BroadcastResource {
  /** Unique identifier */
  @key
  id: EntityId;

  /** Internal broadcast name */
  name: string;

  /** The Channel the broadcast sends on, fixed when it was created */
  channel: BroadcastChannel;

  /** What the broadcast says, in the shape of its Channel */
  content: BroadcastContent;

  /** Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it holds a copy of the segment's condition taken then, and this names the segment only as where its audience came from. */
  segmentId: EntityId | null;

  /** Lifecycle status. Broadcasts created here are always drafts. */
  status: BroadcastStatus;

  /** When the broadcast is scheduled to send */
  scheduledAt: Timestamp | null;

  /** The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the condition copied then (ADR 0065). */
  recipients?: int32;

  /** The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only. */
  unsent?: int32;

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

/** A broadcast as its Channel's own endpoints answer it (ADR 0210): its content is that Channel's */
model BroadcastOf<Content> {
  /** Unique identifier */
  id: EntityId;

  /** Internal broadcast name */
  name: string;

  /** What the broadcast says, in the shape of its Channel */
  content: Content;

  /** Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). All contacts is a segment whose condition is empty. Once the broadcast leaves draft it holds a copy of the segment's condition taken then, and this names the segment only as where its audience came from. */
  segmentId: EntityId | null;

  /** Lifecycle status. Broadcasts created here are always drafts. */
  status: BroadcastStatus;

  /** When the broadcast is scheduled to send */
  scheduledAt: Timestamp | null;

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

/** The fields every Channel's create takes beside its content (ADR 0210) */
model CreateBroadcastFields {
  /** Internal broadcast name */
  name: Name;

  /** The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 422 until an update or a change of its segment names one. An archived segment is refused with 422. */
  segmentId?: EntityId;

  /** Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 422. */
  integrationId?: EntityId | null;
}

/** The fields every Channel's update takes beside its content (ADR 0210): an omitted field keeps its value, null clears it */
model UpdateBroadcastFields {
  /** The broadcast's `revision` the edit was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** Internal broadcast name */
  name?: Name;

  /** The segment the broadcast goes to. A change to an archived segment is refused with 422; the stored one written again is kept, archived or not. */
  segmentId?: EntityId;

  /** Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 422; the stored one written again is kept. */
  integrationId?: EntityId | null;
}

/** Request body for setting a broadcast's Segment */
model SetBroadcastSegmentInput {
  /** The broadcast's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** The Segment to send to */
  segmentId: EntityId;
}

/**
 * Delivery report of a broadcast, per Channel (ADR 0080). A figure the broadcast's Channel does
 * not report is null, never zero: Telegram reports no delivered, opened, bounced or complained
 * count and so no open rate; SMS reports delivered and undelivered, and no opened, bounced or
 * complained count or open rate; only SMS reports undelivered.
 */
model BroadcastReport {
  /** Lifecycle status */
  status: BroadcastStatus;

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

  /** Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over */
  pendingCount: int32;

  /** Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled. */
  cancelledCount: int32;

  /** Tracked messages that were opened; null on a Channel that cannot tell */
  openedCount: OpenCount | null;

  /** Distinct tracked messages opened by a machine. Null when the Channel does not report opens, or when Events from the start of sending may have expired. */
  machineOpenedCount: OpenCount | null;

  /** How long Events are kept, in whole days. Zero means they are kept forever. */
  eventsRetentionDays: int32;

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

  /** The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Null off email, and once message retention has frozen the figures (ADR 0143): the messages the rows are read from are gone. */
  mailboxProviders: MailboxProviderFigures[] | null;
}

/** Filter of the broadcast list */
model BroadcastsListFilter {
  /** true lists the archived broadcasts instead of the kept ones; the default hides them */
  @query archived?: boolean;

  /** Only the broadcasts on this Channel; every Channel when absent */
  @query channel?: BroadcastChannel;
}

/** A broadcast is archived, never deleted (ADR 0100). An archived broadcast is read-only until it
 * is unarchived: an update, a change of its Segment or a schedule of one is a 409. */
@tag("Broadcasts")
interface Broadcasts
  extends ExternalCrudArchivable<
      BroadcastResource,
      CreateBroadcastInput,
      UpdateBroadcastInput,
      ApiTokenScope.broadcastsRead,
      ApiTokenScope.broadcastsWrite,
      BroadcastsListFilter
    > {
  /** Set the Segment of a draft broadcast, which chooses its audience. Does not send. An archived broadcast is a 409. */
  @action("segment")
  @put
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  setSegment(
    ...ResourceParameters<BroadcastResource>,
    @body body: SetBroadcastSegmentInput,
  ): BroadcastResource | Problem;

  /** Send a rendered preview with sample merge data to a single address: an email broadcast to the `email` given, an SMS broadcast to the `phone` given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Telegram has no Test send (ADR 0080), so a Telegram broadcast is a 422. Through a Connection without mcp:send, only to the email address of the User the Connection acts for, and never to a phone (ADR 0132). */
  @action("test-send")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  testSend(
    ...ResourceParameters<BroadcastResource>,
    @body body: TestSendBroadcastInput,
  ): NoContentResponse | Problem;

  /** Schedule a draft or scheduled broadcast to send to its audience at a future time. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft copies its segment's condition: recipients are resolved at send time from that copy, so a later edit of the segment changes nothing for it, and rescheduling keeps it. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156). Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @action("schedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  schedule(
    ...ResourceParameters<BroadcastResource>,
    @body body: ScheduleBroadcastInput,
  ): BroadcastResource | Problem;

  /** Cancel a scheduled broadcast and return it to draft, dropping the copy of its segment's condition: scheduling again copies the segment's current one. Anything but a scheduled broadcast is a 409. Send-class: needs the broadcasts:send scope, and mcp:send over MCP. */
  @action("unschedule")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsSend])
  @effect(Effect.send)
  unschedule(...ResourceParameters<BroadcastResource>):
    | BroadcastResource
    | Problem;

  /** Cancel a sending broadcast (ADR 0150): it moves to `cancelled`, final, and no recipient without a message gets one afterwards. A message already handed to the provider goes out, since a provider cannot be called back. The answer carries `unsent`, the recipients left unsent. A held broadcast is sending and is cancelled like any other. Anything but a sending broadcast is a 409. Not send-class: it only narrows reach, so it needs broadcasts:write, and over MCP no mcp:send. */
  @action("cancel")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  cancel(...ResourceParameters<BroadcastResource>): BroadcastResource | Problem;

  /** Read what scheduling the broadcast would approve (ADR 0132): every author of a change to it since it was last scheduled or sent, and the revision that was read on. It warns and never blocks: Schedule does not need it read. A draft whose audience is not chosen has no review: it is a 422 naming `segmentId`, as Schedule would be. Not send-class: over MCP no mcp:send. */
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  review(...ResourceParameters<BroadcastResource>): BroadcastReview | Problem;

  /** Read the delivery report: sent, skipped, failed, opened and clicked counts, the orders and revenue credited to the broadcast and its Revenue per recipient */
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  report(...ResourceParameters<BroadcastResource>): BroadcastReport | Problem;
}

@@doc(
  Broadcasts.archive,
  "Archive a draft, sent, failed or cancelled broadcast: it leaves the list but keeps its report and figures, and can be unarchived. A scheduled or sending broadcast is work in flight and cannot be archived (409). Archiving an archived broadcast changes nothing."
);

@@doc(
  Broadcasts.unarchive,
  "Bring an archived broadcast back to the list, in the status it had"
);

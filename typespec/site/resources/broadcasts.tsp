import "../../common/mailbox-providers.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * Delivery figures of a broadcast, derived from its recipients and their messages, per Channel
 * (ADR 0080): every Channel reports recipients, sent, skipped, failed, pending, clicked and
 * unsubscribed. A figure the broadcast's Channel does not report is null, never zero: Telegram
 * reports no delivered, opened, bounced or complained count and so no delivery or open rate; SMS
 * reports delivered and undelivered, and no opened, bounced or complained count, delivery or open
 * rate; only SMS reports undelivered.
 */
model SiteBroadcastStats {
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

  /** Messages handed to the provider ÷ recipients targeted (0–1); null on a Channel that reports no delivery */
  deliveryRate: float32 | null;

  /** Unique opens ÷ tracked messages sent (0–1); null on a Channel that reports no opens */
  openRate: OpenRate | null;

  /** Unique clicks ÷ tracked messages sent (0–1) */
  clickRate: float32;

  /** Unique clicks ÷ unique opens (0–1); null on a Channel that reports no opens */
  clickToOpenRate: OpenRate | null;

  /** Unsubscribes ÷ messages sent (0–1) */
  unsubscribeRate: float32;

  /** Send failures ÷ recipients targeted (0–1) */
  failureRate: float32;
}

/** What slows a sending broadcast */
enum SiteBroadcastLimit {
  /** The Workspace's Send cap, set by the platform: the recipients beyond what it lets out today go out over the following days */
  sendCap,

  /** The Provider limit of the Integration it sends through: recipients go out at an even interval */
  providerLimit,
}

/**
 * How far a sending broadcast has got. A broadcast limited by its Integration's Provider
 * limit is paced: recipients go out at an even interval. The Workspace's Send cap lets a
 * day's worth out at a time. The estimate is derived on the server from both, the later
 * of the two, and `limitedBy` says which one it is.
 */
model SiteBroadcastProgress {
  /** Recipients already decided: sent, skipped or failed */
  processedCount: int32;

  /** Recipients still waiting to be sent */
  remainingCount: int32;

  /**
   * When the last remaining recipient is expected to be sent. Null when it is not
   * knowable: the broadcast is on hold, or nothing limits it.
   */
  estimatedCompletionAt: Timestamp | null;

  /** What slows the broadcast and sets the estimate; null when nothing does or it is on hold */
  limitedBy: SiteBroadcastLimit | null;
}

/**
 * Delivery figures on the single Broadcast read, including opens counted over retained Events and
 * the revenue credited to it, which no list reads (ADR 0191).
 */
model SiteBroadcastDetailStats {
  ...SiteBroadcastStats;

  /** Orders credited to the Broadcast and their net revenue (ADR 0064) */
  revenue: MessageRevenue;

  /** The Broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact */
  revenuePerRecipient: RevenuePerRecipient;

  /** Distinct tracked messages opened by a machine. Null when the Channel does not report opens, or when Events from the start of sending may have expired. */
  machineOpenedCount: OpenCount | null;

  /** How long Events are kept, in whole days. Zero means they are kept forever. */
  eventsRetentionDays: int32;

  /** The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Null off email, and once message retention has frozen the figures (ADR 0143): the messages the rows are read from are gone. */
  mailboxProviders: MailboxProviderFigures[] | null;
}

/**
 * Email's content of a broadcast as its editor holds it (ADR 0203): read with the broadcast and
 * written whole by an update. A text with no value is an empty string.
 */
model SiteEmailBroadcastContent {
  /** The Channel the content is for: the broadcast's own, which an update cannot change */
  channel: "email";

  /** Email subject line */
  @untrusted
  subject: string;

  /** Sender display name; empty for the integration's default */
  @untrusted
  fromName: string;

  /** Sender email address; empty for the integration's default. A new value must be an address on a verified Sending domain of the workspace, or the write is a 422; an unchanged one is not checked again, so a draft whose domain lost verification stays editable. */
  @maxLength(320)
  fromEmail: string;

  /** HTML body with Liquid merge tags. While `doc` is set the server renders the body from it and does not read this one. */
  @untrusted
  body: string;

  /** The editor's JSON document the body is built from, an opaque object checked by the server against the schema `email_schema` returns; null when the body is written as HTML. A document that cannot be rendered is a 422 with the reason, and nothing is stored. */
  @untrusted
  doc: EditorDocument | null;
}

model SiteEmailBroadcastContentInput is SiteEmailBroadcastContent;

/** Telegram's content of a broadcast as its editor holds it (ADR 0203) */
model SiteTelegramBroadcastContentOf<Button> {
  /** The Channel the content is for: the broadcast's own, which an update cannot change */
  channel: "telegram";

  /** The message text in Telegram's HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one) */
  @untrusted
  text: string;

  /** An https image sent with the message, the text being its caption of at most 1024 characters; empty for a text message */
  @untrusted
  imageUrl: string;

  /** Up to 8 link buttons under the message, one per row, in order */
  @maxItems(8)
  buttons: Button[];

  /** Whether a link in the text unfolds a preview; no effect with an image */
  linkPreview: boolean;

  /** The label of an unsubscribe button under the message, up to 64 characters; empty for none. Pressing it is the person's Channel-wide Telegram opt-out. */
  @untrusted
  @maxLength(64)
  unsubscribeButton: string;
}

model SiteTelegramBroadcastContent
  is SiteTelegramBroadcastContentOf<TelegramButton>;
model SiteTelegramBroadcastContentInput
  is SiteTelegramBroadcastContentOf<TelegramButtonInput>;

/** SMS's content of a broadcast as its editor holds it (ADR 0203) */
model SiteSmsBroadcastContent {
  /** The Channel the content is for: the broadcast's own, which an update cannot change */
  channel: "sms";

  /** The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on. */
  @untrusted
  text: string;

  /** Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `sms.clicked` (ADR 0083) */
  linkTracking: boolean;
}

model SiteSmsBroadcastContentInput is SiteSmsBroadcastContent;

/** What a broadcast says, in the shape of its Channel, discriminated by `channel` (ADR 0078) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union SiteBroadcastContent {
  email: SiteEmailBroadcastContent,
  telegram: SiteTelegramBroadcastContent,
  sms: SiteSmsBroadcastContent,
}

/** What a broadcast says, in the shape of its Channel, discriminated by `channel` (ADR 0078) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union SiteBroadcastContentInput {
  email: SiteEmailBroadcastContentInput,
  telegram: SiteTelegramBroadcastContentInput,
  sms: SiteSmsBroadcastContentInput,
}

/** The fields of a broadcast its editor writes: read with the broadcast as they are, and written whole by an update (ADR 0203) */
model SiteBroadcastFieldsOf<Content> {
  /** Internal broadcast name */
  name: Name;

  /** What the broadcast says, in the shape of its Channel */
  content: Content;

  /**
   * The segment the broadcast goes to; null while its audience is not chosen, which Send,
   * Schedule and the review refuse (ADR 0202). Once the broadcast leaves draft it holds a copy of
   * the segment's condition taken then, and this names the segment only as where its audience
   * came from. A change to an archived segment is refused with 422; the stored one written again
   * is kept, archived or not.
   */
  segmentId: EntityId | null;

  /** Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 422; the stored one written again is kept. */
  integrationId: EntityId | null;
}

/**
 * The delivery figures every Channel reports of a broadcast, derived from its recipients and their
 * messages: each Channel's figures spread them beside the figures of its own (ADR 0210).
 */
model SiteBroadcastFigures {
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

/** What a broadcast earned, on its own read (ADR 0064, ADR 0191): every Channel's figures spread it */
model SiteBroadcastRevenue {
  /** Orders credited to the Broadcast and their net revenue (ADR 0064) */
  revenue: MessageRevenue;

  /** The Broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact */
  revenuePerRecipient: RevenuePerRecipient;
}

/** What every Channel's broadcast shows beside the fields its editor writes: its lifecycle and its figures, which each Channel's resource spreads (ADR 0210) */
model SiteBroadcastStateOf<Figures> {
  /** Unique identifier */
  id: EntityId;

  /** Lifecycle status */
  status: BroadcastStatus;

  /** Why sending is currently held, when it is */
  holdReason: HoldReason | null;

  /** When the broadcast is scheduled to send */
  scheduledAt: Timestamp | null;

  /** When the broadcast finished sending */
  sentAt: Timestamp | null;

  /** When the broadcast failed */
  failedAt: Timestamp | null;

  /** Delivery figures, those of the broadcast's Channel */
  stats: Figures;

  /** Progress and ETA while the broadcast is sending; null otherwise */
  progress: SiteBroadcastProgress | null;

  /** When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived. */
  archivedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): Send now and Schedule name it; an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** The fields every Channel's create takes beside its content (ADR 0210) */
model SiteCreateBroadcastFields {
  /** Internal broadcast name */
  name: Name;

  /** The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 422 until an update names one. An archived segment is refused with 422. */
  segmentId?: EntityId;

  /** Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 422. */
  integrationId?: EntityId | null;
}

/** Request body for updating a draft broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteBroadcastResource)
model SiteUpdateBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteBroadcastContentInput>;
}

/** Broadcast resource used by the site UI */
@resource("broadcasts")
@segment("broadcasts")
@parentResource(SiteWorkspaceResource)
model SiteBroadcastResource is SiteBroadcastOf<SiteBroadcastStats>;

/** The Broadcast on its single read. */
model SiteBroadcastDetail is SiteBroadcastOf<SiteBroadcastDetailStats>;

model SiteBroadcastOf<Stats> {
  /** Unique identifier */
  @key
  id: EntityId;

  ...SiteBroadcastFieldsOf<SiteBroadcastContent>;

  /** The Channel the broadcast sends on, fixed when it was created */
  channel: BroadcastChannel;

  /** Version of the editor that rendered the email document; null without one */
  editorVersion: string | null;

  /** Warnings of the lint over the stored email content (ADR 0040); set on the single read of a draft and on the response of a save, never block a save or Schedule */
  warnings?: LintFinding[];

  /** Lifecycle status */
  status: BroadcastStatus;

  /** Why sending is currently held, when it is */
  holdReason: HoldReason | null;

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

  /** Delivery counters */
  stats: Stats;

  /** Progress and ETA while the broadcast is sending; null otherwise. Returned by get and send only, never by the list */
  progress: SiteBroadcastProgress | null;

  /** When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived. */
  archivedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): Send now and Schedule name it; an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** What a test send did: on email the address the preview went out from */
model SiteTestSendBroadcastResult {
  /**
   * The From address of an email preview. A Workspace with a verified Sending domain gets its own
   * domain; one without gets the System sender, which is not the address Contacts will see.
   * Absent on SMS: the text goes out from the sender of the broadcast's Integration.
   */
  from?: EmailAddress;

  /**
   * true when the Workspace's default Integration keeps what it is sent (a Test inbox): the
   * preview was captured there, not sent to the address named. Always false on SMS.
   */
  captured: boolean;
}

/** Request body for the share of a broadcast's audience outside its Sending window: the audience, as the segment preview names it, and a moment */
model SiteBroadcastOutsideWindowInput {
  /** The condition of the broadcast's segment */
  condition: SegmentConditionInput;

  /** The broadcast's Channel */
  channel: BroadcastChannel;

  /** The Integration the broadcast routes through; null or absent is the Channel's default */
  integrationId?: EntityId | null;

  /** The local date and time the broadcast would be scheduled at, read in the Workspace time zone as Schedule reads it; absent is now */
  scheduledAt?: LocalDateTime;
}

/** A local date and time, `YYYY-MM-DDTHH:MM` in whole minutes, read in the Workspace time zone
 * (`2027-01-15T09:30`): the value of a browser's `datetime-local` input, which the console schedules
 * at (ADR 0206) */
@pattern("^\\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\\d|3[01])T([01]\\d|2[0-3]):[0-5]\\d$")
scalar LocalDateTime extends string;

/** Request body for scheduling a broadcast from the console: the time as the Workspace's clock reads it (ADR 0206) */
model SiteScheduleBroadcastInput {
  /** The broadcast's `revision` the schedule was made on (ADR 0119): the one its review approved, so a broadcast changed since is a 409 revision_changed and is not scheduled */
  revision: Revision;

  /** The local date and time the broadcast sends at, read in the Workspace time zone (UTC while none is set). A time a daylight-saving change skips is the first moment after the gap; one it repeats is the first of the two. */
  scheduledAt: LocalDateTime;
}

/** How many of a broadcast's recipients the Sending window would hold at a moment (ADR 0134) */
model SiteBroadcastOutsideWindowResult {
  /**
   * How many of the recipients the broadcast would take would wait for their Sending window to
   * open. A recipient whose zones are never open at once is skipped (no_local_time), not counted.
   * Always 0 on email and Telegram, which no window holds.
   */
  held: int32;

  /** When the last of them is reached: the latest moment their windows open. Absent when none is held. */
  reachedAt?: Timestamp;
}

/** The order of the broadcast list */
enum SiteBroadcastsOrder {
  /** The newest first: the default */
  newest,

  /** The one scheduled soonest first; a broadcast with no schedule after every scheduled one */
  scheduledSoonest,

  /** The one sent last first; a broadcast not sent yet after every sent one */
  sentLatest,
}

/** Filter of the broadcast list */
model SiteBroadcastsListFilter {
  /** true lists the archived broadcasts instead of the kept ones; the default hides them */
  @query archived?: boolean;

  /** Keeps the broadcasts whose name contains this text, ignoring case */
  @query name?: string;

  /** Only the broadcasts in one of these statuses; every status when absent */
  @query(#{ explode: true }) status?: BroadcastStatus[];

  /** Only the broadcasts on this Channel; every Channel when absent */
  @query channel?: BroadcastChannel;

  /** The order of the list: `newest` when absent */
  @query order?: SiteBroadcastsOrder;
}

/**
 * A broadcast is archived, never deleted (ADR 0100). An archived broadcast is read-only until it
 * is unarchived: an update, a send or a schedule of one is a 409.
 */
@tag("Site Broadcasts")
interface SiteBroadcasts
  extends WorkspaceCrudArchivable<
      SiteBroadcastResource,
      CreateBroadcastInput,
      SiteUpdateBroadcastInput,
      #[],
      #[],
      SiteBroadcastsListFilter,
      SiteBroadcastDetail
    > {
  /** Send a broadcast immediately. A draft copies its segment's condition, which its recipients are resolved from; an archived segment is refused. An archived broadcast is a 409, and so is one past draft and scheduled, and one changed since the `revision` it names (revision_changed): nothing is sent. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (ADR 0156). */
  @action("send")
  @autoRoute
  @requiresPermissions(#[])
  send(
    ...ResourceParameters<SiteBroadcastResource>,
    @body body: RevisionInput,
  ): SiteBroadcastResource | Problem;

  /** Schedule a broadcast to send at a future time, a local date and time read in the Workspace time zone (ADR 0206). The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft copies its segment's condition: recipients are resolved at send time from that copy, so a later edit of the segment changes nothing for it, and rescheduling keeps it. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused. An archived broadcast is a 409 too, and so is one past draft and scheduled, and an email broadcast while the Workspace has no postal address (postal_address_required, ADR 0156). */
  @action("schedule")
  @autoRoute
  @requiresPermissions(#[])
  schedule(
    ...ResourceParameters<SiteBroadcastResource>,
    @body body: SiteScheduleBroadcastInput,
  ): SiteBroadcastResource | Problem;

  /**
   * Cancel a sending broadcast (ADR 0150): it moves to `cancelled`, final, and no recipient without
   * a message gets one afterwards. A message already handed to the provider goes out, since a
   * provider cannot be called back. The answer carries `unsent`, the recipients left unsent. A held
   * broadcast is sending and is cancelled like any other. Anything but a sending broadcast is a 409.
   */
  @action("cancel")
  @autoRoute
  @requiresPermissions(#[])
  cancel(...ResourceParameters<SiteBroadcastResource>):
    | SiteBroadcastResource
    | Problem;

  /**
   * The share of a broadcast's audience its Sending window would hold if it were sent at
   * `scheduledAt` (ADR 0134): how many of the recipients the segment preview counts for the Channel
   * and Integration would wait for their window, judged in every zone their number may be in and
   * their own time zone, and when the last of them is reached. A condition that does not compile is
   * a 422.
   */
  @collectionAction(SiteBroadcastResource, "outside-window")
  @autoRoute
  @requiresPermissions(#[])
  outsideWindow(
    ...ResourceCollectionParameters<SiteBroadcastResource>,
    @body body: SiteBroadcastOutsideWindowInput,
  ): SiteBroadcastOutsideWindowResult | Problem;

  /**
   * What sending or scheduling the broadcast would approve (ADR 0132): every author of a change to
   * it since it was last scheduled or sent, and the revision that was read on. It warns and never
   * blocks: Send and Schedule do not need it read. A draft whose audience is not chosen has no
   * review: it is a 422 naming `segmentId`, as Send and Schedule would be (ADR 0203).
   */
  @action("review")
  @get
  @autoRoute
  @requiresPermissions(#[])
  review(...ResourceParameters<SiteBroadcastResource>):
    | BroadcastReview
    | Problem;

  /**
   * Send a one-off rendered preview to a single address: an email broadcast to the `email` given,
   * an SMS broadcast to the `phone` given, through the broadcast's Integration. It skips
   * Send-eligibility and leaves no message and no figure. Telegram has no Test send, the author
   * would need a Binding of their own (ADR 0080), so a Telegram broadcast is a 422. While the
   * Workspace has no verified Sending domain an email preview goes from the System sender and only
   * to the asking User's own address (ADR 0041): another address is refused with 422, the System
   * sender's caps answer 429.
   */
  @action("test-send")
  @autoRoute
  @requiresPermissions(#[])
  testSend(
    ...ResourceParameters<SiteBroadcastResource>,
    @body body: TestSendBroadcastInput,
  ): SiteTestSendBroadcastResult | Problem;
}

@@doc(
  SiteBroadcasts.archive,
  """
    Archive a draft, sent, failed or cancelled broadcast: it leaves the list, keeps its report, tracking and
    figures, and can be unarchived. A scheduled or sending broadcast is work in flight and cannot
    be archived (409). Archiving an archived broadcast changes nothing.
    """
);

@@doc(
  SiteBroadcasts.unarchive,
  "Bring an archived broadcast back to the list, in the status it had"
);

/** A broadcast's per-link click figures, most clicked first */
model SiteBroadcastLinkClicksList {
  /** One entry per clicked link */
  items: LinkClicks[];
}

@route("/workspaces/{workspaceId}/broadcasts/{broadcastId}/links")
@tag("Site Broadcasts")
namespace SiteBroadcastLinks {
  /**
   * The links of a broadcast that were clicked, with a count each, most clicked first. The counts
   * come from the `email.clicked` Events, so they cover the Event retention window; the unique
   * click figure in the broadcast's stats does not.
   */
  @get
  @requiresPermissions(#[])
  op list(@path workspaceId: EntityId, @path broadcastId: EntityId):
    | SiteBroadcastLinkClicksList
    | Problem;
}

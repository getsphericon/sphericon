import "../transport/mailbox-providers.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** One reason the frontend cannot Schedule or Send this Broadcast. */
model SiteReviewRefusal {
  /** A distinction the frontend uses when it offers a recovery action. */
  code?: SiteErrorCode;

  /** What is wrong, as Schedule words it. */
  message: string;

  /** The name of the form field at fault, when the refusal belongs to one field. */
  field?: string;
}

/** How the review reads the `at` of a planned start, as the frontend's schedule names it (ADR 0157) */
enum SiteReviewStartKind {
  moment,
  localTime,
}

/** The start a review is asked about (ADR 0272) */
model SiteReviewPlannedStart {
  /** The local date and time the broadcast is planned to start at, read as `kind` says: the Send cap and the Provider limit are judged at that time, and the scheduled broadcasts that start earlier count. Absent judges a draft now and a scheduled broadcast at its own time; a time in the past counts as now */
  @query at?: LocalDateTime;

  /** `moment` (also when absent) reads `at` on the Workspace's clock; `localTime` in each recipient's time zone, so the send starts when it comes in UTC+14 */
  @query kind?: SiteReviewStartKind;
}

/** The Broadcast review with form-ready reasons Schedule and Send would refuse it. */
model SiteBroadcastReview {
  /** The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve */
  revision: Revision;

  /** Every author of a change to the broadcast since it was last scheduled or sent, earliest first */
  authors: Author[];

  /** Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment */
  segmentAuthor?: Author;

  /** The segment the broadcast is sent to as the review read it, the one `recipients` and `leftOutUnverified` are of: absent while no segment is chosen */
  segmentId?: EntityId;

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

  /** Every reason Schedule and Send would refuse the broadcast now, using form field names; empty for a broadcast that is ready */
  refusals: SiteReviewRefusal[];

  /** Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap or the Provider limit, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap, the Provider limit and the Variants of a Split test */
  warnings: ReviewWarning[];
}

/** What slows a sending broadcast */
enum SiteBroadcastLimit {
  /** The Workspace's Send cap, set by the platform: broadcasts use a day's part of it, wait until messages come back about a day later, and go on */
  sendCap,

  /** The Provider limit of the Connection it sends through: recipients go out at its rate per second, and wait as under the Send cap once broadcasts have used their part of its maximum per 24 hours */
  providerLimit,

  /** The Local-time schedule: recipients are sent at their local time, and the last of them is due then (ADR 0157) */
  localTime,
}

/**
 * How far a sending broadcast has got. Recipients go out at the rate per second of the Provider
 * limit, until broadcasts have used their part of a maximum per 24 hours (ADR 0406), the Provider
 * limit's or the Workspace's Send cap; then sending waits and goes on by itself at `resumesAt`. The
 * estimate is derived on the server from all of them and from what the other sending broadcasts under
 * the same limits have left, and `limitedBy` says which one decides.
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

  /** About when sending goes on, while broadcasts have used their part of a maximum per 24 hours; null while the broadcast waits for none */
  resumesAt: Timestamp | null;

  /** The limit `resumesAt` waits for; without one, what slows the broadcast and sets the estimate. Null when nothing does or it is on hold */
  limitedBy: SiteBroadcastLimit | null;
}

/**
 * Email's content, a Variant of a broadcast, as its editor holds it (ADR 0203): read with the broadcast and
 * written whole by an update. A text with no value is an empty string.
 */
model SiteEmailBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  /** The Channel the content is for: the broadcast's own, which an update cannot change */
  channel: "email";

  /** Email subject line */
  @untrusted
  subject: string;

  /** The line an inbox shows after the subject; empty for none */
  @untrusted
  previewText: string;

  /** The message's style, copied from the Brand kit when the broadcast was made */
  style: MessageStyle;

  /** Sender display name; empty for the integration's default */
  @untrusted
  fromName: string;

  /** HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null */
  @untrusted
  body: string;

  /** The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written */
  @untrusted
  doc: EmailBlock[] | null;
}

/**
 * Email's content, a Variant of a broadcast, as its editor writes it whole (ADR 0203): the server renders the
 * body from it, and the read's `body` is taken and ignored (ADR 0206).
 */
@takesTheRead(SiteEmailBroadcastVariant)
model SiteEmailBroadcastVariantInput {
  /** The id of the Variant the editor read; omitted is the Variant at its place in the list when no Variant names an id, else a new one. An id the Broadcast has no Variant of is refused with 400. */
  id?: EntityId;

  /** The Channel the content is for: the broadcast's own, which an update cannot change */
  channel: "email";

  /** Email subject line */
  subject: string;

  /** The line an inbox shows after the subject; empty for none */
  previewText: PreviewText;

  /** The message's style */
  style: MessageStyleInput;

  /** Sender display name; empty for the integration's default */
  fromName: string;

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. Null is as omitted: the stored one stays. */
  doc?: EmailBlock[] | null;
}

/** Telegram's content, a Variant of a broadcast, as its editor holds it (ADR 0203) */
model SiteTelegramBroadcastVariantOf<Button> {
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

model SiteTelegramBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  ...SiteTelegramBroadcastVariantOf<TelegramButton>;
}

model SiteTelegramBroadcastVariantInput {
  /** The id of the Variant the editor read; omitted is the Variant at its place in the list when no Variant names an id, else a new one. An id the Broadcast has no Variant of is refused with 400. */
  id?: EntityId;

  ...SiteTelegramBroadcastVariantOf<TelegramButtonInput>;
}

/** SMS's content, a Variant of a broadcast, as its editor holds it (ADR 0203) */
model SiteSmsBroadcastVariantFields {
  /** The Channel the content is for: the broadcast's own, which an update cannot change */
  channel: "sms";

  /** The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on. */
  @untrusted
  text: string;

  /** Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083) */
  linkTracking: boolean;
}

model SiteSmsBroadcastVariant {
  /** The Variant's id, which an update may send back */
  id: EntityId;

  ...SiteSmsBroadcastVariantFields;
}

model SiteSmsBroadcastVariantInput {
  /** The id of the Variant the editor read; omitted is the Variant at its place in the list when no Variant names an id, else a new one. An id the Broadcast has no Variant of is refused with 400. */
  id?: EntityId;

  ...SiteSmsBroadcastVariantFields;
}

/** The fields every Channel's editor writes beside its content: read with the broadcast as they are, and written whole by an update (ADR 0203, ADR 0210) */
model SiteBroadcastFields {
  /** Internal broadcast name */
  name: Name;

  /**
   * The segment the broadcast goes to; null while its audience is not chosen, which Send,
   * Schedule and the review refuse (ADR 0149). Once the broadcast leaves draft it pins the
   * segment's latest version (`segmentVersion`), which its recipients are resolved from. A change to an archived segment is refused with 400; the stored one written again
   * is kept, archived or not.
   */
  segmentId: EntityId | null;

  /** The topic the broadcast belongs to (ADR 0276); null for none. It is chosen while the broadcast is a draft and fixed with its content. An unknown or archived topic is refused with 400; the stored one written again is kept. */
  topicId: EntityId | null;

  /** Sending integration, of the broadcast's Channel; null means the Channel's default. A change to an archived integration, or to one of another Channel, is refused with 400; the stored one written again is kept. */
  integrationId: EntityId | null;

  /** The percent of the audience that receives a Split test's test share, 10 to 100. Read while the broadcast has more than one Variant, where null takes `splitTestDefaults` */
  testShare: SplitTestShare | null;

  /** What a Split test's Winner is picked by. Null takes `splitTestDefaults` on a Split test */
  winnerMetric: WinnerMetric | null;

  /** How many hours the test window stays open, 1 to 72. Null takes the one of the Winner metric in `splitTestDefaults` */
  testDuration: SplitTestHours | null;
}

/** The fields of a broadcast its editor writes: those every Channel's has and its content, read with the broadcast as they are, and written whole by an update (ADR 0203) */
model SiteBroadcastFieldsOf<Variant> {
  ...SiteBroadcastFields;

  /** What the broadcast says: its Variants, each in the shape of its Channel (ADR 0152). One, or up to 8 for a Split test. */
  @minItems(1)
  @maxItems(8)
  variants: Variant[];
}

/** What a broadcast earned, on its own read (ADR 0064, ADR 0191): every Channel's figures spread it */
model SiteBroadcastRevenue {
  /** Orders credited to the Broadcast and their net revenue (ADR 0064) */
  revenue: MessageRevenue;

  /** The Broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact */
  revenuePerRecipient: RevenuePerRecipient;
}

/** Where a broadcast is in its lifecycle: what its summary and every Channel's resource show of it (ADR 0210) */
model SiteBroadcastLifecycle {
  /** Where the broadcast is in its sending */
  sendState: BroadcastSendState;

  /** The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one */
  segmentVersion: VersionNumber | null;

  /** Why sending is currently held, when it is */
  holdReason: HoldReason | null;

  /** What a broadcast held `template_unavailable` waits for; null for any other broadcast */
  templateHold: TemplateHoldStanding | null;

  /** When the broadcast is scheduled to send, or null while it is not scheduled */
  schedule: BroadcastSchedule | null;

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

  /** The revision of the state this answer shows (ADR 0119): Send now and Schedule name it; an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** The figures every Channel's broadcast reports on its own read, and what it earned: each Channel's figures spread them and add its own (ADR 0210) */
model SiteBroadcastFigures {
  ...BroadcastFigures;
  ...SiteBroadcastRevenue;
  ...BroadcastDue;

  /** Each Result after a click (ADR 0404) */
  @maxItems(20)
  results: WorkspaceResultNamedFigure[];

  /** The figures of each Variant of a Split test, in the Variants' order; empty for a broadcast that is no Split test */
  @maxItems(8)
  variants: BroadcastVariantFigures[];
}

/** How many hours a Split test lasts by default, by its Winner metric */
model SiteSplitTestDefaultDurations {
  /** Picked by `click_rate` */
  onClickRate: SplitTestHours;

  /** Picked by `revenue_per_recipient` */
  onRevenue: SplitTestHours;
}

/** What a Split test takes for each setting left empty (ADR 0152), for an editor to show */
model SiteSplitTestDefaults {
  testShare: SplitTestShare;
  winnerMetric: WinnerMetric;
  testDuration: SiteSplitTestDefaultDurations;
}

/** What every Channel's broadcast shows beside the fields its editor writes and its figures: its lifecycle and its progress (ADR 0210) */
model SiteBroadcastState {
  /** Unique identifier */
  @key("broadcastId")
  id: EntityId;

  ...SiteBroadcastLifecycle;

  /** Whether a person can pick the Winner of its Split test now: until one is picked, while it is sending or, with no rest left to wait, sent */
  winnerPickable: boolean;

  /** What its Split test takes for a setting left empty */
  splitTestDefaults: SiteSplitTestDefaults;

  /** Progress and ETA while the broadcast is sending; null otherwise */
  progress: SiteBroadcastProgress | null;
}

/** What every Channel's broadcast shows beside the fields its editor writes: its state and its figures, which each Channel's resource spreads (ADR 0210) */
model SiteBroadcastStateOf<Figures> {
  ...SiteBroadcastState;

  /** Delivery figures, those of the broadcast's Channel */
  stats: Figures;
}

/**
 * A broadcast of any Channel, as the list, its shared read and every operation every Channel shares
 * answer it (ADR 0210): its Channel, its lifecycle and the figures every Channel reports, without
 * its content, which its Channel's own read (`/broadcasts/<channel>/{broadcastId}`) answers.
 */
@resource("broadcasts")
@segment("broadcasts")
@parentResource(SiteWorkspaceResource)
model SiteBroadcastSummary {
  /** Unique identifier */
  @key("broadcastId")
  id: EntityId;

  /** Internal broadcast name */
  name: Name;

  /** The Channel the broadcast sends on, fixed when it was created: its own pages and endpoints are this Channel's */
  channel: BroadcastChannel;

  /** The segment the broadcast goes to; null while its audience is not chosen (ADR 0149) */
  segment: SegmentRef | null;

  /** The topic the broadcast belongs to (ADR 0276); null for none */
  topicId: EntityId | null;

  ...SiteBroadcastLifecycle;

  /** The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316). */
  recipients?: int32;

  /** Of `recipients`, how many the test share of a Split test would take; absent for a broadcast that is no Split test */
  testRecipients?: int32;

  /** The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only. */
  unsent?: int32;

  /** The delivery figures every Channel reports; its Channel's own read adds the rest */
  stats: BroadcastFigures;
}

/** The fields every Channel's create takes beside its content (ADR 0210) */
model SiteCreateBroadcastFields {
  /** Internal broadcast name */
  name: Name;

  /** The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0149): Send and Schedule refuse the draft with 400 until an update names one. An archived segment is refused with 400. */
  segmentId?: EntityId;

  /** The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400. */
  topicId?: EntityId | null;

  /** Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400. */
  integrationId?: EntityId | null;

  /** The percent of the audience that receives a Split test's test share, 10 to 100. Read while the broadcast has more than one Variant, where omitted or null takes the default (`splitTestDefaults` of a broadcast) */
  testShare?: SplitTestShare | null;

  /** What a Split test's Winner is picked by. Omitted or null takes the default on a Split test */
  winnerMetric?: WinnerMetric | null;

  /** How many hours the test window stays open, 1 to 72. Omitted or null takes the default of the Winner metric */
  testDuration?: SplitTestHours | null;
}

/** Request body for the share of a broadcast's audience outside its Sending window: the segment it goes to, as the frontend names it, and a moment */
model SiteSendingWindowForecastInput {
  /** The segment the broadcast goes to; the server reads its condition */
  segmentId: EntityId;

  /** The version of the segment to read: the one an armed broadcast pinned. Absent is the segment's latest, which a draft follows (ADR 0316) */
  segmentVersion?: VersionNumber;

  /** The broadcast's Channel */
  channel: BroadcastChannel;

  /** The Integration the broadcast routes through; null or absent is the Channel's default */
  integrationId?: EntityId | null;

  /** What the broadcast would be scheduled by, as Schedule reads it (ADR 0157): a local date and time on the Workspace's clock, or a local time in each recipient's zone, each of whom is judged at its own due moment. Absent is now */
  schedule?: SiteBroadcastScheduleInput;
}

/** A local date and time, `YYYY-MM-DDTHH:MM` in whole minutes, read in the Workspace time zone
 * (`2027-01-15T09:30`): the value of a browser's `datetime-local` input, which the frontend schedules
 * at (ADR 0206) */
@pattern("^\\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\\d|3[01])T([01]\\d|2[0-3]):[0-5]\\d$")
scalar LocalDateTime extends string;

/** Request body for scheduling a broadcast from the frontend: the time as the Workspace's clock reads it (ADR 0206) */
model SiteScheduleBroadcastInput {
  /** The broadcast's `revision` the schedule was made on (ADR 0119): the one its review approved, so a broadcast changed since is a 409 revision_changed and is not scheduled */
  revision: Revision;

  /** What the broadcast is scheduled by */
  schedule: SiteBroadcastScheduleInput;
}

/** The moment form of the frontend's schedule (ADR 0157): a local date and time on the Workspace's clock */
model SiteMomentScheduleInput {
  kind: "moment";

  /** The local date and time the broadcast sends at, read in the Workspace time zone (UTC while none is set). A time a daylight-saving change skips is the first moment after the gap; one it repeats is the first of the two. */
  at: LocalDateTime;
}

/** What the frontend schedules a Broadcast by, by `kind` (ADR 0157) */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SiteBroadcastScheduleInput {
  moment: SiteMomentScheduleInput,
  localTime: LocalTimeScheduleInput,
}

/** How many of a broadcast's recipients the Sending window would hold at a moment (ADR 0134), and the schedule that moment is */
model SiteSendingWindowForecast {
  /**
   * How many of the recipients the broadcast would take would wait for their Sending window to
   * open. A recipient whose zones are never open at once is skipped (no_local_time), not counted.
   * Always 0 on email and Telegram, which no window holds.
   */
  held: int32;

  /** When the last of them is reached: the latest moment their windows open. Absent when none is held. */
  reachedAt?: Timestamp;

  /** The schedule the question named, as the broadcast would show it once scheduled (ADR 0157): for a local time, when the send starts and ends, read on any Channel and whoever is held; null for now */
  schedule: BroadcastSchedule | null;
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
  @query search?: string;

  /** Only the broadcasts in one of these send states; every send state when absent */
  @query(#{ explode: true }) sendState?: BroadcastSendState[];

  /** Only the broadcasts on one of these Channels; every Channel when absent */
  @query(#{ explode: true }) channel?: BroadcastChannel[];

  /** The order of the list */
  @query order?: SiteBroadcastsOrder = SiteBroadcastsOrder.newest;
}

/**
 * A broadcast is archived, never deleted (ADR 0100). An archived broadcast is read-only until it
 * is unarchived: an update, a send or a schedule of one is a 409. What every Channel shares is
 * here; a Channel's create, read, save and Test send are its own (`/broadcasts/<channel>`, ADR 0210).
 */
@tag("Site Broadcasts")
interface SiteBroadcasts {
  /** List the broadcasts of every Channel, each as its summary */
  @listsResource(SiteBroadcastSummary)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SiteBroadcastSummary>,
    ...PageQuery,
    ...SiteBroadcastsListFilter,
  ): Page<SiteBroadcastSummary> | SiteErrorResponse;

  /** Read a broadcast of any Channel as its summary; its Channel's own read answers its content and the rest of its figures */
  @readsResource(SiteBroadcastSummary)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteBroadcastSummary>):
    | SiteBroadcastSummary
    | SiteErrorResponse;

  /**
   * Archive a draft, sent, failed or cancelled broadcast: it leaves the list, keeps its report, tracking and
   * figures, and can be unarchived. A scheduled or sending broadcast is work in flight and cannot
   * be archived (409). Archiving an archived broadcast changes nothing.
   */
  @action("archive")
  @autoRoute
  @requiresPermissions(#[])
  archive(...ResourceParameters<SiteBroadcastSummary>):
    | SiteBroadcastSummary
    | SiteErrorResponse;

  /** Bring an archived broadcast back to the list, in the send state it had */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[])
  unarchive(...ResourceParameters<SiteBroadcastSummary>):
    | SiteBroadcastSummary
    | SiteErrorResponse;

  /** Send a broadcast immediately. Sending pins its segment's latest version (`segmentVersion`), which its recipients are resolved from; an archived segment is refused. An archived broadcast is a 409, and so is one past draft and scheduled, and one changed since the `revision` it names (revision_changed): nothing is sent. Sending arms the broadcast as scheduling does (ADR 0233) and counts no recipients: an email broadcast is a 409 postal_address_required while the Workspace has no postal address (ADR 0156), a 409 consent_statement_required while a Workspace of a `saas` Instance has no Consent statement (ADR 0268), a 409 when the integration it sends through cannot send (disabled or archived, or no default), a 400 naming `fromEmail` while its From (its own, else the integration's) is on no verified sending domain, and a 400 for content its channel cannot send (blank SMS text, Telegram text over its limit). */
  @action("send")
  @autoRoute
  @requiresPermissions(#[])
  send(...ResourceParameters<SiteBroadcastSummary>, @body body: RevisionInput):
    | SiteBroadcastSummary
    | SiteErrorResponse;

  /** Schedule a broadcast to send at a future time, a local date and time read in the Workspace time zone (ADR 0206). The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment's latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused. An archived broadcast is a 409 too, and so is one past draft and scheduled, and an email broadcast while the Workspace has no postal address (postal_address_required, ADR 0156) or, on a `saas` Instance, no Consent statement (consent_statement_required, ADR 0268). An email broadcast whose From (its own, else the integration's) is on no verified sending domain is a 400 naming `fromEmail` (ADR 0233). */
  @action("schedule")
  @autoRoute
  @requiresPermissions(#[])
  schedule(
    ...ResourceParameters<SiteBroadcastSummary>,
    @body body: SiteScheduleBroadcastInput,
  ): SiteBroadcastSummary | SiteErrorResponse;

  /**
   * Return a scheduled broadcast to draft: its schedule and the segment version it pinned
   * (`segmentVersion`) are dropped, and nothing is sent at the scheduled time. Anything but a
   * scheduled broadcast is a 409.
   */
  @action("unschedule")
  @autoRoute
  @requiresPermissions(#[])
  unschedule(...ResourceParameters<SiteBroadcastSummary>):
    | SiteBroadcastSummary
    | SiteErrorResponse;

  /**
   * Cancel a sending broadcast (ADR 0150): it moves to `cancelled`, final, and no recipient without
   * a message gets one afterwards. A message already handed to the provider goes out, since a
   * provider cannot be called back. The answer carries `unsent`, the recipients left unsent. A held
   * broadcast is sending and is cancelled like any other. Anything but a sending broadcast is a 409.
   */
  @action("cancel")
  @autoRoute
  @requiresPermissions(#[])
  cancel(...ResourceParameters<SiteBroadcastSummary>):
    | SiteBroadcastSummary
    | SiteErrorResponse;

  /** Pick the Winner of a Split test by hand (ADR 0152) while its `winnerPickable` is true: the rest of the audience is sent the Winner's content at once, and a broadcast already sent, which has no rest left, only gets its Winner marked. The pick is final, so a second one is a 409, and so is a broadcast that is no Split test or is neither sending nor sent. A Variant the broadcast has none of is a 400 naming `variantId`. */
  @action("pick-winner")
  @autoRoute
  @requiresPermissions(#[])
  pickWinner(
    ...ResourceParameters<SiteBroadcastSummary>,
    @body body: PickBroadcastWinnerInput,
  ): SiteBroadcastSummary | SiteErrorResponse;

  /**
   * Continue a broadcast held for hard bounces (`high_bounces`, ADR 0269) or SMS content refusals
   * (`content_refused`, ADR 0290). The operation lifts the hold, records the member's decision in
   * the Audit log, and wakes the existing pending recipients. The broadcast is never held for
   * that reason again. A stale revision or a broadcast without an applicable hold returns 409.
   * Continue is available in the frontend.
   */
  @action("continue")
  @autoRoute
  @requiresPermissions(#[])
  continue(
    ...ResourceParameters<SiteBroadcastSummary>,
    @body body: RevisionInput,
  ): SiteBroadcastSummary | SiteErrorResponse;

  /**
   * What sending or scheduling the broadcast would approve (ADR 0132, ADR 0272): every author of a
   * change to it since it was last scheduled or sent, and the revision that was read on, the
   * `recipients` it would take now (absent while no audience is chosen) and every reason Schedule
   * would refuse it in `refusals`, each with the code Schedule refuses with and the field at fault
   * (`segmentId`, `fromEmail`), so the confirmation shows them all at once. `at` is the start it is
   * planned for, which the warnings of the maximums per 24 hours are judged at. A broadcast that
   * cannot be sent is still answered with 200; only an unknown broadcast is a 404.
   */
  @action("review")
  @get
  @autoRoute
  @requiresPermissions(#[])
  review(
    ...ResourceParameters<SiteBroadcastSummary>,
    ...SiteReviewPlannedStart,
  ): SiteBroadcastReview | SiteErrorResponse;
}

/** A Result's Events credited to a click of one link (ADR 0404) */
model SiteBroadcastLinkResultCount {
  resultId: EntityId;

  /** Credited Events */
  count: int32;
}

/** One clicked link of a broadcast, with its clicks and the Results that followed them */
model SiteBroadcastLinkClicks {
  ...LinkClicks;

  /** The Results with an Event credited to a click of this link; a Result not named has none */
  @maxItems(20)
  results: SiteBroadcastLinkResultCount[];
}

/** A broadcast's per-link click figures, most clicked first */
model SiteBroadcastLinkClicksList {
  /** One entry per clicked link */
  items: SiteBroadcastLinkClicks[];
}

@tag("Site Broadcasts")
namespace SiteBroadcastLinks {
  /**
   * The links of a broadcast that were clicked, with a count each, most clicked first. The counts
   * come from the broadcast's `message.clicked` Events, so a contact's repeat clicks count each time; the unique click figure in the
   * broadcast's stats counts each clicked message once.
   */
  @get
  @requiresPermissions(#[])
  @action("links")
  @autoRoute
  op list(...ResourceParameters<SiteBroadcastSummary>):
    | SiteBroadcastLinkClicksList
    | SiteErrorResponse;
}

// A calculation that stores nothing is `POST` on the noun it computes and answers 200 (ADR 0330).
// It is routed by hand: the forecast has no id, so it is no resource with a `@key` for `@autoRoute`.
@tag("Site Broadcasts")
interface SiteSendingWindowForecasts {
  /**
   * The share of a broadcast's audience its Sending window would hold if it were sent at
   * `scheduledAt` (ADR 0134): how many of the recipients the segment preview counts for the Channel
   * and Integration would wait for their window, judged in every zone their number may be in and
   * their own time zone, and when the last of them is reached. A condition that does not compile is
   * a 400.
   */
  @post
  @requiresPermissions(#[])
  @effect("read")
  @action("sending-window-forecasts")
  @autoRoute
  create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSendingWindowForecastInput,
  ): SiteSendingWindowForecast | SiteErrorResponse;
}

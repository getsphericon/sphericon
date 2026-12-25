using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Request body for updating a segment from the console: the /api body without its `revision`, which a console write never names (ADR 0205) */
@takesTheRead(SiteSegmentResource)
model SiteUpdateSegmentInput {
  ...OmitProperties<UpdateSegmentInput, "revision">;
}

/** Segment resource used by the site UI */
@resource("segments")
@segment("segments")
@parentResource(SiteWorkspaceResource)
model SiteSegmentResource {
  /** Unique identifier */
  @key("segmentId")
  id: EntityId;

  /** Segment name */
  name: string;

  /** Segment condition: the tree of tests; an empty group matches all contacts */
  condition: SegmentCondition;

  /** When the segment was archived; null while it is kept */
  archivedAt: Timestamp | null;

  /** The number of the segment's latest version (ADR 0316): 1 when it is made, the next number for each save that changes its condition. Separate from `revision`, which every write moves */
  version: VersionNumber;

  /** Every author of a change to the segment's name or condition since it was made, earliest first (ADR 0132): a segment is never approved */
  authors: Author[];

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** Request body for previewing a condition's segment */
model SitePreviewSegmentInput {
  /** Condition; absent means all contacts */
  condition?: SegmentConditionInput;

  /**
   * The Channel of a Broadcast the audience is asked for. When given, the result also counts the
   * recipients the Broadcast would take: the matching contacts it could send to now.
   */
  channel?: BroadcastChannel;

  /** The Integration the Broadcast routes through; null or absent is the Channel's default. Only read with a channel */
  integrationId?: EntityId | null;

  /**
   * The Topic of the Broadcast (ADR 0276); null or absent is none. Only read with a channel: on email
   * and Telegram the recipients leave out the contacts who left the Topic, as the Broadcast's own
   * audience does, and SMS is Channel-wide, so the Topic changes nothing there.
   */
  topicId?: EntityId | null;
}

/** Result of a segment preview: how many deliverable contacts match, and the first of them */
model SitePreviewSegmentResult {
  /** Number of active contacts matching the condition */
  count: int32;

  /** The first five matching contacts, ascending by id: who they are, before the condition is saved */
  contacts: SiteContactResource[];

  /**
   * Number of contacts the condition leaves out because their engagement is unknown: it counts their
   * opens or clicks, and their Destination on that Channel is not tracked now (its Engagement
   * tracking consent, else the Workspace's default). They match neither the test nor its negation.
   */
  unknownEngagement: int32;

  /**
   * Number of matching contacts a Broadcast on the asked Channel would take: on email those with a
   * mailable address, on Telegram those with an eligible Binding on the routed Integration. Absent
   * unless a channel was given.
   */
  recipients?: int32;
}

/** A segment as the site's list shows it: with how many armed uses it has */
model SiteSegmentListItem {
  ...SiteSegmentResource;

  /** How many armed uses the segment has (ADR 0316): the scheduled and sending broadcasts and the published on-site forms, as many as its uses list */
  uses: int32;
}

/** What the Segment list is ordered by */
enum SiteSegmentsSort {
  name,
  updatedAt,
}

/** Filter and order of the Segment list */
model SiteSegmentsListFilter {
  /** true lists the archived segments instead of the kept ones; the default hides them */
  @query archived?: boolean;

  /** Keeps the Segments whose name contains this text, ignoring case */
  @query search?: string;

  /** What the list is ordered by; the default is the id, ascending (ADR 0342) */
  @query sort?: SiteSegmentsSort;

  /** The direction of the order; the default is asc by id or by name, desc, the newest first, by a time */
  @query direction?: SortDirection;
}

@tag("Site Segments")
interface SiteSegments
  extends WorkspaceCrudArchivable<
      SiteSegmentResource,
      CreateSegmentInput,
      SiteUpdateSegmentInput,
      #[],
      #[],
      SiteSegmentsListFilter,
      SiteSegmentResource,
      SiteSegmentListItem
    > {
  /** Preview how many active contacts match an unsaved Condition, and the first of them */
  @collectionAction(SiteSegmentResource, "preview")
  @autoRoute
  @requiresPermissions(#[])
  preview(
    ...ResourceCollectionParameters<SiteSegmentResource>,
    @body body: SitePreviewSegmentInput,
  ): SitePreviewSegmentResult | SiteErrorResponse;
}

@tag("Site Segments")
namespace SiteSegmentContacts {
  /**
   * List the contacts a segment matches right now, evaluated live, ascending by id, a page at a
   * time (ADR 0342). The total is the segment's member count. Membership is live, so a contact
   * that joins or leaves while the pages are read can shift a page; the CSV export is the stable
   * full read. A stored condition that no longer fits the contact schema is a 400.
   */
  @get
  @requiresPermissions(#[])
  @action("contacts")
  @autoRoute
  op list(
    ...ResourceParameters<SiteSegmentResource>,
    ...PageQuery,

    /** Contact name or email contains this text, ignoring case. */
    @query search?: string,
  ): Page<SiteContactResource> | SiteErrorResponse;
}

/** Progress of the latest Segment Erasure. */
model SiteSegmentErasureJob {
  id: EntityId;
  progressState: SiteSegmentErasureState;
  total: int32;
  erased: int32;
  kept: int32;
}

enum SiteSegmentErasureState {
  running,
  stopping,
  stopped,
  completed,
}

/** The current Segment count and its latest Erasure, if any. */
model SiteSegmentErasure {
  /** Full count at the latest read or confirmation, when the Condition can be evaluated. */
  count?: int32;

  /** A Segment Erasure is active somewhere in this Workspace. */
  active: boolean;

  job?: SiteSegmentErasureJob;
}

model SiteStartSegmentErasureInput {
  /** The full count typed by the Member. If it differs from the captured count, confirm again. */
  confirmedCount: uint32;
}

@tag("Site Segments")
namespace SiteSegmentErasurePreviews {
  /** Read the full count to confirm and the progress of the Segment's latest Erasure. */
  @get
  @requiresPermissions(#[Permission.contactsErase])
  @action("erasure-preview")
  @autoRoute
  op get(...ResourceParameters<SiteSegmentResource>):
    | SiteSegmentErasure
    | SiteErrorResponse;
}

@tag("Site Segments")
namespace SiteSegmentErasures {
  /**
   * Start an Erasure when the confirmed count is current and positive. A response without a job
   * means nothing started. A different count requires confirmation again.
   */
  @post
  @requiresPermissions(#[Permission.contactsErase])
  @action("erasures")
  @autoRoute
  op create(
    ...ResourceParameters<SiteSegmentResource>,
    @body body: SiteStartSegmentErasureInput,
  ): SiteSegmentErasure | SiteErrorResponse;
}

// A Segment erasure is a job with its own id `{erasureId}` and no resource model. The routes of its operations extend it.
@route("/workspaces/{workspaceId}/segment-erasures/{erasureId}")
@tag("Site Segments")
namespace SiteSegmentErasureJobs {
  /** Read a Segment Erasure's progress. */
  @get
  @requiresPermissions(#[Permission.contactsErase])
  op get(@path workspaceId: EntityId, @path erasureId: EntityId):
    | SiteSegmentErasureJob
    | SiteErrorResponse;

  /** Stop this Erasure after its admitted batch. Repeated requests return the same job outcome. */
  @post
  @route("/stop")
  @requiresPermissions(#[Permission.contactsErase])
  op stop(@path workspaceId: EntityId, @path erasureId: EntityId):
    | SiteSegmentErasureJob
    | SiteErrorResponse;
}

@tag("Site Segments")
namespace SiteSegmentVersions {
  /** List a segment's versions, newest first (ADR 0316) */
  @get
  @requiresPermissions(#[])
  @action("versions")
  @autoRoute
  op list(...ResourceParameters<SiteSegmentResource>, ...PageQuery):
    | Page<SegmentVersionResource>
    | SiteErrorResponse;

  /** Read one version of a segment by its number */
  @get
  // `{number}` is a version number of its Segment, not a resource id with a `@key`.
  @route("/workspaces/{workspaceId}/segments/{segmentId}/versions/{number}")
  @requiresPermissions(#[])
  op get(
    @path workspaceId: EntityId,
    @path segmentId: EntityId,

    /** The version's number within the segment */
    @path number: VersionNumber,
  ): SegmentVersionResource | SiteErrorResponse;
}

@tag("Site Segments")
namespace SiteSegmentUses {
  /** List where a segment is used: its armed uses with the version each pinned (ADR 0316) */
  @get
  @requiresPermissions(#[])
  @action("uses")
  @autoRoute
  op list(...ResourceParameters<SiteSegmentResource>):
    | SegmentUseList
    | SiteErrorResponse;
}

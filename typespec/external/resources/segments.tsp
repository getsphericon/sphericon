using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Segment resource */
@resource("segments")
@segment("segments")
@example(segmentExample)
model SegmentResource {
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

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** Request body for previewing a condition's segment */
@example(#{
  condition: #{
    kind: "group",
    combinator: ConditionCombinator.and,
    entries: #[#{ kind: "tag", name: "vip", operator: HasOperator.has }],
  },
  channel: BroadcastChannel.email,
})
model PreviewSegmentInput {
  /** Condition; absent means all contacts */
  condition?: SegmentConditionInput;

  /**
   * The Channel of a Broadcast the audience is asked for (ADR 0149). When given, the result also
   * counts the recipients the Broadcast would take now.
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

/** Result of a segment preview */
@example(#{ count: 1280, unknownEngagement: 0, recipients: 1204 })
model PreviewSegmentResult {
  /** Number of contacts matching the condition, before Suppression and Unsubscribe */
  count: int32;

  /**
   * Number of contacts the condition leaves out because their engagement is unknown: it counts their
   * opens or clicks, and their Destination on that Channel is not tracked now (its Engagement
   * tracking consent, else the Workspace's default). They match neither the test nor its negation.
   */
  unknownEngagement: int32;

  /**
   * Number of matching contacts a Broadcast on the asked Channel would take now: those with a
   * Destination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Binding
   * on the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
   */
  recipients?: int32;
}

/** A Segment in the list; its get answers the condition */
@example(segmentSummaryExample)
model SegmentSummary is OmitProperties<SegmentResource, "condition">;

/** A page of the Workspace's Segments, ascending by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[segmentSummaryExample], totalItems: 1, totalPages: 1 })
model SegmentPage is NumberedPage<SegmentSummary>;

@tag("Segments")
interface Segments
  extends ExternalCrudArchivableConditional<
      SegmentResource,
      "a Segment",
      "Segments",
      CreateSegmentInput,
      UpdateSegmentInput,
      ApiTokenScope.segmentsRead,
      ApiTokenScope.segmentsWrite,
      ArchivedFilter,
      SegmentPage
    > {
  /** Count the contacts matching an unsaved Condition, or all contacts without one. With a `channel` it also counts the recipients a Broadcast there would take now: read it back before a Broadcast is handed over for scheduling (ADR 0149). */
  @summary("Count the Contacts a Condition matches")
  @collectionAction(SegmentResource, "preview")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.segmentsRead, ApiTokenScope.contactsRead])
  @effect(Effect.read)
  preview(
    ...ResourceCollectionParameters<SegmentResource>,
    @body body: PreviewSegmentInput,
  ): RateLimited<PreviewSegmentResult> | ApiProblem;
}

/** A Segment as the API shows it */
const segmentExample: SegmentResource = #{
  id: "seg_01HZX8P1Q2R3S4T5V6W7X8Y9Z0",
  name: "VIP customers",
  condition: #{
    kind: "group",
    combinator: ConditionCombinator.and,
    entries: #[#{ kind: "tag", name: "vip", operator: HasOperator.has }],
  },
  archivedAt: null,
  version: 1,
  authors: #[reviewAuthorExample],
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

const segmentSummaryExample: SegmentSummary = #{
  id: "seg_01HZX8P1Q2R3S4T5V6W7X8Y9Z0",
  name: "VIP customers",
  archivedAt: null,
  version: 1,
  authors: #[reviewAuthorExample],
  revision: 1,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** A page of a segment's versions, newest first, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[], totalItems: 0, totalPages: 0 })
model SegmentVersionPage is NumberedPage<SegmentVersionResource>;

@tag("Segments")
namespace SegmentVersions {
  /** List a segment's versions, newest first: each with its number, time, author and condition (ADR 0316). Needs the segments:read scope. */
  @summary("List a Segment's versions")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.segmentsRead])
  @action("versions")
  @autoRoute
  op list(...ResourceParameters<SegmentResource>, ...NumberedQuery):
    | RateLimited<SegmentVersionPage>
    | ApiProblem;

  /** Read one version of a segment by its number. A version of another workspace's segment is not found. Needs the segments:read scope. */
  @summary("Read a Segment's version")
  @get
  // `{segmentVersionNumber}` is a version number of its Segment, not a resource id with a `@key`: the
  // one exception to `{<singular>Id}`, an ordinal that orders the children of one parent (ADR 0344).
  @route("/segments/{segmentId}/versions/{segmentVersionNumber}")
  @requiresScopes(#[ApiTokenScope.segmentsRead])
  op get(
    /** The id of the segment the version belongs to */
    @path segmentId: EntityId,

    /** The version's number within the segment */
    @path segmentVersionNumber: VersionNumber,
  ): RateLimited<SegmentVersionResource> | ApiProblem;
}

@tag("Segments")
namespace SegmentUses {
  /** List where a segment is used: the scheduled and sending broadcasts, the automations whose live version pins it and the published on-site forms, each with the version it pinned (ADR 0316). Needs the segments:read scope. */
  @summary("List where a Segment is used")
  @get
  @requiresScopes(#[ApiTokenScope.segmentsRead])
  @effect(Effect.read)
  @action("uses")
  @autoRoute
  op list(...ResourceParameters<SegmentResource>):
    | RateLimited<SegmentUseList>
    | ApiProblem;
}

@@doc(
  Segments.list,
  "List Segments, a page at a time, each without its condition, which the get answers"
);

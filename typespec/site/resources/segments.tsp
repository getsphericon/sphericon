import "../../common/cursor-pages.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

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
  @key
  id: EntityId;

  /** Segment name */
  name: string;

  /** Segment condition: the tree of tests; an empty group matches all contacts */
  condition: SegmentCondition;

  /** When the segment was archived; null while it is kept */
  archivedAt: Timestamp | null;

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
}

/** Result of a segment preview: how many deliverable contacts match */
model SitePreviewSegmentResult {
  /** Number of active contacts matching the condition */
  count: int32;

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

  /**
   * How many days of analytical Events the Instance keeps (ADR 0019): present when an event test
   * counts with no window, or with one longer than that, since it counts only the Events kept.
   * Absent when every Event is kept, or no event test reaches past them.
   */
  eventsKeptDays?: int32;
}

@tag("Site Segments")
interface SiteSegments
  extends WorkspaceCrudArchivable<
      SiteSegmentResource,
      CreateSegmentInput,
      SiteUpdateSegmentInput,
      #[],
      #[],
      ArchivedFilter & SiteListSearch
    > {
  /** Preview how many active contacts match an unsaved Condition */
  @collectionAction(SiteSegmentResource, "preview")
  @autoRoute
  @requiresPermissions(#[])
  preview(
    ...ResourceCollectionParameters<SiteSegmentResource>,
    @body body: SitePreviewSegmentInput,
  ): SitePreviewSegmentResult | Problem;
}

@route("/workspaces/{workspaceId}/segments/{segmentId}/contacts")
@tag("Site Segments")
namespace SiteSegmentContacts {
  /**
   * List the contacts a segment matches right now, evaluated live, ascending by id, read by a
   * cursor on the contact id: a contact that joins while the pages are read neither shifts a page
   * nor comes twice. A stored condition that no longer fits the contact schema is a 422; a cursor
   * no page handed out is a 400.
   */
  @get
  @requiresPermissions(#[])
  op list(
    @path workspaceId: EntityId,
    @path segmentId: EntityId,
    ...CursorQuery,
  ): SiteSegmentContactList | Problem;
}

/** A page of the contacts a segment matches */
model SiteSegmentContactList is CursorPage<SiteContactResource>;

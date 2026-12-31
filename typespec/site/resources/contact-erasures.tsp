// The erasure of many contacts as one background job (ADR 0283): of a segment's, started under the
// segment (SiteSegmentErasures), or of the ones selected in the Contacts list. /ui only: /api and MCP
// erase one contact at a time.

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** An erasure of many contacts and how far it is */
model SiteContactErasure {
  id: EntityId;
  progressState: SiteContactErasureState;

  /** The contacts fixed at the confirmation */
  total: int32;

  erased: int32;

  /** The contacts the erasure left: no longer in its segment, erased elsewhere, or not reached before it stopped */
  kept: int32;
}

enum SiteContactErasureState {
  running,
  stopping,
  stopped,
  completed,
}

/** Which contacts to erase: the chosen ones, or all of them; the request's query narrows them as the Contacts list's does */
model SiteStartContactErasureInput {
  /** The contacts chosen in the list, a page of it at most. Without it every contact the query matches is erased */
  @minItems(1)
  @maxItems(100)
  contactIds?: EntityId[];

  /** The number of contacts typed by the Member. If it differs from the number found, nothing starts */
  confirmedCount: uint32;
}

/** The answer to a confirmation: the erasure it started, if it did */
model SiteContactErasureStart {
  /** The contacts found now */
  count: int32;

  /** Absent when nothing started: the count found is zero, or not the confirmed one */
  erasure?: SiteContactErasure;
}

@tag("Site Contacts")
namespace SiteContactErasures {
  /**
   * Erase the contacts selected in the Contacts list, chosen ones or all that the query's filter
   * matches. They are fixed now: one who comes to match later is kept. An answer without an erasure
   * means nothing started, and a different count requires confirmation again. 409 while another
   * erasure of many contacts is active in the workspace. Owners and admins only.
   */
  @post
  @requiresPermissions(#[Permission.contactsErase])
  @action("contact-erasures")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...SiteContactsListFilter,
    @body body: SiteStartContactErasureInput,
  ): SiteContactErasureStart | SiteErrorResponse;

  /** List the workspace's erasures of many contacts, a segment's among them, newest first */
  @list
  @get
  @requiresPermissions(#[Permission.contactsErase])
  @action("contact-erasures")
  @autoRoute
  op list(...ResourceParameters<SiteWorkspaceResource>, ...PageQuery):
    | Page<SiteContactErasure>
    | SiteErrorResponse;

  /** Read an erasure's progress */
  @get
  // An erasure is a stored job addressed by `{erasureId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-erasures/{erasureId}")
  @requiresPermissions(#[Permission.contactsErase])
  op get(@path workspaceId: EntityId, @path erasureId: EntityId):
    | SiteContactErasure
    | SiteErrorResponse;

  /** Stop an erasure after its admitted batch. Repeated requests return the same outcome. */
  @post
  // An erasure is a stored job addressed by `{erasureId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-erasures/{erasureId}/stop")
  @requiresPermissions(#[Permission.contactsErase])
  op stop(@path workspaceId: EntityId, @path erasureId: EntityId):
    | SiteContactErasure
    | SiteErrorResponse;
}

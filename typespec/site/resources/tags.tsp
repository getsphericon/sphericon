using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Tag: a presence-only, workspace-scoped label on Contacts (auto-created on first use). */
model SiteTagResource {
  /** Unique identifier */
  id: EntityId;

  /** The label; unique per workspace */
  name: string;

  /** Creation timestamp */
  createdAt: Timestamp;
}

@tag("Site Tags")
namespace SiteTags {
  /** List the workspace's tags (feeds the segment builder) */
  @action("tags")
  @autoRoute
  @list
  @get
  @requiresPermissions(#[])
  op list(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...PageQuery,
    ...SiteListSearch,
  ): Page<SiteTagResource> | SiteErrorResponse;

  /** List the tags a contact has */
  @action("tags")
  @autoRoute
  @list
  @get
  @requiresPermissions(#[])
  op listForContact(...ResourceParameters<SiteContactResource>, ...PageQuery):
    | Page<SiteTagResource>
    | SiteErrorResponse;

  /** Apply a tag to a contact, creating the tag on first use. Idempotent. */
  @action("tags")
  @autoRoute
  @post
  @requiresPermissions(#[])
  op apply(
    ...ResourceParameters<SiteContactResource>,
    @body body: ApplyTagInput,
  ): SiteTagResource | SiteErrorResponse;

  /** Delete a tag from the catalogue, unless a segment rule or an automation step names it */
  // The Tag has no resource model on this surface.
  @route("/workspaces/{workspaceId}/tags/{tagId}")
  @delete
  @requiresPermissions(#[])
  op delete(@path workspaceId: EntityId, @path tagId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;

  /** Remove a tag from a contact. Idempotent; the tag stays in the catalogue. */
  // A Tag is a child of two owners, the catalogue and a Contact, which `@parentResource` cannot express.
  @route("/workspaces/{workspaceId}/contacts/{contactId}/tags/{tagId}")
  @delete
  @requiresPermissions(#[])
  op remove(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @path tagId: EntityId,
  ): NoContentResponse | SiteErrorResponse;
}

@tag("Site Tags")
namespace SiteTagApplications {
  /**
   * Apply one tag to several contacts, creating the tag on first use. A contact that has it already
   * changes nothing. All of them are tagged, or none is.
   */
  @post
  @requiresPermissions(#[])
  @action("tag-applications")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteContactsTagInput,
  ): NoContentResponse | SiteErrorResponse;
}

@tag("Site Tags")
namespace SiteTagRemovals {
  /**
   * Remove one tag from several contacts. A contact without it changes nothing, and so does a name no
   * tag has; the tag stays in the catalogue. It is removed from all of them, or from none.
   */
  @post
  @requiresPermissions(#[])
  @action("tag-removals")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteContactsTagInput,
  ): NoContentResponse | SiteErrorResponse;
}

@tag("Site Tags")
namespace SiteContactTagCounts {
  /** List the tags of the contacts the query matches, each with how many of them have it, the most carried first */
  @list
  @get
  @requiresPermissions(#[])
  @action("contact-tag-counts")
  @autoRoute
  op list(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...PageQuery,
    ...SiteContactsListFilter,
  ): Page<SiteContactTagCount> | SiteErrorResponse;
}

@tag("Site Tags")
namespace SiteBulkTagApplications {
  /**
   * Apply one tag to every contact the query matches, in the background, creating the tag on first
   * use. The contacts are fixed now: one who comes to match later is not reached. 409 while a bulk
   * application or removal of the same tag is under way.
   */
  @post
  @requiresPermissions(#[])
  @action("bulk-tag-applications")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...SiteContactsListFilter,
    @body body: SiteBulkTagInput,
  ): SiteBulkTagStart | SiteErrorResponse;
}

@tag("Site Tags")
namespace SiteBulkTagRemovals {
  /**
   * Remove one tag from every contact the query matches, in the background; the tag stays in the
   * catalogue. The contacts are fixed now, as for a bulk application. 409 while a bulk application
   * or removal of the same tag is under way.
   */
  @post
  @requiresPermissions(#[])
  @action("bulk-tag-removals")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...SiteContactsListFilter,
    @body body: SiteBulkTagInput,
  ): SiteBulkTagStart | SiteErrorResponse;
}

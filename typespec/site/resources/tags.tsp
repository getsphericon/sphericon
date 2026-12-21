using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;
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
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/tags/{tagId}")
  @delete
  @requiresPermissions(#[])
  op delete(@path workspaceId: EntityId, @path tagId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;

  /** Remove a tag from a contact. Idempotent; the tag stays in the catalogue. */
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/contacts/{contactId}/tags/{tagId}")
  @delete
  @requiresPermissions(#[])
  op remove(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @path tagId: EntityId,
  ): NoContentResponse | SiteErrorResponse;
}

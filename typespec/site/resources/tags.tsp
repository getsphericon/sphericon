using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;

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

@route("/workspaces/{workspaceId}")
@tag("Site Tags")
namespace SiteTags {
  /** List the workspace's tags (feeds the segment builder) */
  @route("/tags")
  @get
  @requiresPermissions(#[])
  op list(@path workspaceId: EntityId, ...PageQuery, ...SiteListSearch):
    | Page<SiteTagResource>
    | SiteErrorResponse;

  /** List the tags a contact has */
  @route("/contacts/{contactId}/tags")
  @get
  @requiresPermissions(#[])
  op listForContact(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    ...PageQuery,
  ): Page<SiteTagResource> | SiteErrorResponse;

  /** Apply a tag to a contact, creating the tag on first use. Idempotent. */
  @route("/contacts/{contactId}/tags")
  @post
  @requiresPermissions(#[])
  op apply(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @body body: ApplyTagInput,
  ): SiteTagResource | SiteErrorResponse;

  /** Delete a tag from the catalogue, unless a segment rule or an automation step names it */
  @route("/tags/{tagId}")
  @delete
  @requiresPermissions(#[])
  op delete(@path workspaceId: EntityId, @path tagId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;

  /** Remove a tag from a contact. Idempotent; the tag stays in the catalogue. */
  @route("/contacts/{contactId}/tags/{tagId}")
  @delete
  @requiresPermissions(#[])
  op remove(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @path tagId: EntityId,
  ): NoContentResponse | SiteErrorResponse;
}

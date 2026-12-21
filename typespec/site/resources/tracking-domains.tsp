using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@tag("Site Tracking Domains")
namespace SiteTrackingDomains {
  /** List the Workspace's Tracking domains: the current one, the replacement, then the retired ones. Empty while the Instance offers none. */
  @get
  @requiresPermissions(#[])
  @action("tracking-domains")
  @autoRoute
  op list(...ResourceParameters<SiteWorkspaceResource>):
    | TrackingDomainResource[]
    | SiteErrorResponse;

  /** Set the Workspace's Tracking domain (owner and admin only). With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is 400; 404 when the Instance offers no Tracking domains. */
  @post
  @requiresPermissions(#[Permission.trackingDomainsManage])
  @action("tracking-domains")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SetTrackingDomainInput,
  ): TrackingDomainResource | SiteErrorResponse;

  /** Check the host now (owner and admin only) and answer once the check is done: the Tracking domain as it left it. A replacement that reaches `serving` becomes current. */
  @post
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/workspaces/{workspaceId}/tracking-domains/{trackingDomainId}/verify")
  @requiresPermissions(#[Permission.trackingDomainsManage])
  op verify(@path workspaceId: EntityId, @path trackingDomainId: EntityId):
    | TrackingDomainResource
    | SiteErrorResponse;

  /** Remove a Tracking domain by its rotation state (owner and admin only). The current one stops being used: it is retired when it served (links already sent on it keep working while its CNAME points at the edge), deleted otherwise, and a replacement becomes current. A replacement is cancelled. A retired one is forgotten: links sent on it stop working. */
  @delete
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/workspaces/{workspaceId}/tracking-domains/{trackingDomainId}")
  @requiresPermissions(#[Permission.trackingDomainsManage])
  op remove(@path workspaceId: EntityId, @path trackingDomainId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

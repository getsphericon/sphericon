using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The workspace's identity secret (ADR 0171): its server signs identity tokens with it (HS256), so
 * an identify from its site proves who is signed in. Owners and admins only */
model SiteIdentitySecretResource {
  /** The secret; absent until an owner or admin generates one */
  secret?: string;
}

@tag("Site Identity Secret")
namespace SiteIdentitySecret {
  /** The workspace's identity secret. Owners and admins only */
  @get
  @requiresPermissions(#[Permission.tokensManage])
  @action("identity-secret")
  @autoRoute
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | SiteIdentitySecretResource
    | SiteErrorResponse;

  /** Generate the identity secret, or replace it: the one before stops verifying at once, and the
   * new one is in the response. Owners and admins only */
  @post
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/identity-secret/regenerate")
  @requiresPermissions(#[Permission.tokensManage])
  op regenerate(@path workspaceId: EntityId):
    | SiteIdentitySecretResource
    | SiteErrorResponse;
}

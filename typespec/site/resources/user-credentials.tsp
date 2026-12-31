using TypeSpec.Http;

namespace Sphericon;

// What a User holds that acts as them outside the frontend, across their Workspaces.
@route("/me")
@tag("Site User Credentials")
namespace SiteUserCredentials {
  /** Revoke every Personal token and Agent connection of the authenticated User, in every Workspace,
   * with the authorization codes not yet exchanged. Each is recorded as a single revocation is. It
   * asks for no proof of identity: it only takes access away. */
  @delete
  @route("/credentials")
  op delete(): NoContentResponse | SiteErrorResponse;
}

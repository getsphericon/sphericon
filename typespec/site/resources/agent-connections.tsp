using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** An Agent connection: the access a User gave an application (an MCP client) to the Workspace by
 * consenting to it (ADR 0061). It belongs to that User's Membership, can do no more than the
 * User's Role allows and ends with the Membership. Agent connections are not API tokens and are not
 * listed with them. */
@resource("agent-connections")
@segment("agent-connections")
@parentResource(SiteWorkspaceResource)
model SiteAgentConnectionResource {
  /** Unique identifier */
  @key("agentConnectionId")
  id: EntityId;

  /** The application's name, as it registered itself (untrusted: show as text) */
  name: string;

  /** Granted scopes */
  scopes: ApiTokenScope[];

  /** The User the Agent connection belongs to */
  userId: EntityId;

  /** That User's display name */
  userName: string;

  /** That User's email */
  userEmail: EmailAddress;

  /** When the User approved the application */
  createdAt: Timestamp;
}

// Bespoke (not WorkspaceCrud): an Agent connection is created by consenting on the OAuth screen, never
// via POST, and is only listed and revoked here. Each User sees and revokes their own;
// members:manage sees and revokes anyone's. The server checks that per Agent connection, so the
// operations declare no Permission.
@tag("Site Agent Connections")
namespace SiteAgentConnections {
  /** List the Agent connections the caller may see: their own, or every member's with members:manage */
  @listsResource(SiteAgentConnectionResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SiteAgentConnectionResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteAgentConnectionResource[];
      }
    | SiteErrorResponse;

  /** Revoke an Agent connection: the caller's own, or anyone's with members:manage */
  @deletesResource(SiteAgentConnectionResource)
  @delete
  @autoRoute
  @requiresPermissions(#[])
  op delete(...ResourceParameters<SiteAgentConnectionResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

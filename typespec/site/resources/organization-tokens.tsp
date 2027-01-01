import "../transport/organization-roles.tsp";
import "../transport/scopes.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** An Organization token (ADR 0412): an Organization's credential for `/api`, never its secret */
model SiteOrganizationTokenResource {
  /** The token id */
  id: EntityId;

  /** Human-readable label */
  name: string;

  /** Public prefix (the secret is never returned after creation) */
  prefix: string;

  /** Granted scopes */
  scopes: OrganizationTokenScope[];

  /** Last time the token authenticated, to the minute; null if never */
  lastUsedAt: Timestamp | null;

  /** Expiry; null for none */
  expiresAt: Timestamp | null;

  /** When the token was revoked; null while it is not (revoked tokens stay listed) */
  revokedAt: Timestamp | null;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** Make an Organization token */
model SiteCreateOrganizationTokenInput {
  name: Name;
  scopes: OrganizationTokenScope[];
  expiresAt?: Timestamp | null;
}

/** Creation result — `token` is the full secret, shown only once */
model SiteCreateOrganizationTokenResponse {
  @secret
  token: string;

  resource: SiteOrganizationTokenResource;
}

@route("/organizations/{organizationId}/tokens")
@tag("Site Organizations")
namespace SiteOrganizationTokens {
  /** List the Organization's tokens, revoked ones included (marked by `revokedAt`) */
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op list(@path organizationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOrganizationTokenResource[];
      }
    | SiteErrorResponse;

  /** Make an Organization token; the full secret is returned once. Recorded in the Organization
   * audit log. */
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op create(
    @path organizationId: EntityId,
    @body body: SiteCreateOrganizationTokenInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreateOrganizationTokenResponse;
      }
    | SiteErrorResponse;

  /** Revoke an Organization token. Recorded in the Organization audit log. */
  @delete
  @route("/{tokenId}")
  @requiresOrganizationRole(OrganizationRole.owner)
  op revoke(@path organizationId: EntityId, @path tokenId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

/** An agent connected to the Organization by an Organization Owner's consent (ADR 0412). It does
 * what an Organization token does, asks a person before every change, and ends with that person's
 * Organization Owner role */
model SiteOrganizationAgentConnectionResource {
  /** The connection id */
  id: EntityId;

  /** The application's name, as it registered itself (untrusted: show as text) */
  name: string;

  /** The User who connected it */
  userId: EntityId;

  /** That User's display name */
  userName: string;

  /** That User's email */
  userEmail: EmailAddress;

  /** When the User consented to the application */
  createdAt: Timestamp;
}

@route("/organizations/{organizationId}/agent-connections")
@tag("Site Organizations")
namespace SiteOrganizationAgentConnections {
  /** List the agents connected to the Organization, the oldest first */
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op list(@path organizationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOrganizationAgentConnectionResource[];
      }
    | SiteErrorResponse;

  /** Disconnect an agent, whoever connected it. The Invitations it sent stop working. Recorded in
   * the Organization audit log. */
  @delete
  @route("/{agentConnectionId}")
  @requiresOrganizationRole(OrganizationRole.owner)
  op revoke(@path organizationId: EntityId, @path agentConnectionId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

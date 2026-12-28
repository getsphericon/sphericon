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

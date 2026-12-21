using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A workspace API token (secret shown only once, at creation) */
@resource("tokens")
@segment("tokens")
@parentResource(SiteWorkspaceResource)
model SiteApiTokenResource {
  /** Unique identifier */
  @key("tokenId")
  id: EntityId;

  /** Human-readable label */
  name: string;

  /** Public prefix (the secret is never returned after creation) */
  prefix: string;

  /** Granted scopes */
  scopes: ApiTokenScope[];

  /** Last time the token authenticated, if ever */
  lastUsedAt: Timestamp | null;

  /** Expiry, if set */
  expiresAt: Timestamp | null;

  /** When the token was revoked, if it was (revoked tokens stay listed) */
  revokedAt: Timestamp | null;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** Create a workspace API token */
model SiteCreateTokenInput {
  name: Name;
  scopes: ApiTokenScope[];
  expiresAt?: Timestamp | null;
}

/** Rename an API token */
@takesTheRead(SiteApiTokenResource)
model SiteUpdateTokenInput {
  name: Name;
}

/** Token creation result — `token` is the full secret, shown only once */
model SiteCreateTokenResponse {
  token: string;
  resource: SiteApiTokenResource;
}

// Bespoke (not WorkspaceCrud): no GET/PUT for a single token, and create returns
// the one-time secret rather than the resource. Nested via @parentResource + @autoRoute.
@tag("Site Tokens")
namespace SiteTokens {
  /** List the workspace's API tokens, revoked ones included (marked by `revokedAt`) */
  @listsResource(SiteApiTokenResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SiteApiTokenResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteApiTokenResource[];
      }
    | SiteErrorResponse;

  /** Create an API token; the full secret is returned once. Owners and admins only. */
  @createsResource(SiteApiTokenResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.tokensManage])
  op create(
    ...ResourceCollectionParameters<SiteApiTokenResource>,
    @body body: SiteCreateTokenInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreateTokenResponse;
      }
    | SiteErrorResponse;

  /** Rename an active API token. Owners and admins only. */
  @updatesResource(SiteApiTokenResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.tokensManage])
  op update(
    ...ResourceParameters<SiteApiTokenResource>,
    @body body: SiteUpdateTokenInput,
  ): SiteApiTokenResource | SiteErrorResponse;

  /** Revoke an API token. Owners and admins only. */
  @deletesResource(SiteApiTokenResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.tokensManage])
  op delete(...ResourceParameters<SiteApiTokenResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

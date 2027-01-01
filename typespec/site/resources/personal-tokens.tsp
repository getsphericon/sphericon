using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Personal token: a User's own bearer credential for the external API in this Workspace, for
 * the scripts and tools they run (ADR 0061: like an Agent connection, but of no agent). It belongs to
 * that User's Membership, can do no more than the User's current Role allows and ends with the
 * Membership. Its secret is shown only once, at creation. Personal tokens are neither the
 * Workspace's API tokens nor Agent connections and are listed with neither. */
@resource("personal-tokens")
@segment("personal-tokens")
@parentResource(SiteWorkspaceResource)
model SitePersonalTokenResource {
  /** Unique identifier */
  @key("personalTokenId")
  id: EntityId;

  /** Human-readable label */
  name: string;

  /** Public prefix (the secret is never returned after creation) */
  prefix: string;

  /** Granted scopes */
  scopes: PersonalScope[];

  /** Expiry, if set */
  expiresAt: Timestamp | null;

  /** The User the Personal token belongs to */
  userId: EntityId;

  /** That User's display name */
  userName: string;

  /** That User's email */
  userEmail: EmailAddress;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** How many days a Personal token lasts from its minting: 1 to 3650 */
@minValue(1)
@maxValue(3650)
scalar PersonalTokenLifetimeDays extends int32;

/** Mint a Personal token of the caller's own */
model SiteCreatePersonalTokenInput {
  name: Name;

  /** Each one a scope the caller's Role may grant (`grantableScopes`) */
  scopes: PersonalScope[];

  /** How many days the token lasts from now, its expiry the server sets; null or absent, it never
   * expires */
  lifetimeDays?: PersonalTokenLifetimeDays | null;

  ...SiteReauthentication;
}

/** Personal token creation result: `token` is the full secret, shown only once */
model SiteCreatePersonalTokenResponse {
  @secret
  token: string;

  resource: SitePersonalTokenResource;
}

// Bespoke (not WorkspaceCrud): any member mints one of their own, create returns the one-time
// secret, and there is no GET or PUT of one. Each User sees and revokes their own; members:manage
// sees and revokes anyone's. The server checks that per token, as for an Agent connection, so the
// operations declare no Permission.
@tag("Site Personal Tokens")
namespace SitePersonalTokens {
  /** List the active Personal tokens the caller may see: their own, or every member's with
   * members:manage */
  @listsResource(SitePersonalTokenResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SitePersonalTokenResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SitePersonalTokenResource[];
      }
    | SiteErrorResponse;

  /** Mint a Personal token of the caller's own; the full secret is returned once. Any member may
   * mint one, with the scopes their Role may grant: another is refused (403 permission_required).
   * A scope that is no `PersonalScope` (a token-only scope such as `tokens:write`) is not a request
   * this operation decodes (400). It asks for the proof of identity, as adding a Passkey does: 403
   * on a wrong password (it feeds the Login throttle: 429 while its delay runs) or without a fresh
   * proof for a User with no password. The owner is mailed. */
  @createsResource(SitePersonalTokenResource)
  @post
  @autoRoute
  @requiresPermissions(#[])
  op create(
    ...ResourceCollectionParameters<SitePersonalTokenResource>,
    @body body: SiteCreatePersonalTokenInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreatePersonalTokenResponse;
      }
    | SiteErrorResponse;

  /** Revoke a Personal token: the caller's own, or anyone's with members:manage */
  @deletesResource(SitePersonalTokenResource)
  @delete
  @autoRoute
  @requiresPermissions(#[])
  op delete(...ResourceParameters<SitePersonalTokenResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** The scopes the caller's Role may grant to a Personal token in the Workspace, in the
   * vocabulary's order: the mint form offers these and no other. */
  @get
  @action("personal-token-scopes")
  @autoRoute
  @requiresPermissions(#[])
  op grantableScopes(...ResourceParameters<SiteWorkspaceResource>):
    | {
        @statusCode statusCode: 200;
        @body body: PersonalScope[];
      }
    | SiteErrorResponse;
}

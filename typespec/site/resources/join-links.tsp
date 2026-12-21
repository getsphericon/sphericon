using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The workspace's Join link (ADR 0317): one shared link that admits anyone who follows it as a
 * member, once their address is verified. A workspace has at most one; all fields are absent while
 * it has none or its link has ended. */
model SiteJoinLinkResource {
  /** The link to share, shown again whenever asked */
  url?: string;

  /** When the link ends: 30 days after it was made */
  expiresAt?: Timestamp;

  /** Whether the member who made the link is told of each person who joins by it */
  notifyMe?: boolean;
}

/** Make the Join link */
model SiteCreateJoinLinkInput {
  /** "Tell me when someone joins": whether the caller, who makes the link, is told of each person
   * who joins by it, while they are an active member. The workspace keeps it with the link. */
  notifyMe: boolean;
}

@tag("Site Join Link")
namespace SiteJoinLink {
  /** Read the Join link (Owner and Admin only). */
  @get
  @requiresPermissions(#[Permission.membersManage])
  @action("join-link")
  @autoRoute
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | SiteJoinLinkResource
    | SiteErrorResponse;

  /** Make the Join link, or replace the one the workspace has: the old one ends at once. Recorded as
   * `join_link.create`. */
  @post
  @requiresPermissions(#[Permission.membersManage])
  @action("join-link")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteCreateJoinLinkInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteJoinLinkResource;
      }
    | SiteErrorResponse;

  /** Revoke the Join link: nobody joins by it any more. 404 when there is none. Recorded as
   * `join_link.revoke`. */
  @delete
  @requiresPermissions(#[Permission.membersManage])
  @action("join-link")
  @autoRoute
  op revoke(...ResourceParameters<SiteWorkspaceResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

/** What a Join link reveals before it is followed, for rendering the join page */
model SiteJoinLinkLookupResult {
  /** The workspace the person is joining */
  workspaceName: string;
}

/** The workspace a Join link put the person in */
model SiteJoinedWorkspace {
  workspaceId: EntityId;
}

// Opened from the Join link. Not workspace-scoped. Lookup is session-less; accept needs the session
// of a Verified User, who joins at once. A person without an account signs up, or signs in with a
// Sign-in provider, from the same link (`SiteSignUpInput.joinLink`, `signinStart`'s `join`).
@route("/join-links")
@tag("Site Join Link")
namespace SitePublicJoinLinks {
  /** Look up a Join link by its token to render the join page. 404 for one that is unknown, revoked,
   * replaced or ended, or whose workspace admits nobody. */
  @useAuth(NoAuth)
  @get
  @route("/{token}")
  @rateLimited("human")
  op lookup(@path token: string):
    | {
        @statusCode statusCode: 200;
        @body body: SiteJoinLinkLookupResult;
      }
    | SiteErrorResponse;

  /** Join the workspace as the signed-in Verified User, who becomes a `member` at once; an existing
   * member joins nothing and gets the workspace. 401 without a session, 404 for a link that admits
   * nobody, 403 for a Deactivated member ("Your access to this Workspace was removed. Ask an Owner
   * or Admin."). */
  @useAuth(ApiKeyAuth<ApiKeyLocation.cookie, "JWT">)
  @post
  @route("/{token}/accept")
  @rateLimited("human")
  op accept(@path token: string):
    | {
        @statusCode statusCode: 200;
        @body body: SiteJoinedWorkspace;
      }
    | SiteErrorResponse;
}

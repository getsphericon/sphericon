using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Roles that may be invited. owner is never invited — it is transferred. */
enum SiteInvitableRole {
  admin,
  member,
}

/** A pending invitation of an email address to join the workspace */
@resource("invitations")
@segment("invitations")
@parentResource(SiteWorkspaceResource)
model SiteInvitationResource {
  /** Unique identifier */
  @key("invitationId")
  id: EntityId;

  /** The invited email address */
  email: EmailAddress;

  /** The role the invitee will receive on accept */
  role: SiteInvitableRole;

  /** When the invitation link expires */
  expiresAt: Timestamp;

  /** Email of the User who sent the invite, if still known */
  invitedByEmail: string | null;

  /** Whether the Organization sent it, perhaps to other Workspaces too: it is not resent from here,
   * and revoking it withdraws this Workspace alone */
  byOrganization: boolean;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** An address to invite, as typed */
@maxLength(320)
scalar SiteInvitationAddress extends string;

/** Invite email addresses to the workspace, all with one role */
model SiteCreateInvitationInput {
  /**
   * The addresses to invite, as typed. The schema checks no format: the server trims and lowercases
   * each, and refuses the whole request (400) on the index of the first that is not a single plain
   * address (`emails[2]`). Addresses equal after normalization count once.
   */
  @minItems(1)
  @maxItems(500)
  emails: SiteInvitationAddress[];

  role: SiteInvitableRole;
}

/** Why an address was not invited. More reasons may come, so a client shows an unknown one as it
 * is. */
enum SiteInvitationSkipReason {
  already_member,
  deactivated_member,
}

/** An address of an invite that was not invited, and why */
model SiteSkippedInvitation {
  /** The address, normalized */
  email: EmailAddress;

  reason: SiteInvitationSkipReason;
}

/** An Invitation created or renewed, with its one-time accept link */
model SiteIssuedInvitation {
  /** The one-time accept link, shown only now: an email is also sent best-effort. */
  @secret
  inviteUrl: string;

  resource: SiteInvitationResource;
}

/** What an invite came to: each address invited with its link to copy, and the addresses skipped */
model SiteCreateInvitationsResponse {
  invitations: SiteIssuedInvitation[];
  skipped: SiteSkippedInvitation[];
}

// Bespoke (not WorkspaceCrud): create returns the one-time invite URL; no
// single-item GET/PUT. Nested under the workspace via @parentResource.
@tag("Site Invitations")
namespace SiteInvitations {
  /** List pending (unaccepted) invitations for the workspace */
  @listsResource(SiteInvitationResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SiteInvitationResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteInvitationResource[];
      }
    | SiteErrorResponse;

  /** Invite email addresses with one role; each accept link is returned once. The Workspace may
   * invite a limited number of addresses a day: a request that would pass it is refused whole (409)
   * and says how many remain. */
  @createsResource(SiteInvitationResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op create(
    ...ResourceCollectionParameters<SiteInvitationResource>,
    @body body: SiteCreateInvitationInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreateInvitationsResponse;
      }
    | SiteErrorResponse;

  /** Renew a pending invitation: a fresh link that ends the old one, mailed best-effort and returned
   * once. It counts against the daily limit as an invite does (409 past it). */
  @action("resend")
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op resend(...ResourceParameters<SiteInvitationResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteIssuedInvitation;
      }
    | SiteErrorResponse;

  /** Revoke a pending invitation: it no longer admits to this Workspace, and ends when it admits
   * to no other */
  @deletesResource(SiteInvitationResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op delete(...ResourceParameters<SiteInvitationResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

/** A Workspace an Invitation admits to, as the accept page names it */
model SiteInvitationLookupWorkspace {
  /** The Workspace's name */
  name: string;

  /** The Role the Invitation gives there */
  role: SiteInvitableRole;
}

/** What an invite link reveals before acceptance, for rendering the accept page */
model SiteInvitationLookupResult {
  /** The Workspaces the invitee is joining: those that take a member now; empty for an invitation
   * to be a Billing member */
  workspaces: SiteInvitationLookupWorkspace[];

  /** The Organization the invitee becomes a Billing member of; null for an invitation to
   * Workspaces */
  billingOrganizationName: string | null;

  /** The address the invite was sent to */
  email: EmailAddress;
}

/** Accept an invite. For an address with no User or an Unverified User, name + password
 * are required (400 otherwise), and the Sign-up items are answered as on the sign-up form. For a
 * Verified User the body is not read: the session of that same User is the proof, and consent
 * follows the User, so nothing is asked again (ADR 0062). */
model SiteAcceptInvitationInput {
  name?: UserName;

  @secret
  password?: string;

  /** The answers to the Sign-up items in effect, read only when the accept sets up the account
   * (ADR 0062). Every required acceptance must be answered ticked at its current version: one
   * answered unticked is refused on its box (`signupItems[0].accepted`, the index of its answer),
   * one not answered on `signupItems`; an optional consent left out is not recorded. Each
   * answered item is recorded as accepted or declined, and each notice in effect as shown, with
   * the source Invitation. Absent or empty with no items in effect. */
  signupItems?: SiteSignupItemAnswer[];
}

// Opened from the invite link. Not workspace-scoped. Lookup is session-less; accept
// takes an optional session cookie, required (and matched) only for a Verified User.
@route("/invitations")
@tag("Site Invitations")
namespace SitePublicInvitations {
  /** Look up a pending invite by its token to render the accept page */
  @useAuth(NoAuth)
  @get
  @route("/{token}")
  @rateLimited("human")
  op lookup(@path @secret token: string):
    | {
        @statusCode statusCode: 200;
        @body body: SiteInvitationLookupResult;
      }
    | SiteErrorResponse;

  /** Accept an invite: create or complete the User, or attach the signed-in Verified
   * User, and create the Memberships. 401 without a session and 403 for another User's
   * session when the address has a Verified User. */
  @useAuth(ApiKeyAuth<ApiKeyLocation.cookie, "JWT"> | NoAuth)
  @post
  @route("/{token}/accept")
  @rateLimited("human")
  op accept(
    @path @secret token: string,
    @body body: SiteAcceptInvitationInput,
  ): OkResponse | SiteErrorResponse;
}

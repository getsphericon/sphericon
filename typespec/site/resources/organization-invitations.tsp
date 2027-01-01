import "../transport/organization-roles.tsp";
import "./invitations.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** A Workspace an Invitation from the Organization admits to */
model SiteOrganizationInvitationWorkspace {
  /** The Workspace id */
  workspaceId: EntityId;

  /** The Role the Invitation gives there */
  role: SiteInvitableRole;
}

/** Invite email addresses into several Workspaces of the Organization at once */
model SiteCreateOrganizationInvitationInput {
  /** The addresses to invite, as typed, judged as an invite into one Workspace judges them */
  @minItems(1)
  @maxItems(500)
  emails: SiteInvitationAddress[];

  /** The Workspaces, with a Role in each. A Workspace named twice counts once. */
  @minItems(1)
  @maxItems(100)
  workspaces: SiteOrganizationInvitationWorkspace[];
}

/** An Invitation created or renewed from the Organization, with its one-time accept link */
model SiteIssuedOrganizationInvitation {
  /** The Invitation id */
  id: EntityId;

  /** The invited address */
  email: EmailAddress;

  /** The one-time accept link, shown only now: an email is also sent best-effort. */
  @secret
  inviteUrl: string;
}

/** A Workspace an address was not invited to, and why */
model SiteSkippedOrganizationInvitation {
  /** The address, normalized */
  email: EmailAddress;

  /** The Workspace id */
  workspaceId: EntityId;

  /** The Workspace's name */
  workspaceName: string;

  reason: SiteInvitationSkipReason;
}

/** What an invite from the Organization came to: one Invitation for each address invited somewhere,
 * and each Workspace an address was skipped for */
model SiteCreateOrganizationInvitationsResponse {
  invitations: SiteIssuedOrganizationInvitation[];
  skipped: SiteSkippedOrganizationInvitation[];
}

@route("/organizations/{organizationId}/invitations")
@tag("Site Organization Invitations")
namespace SiteOrganizationInvitations {
  /** Invite addresses into several Workspaces: each gets one email and one link that admits to all
   * of them. A Workspace the address is already a member of is skipped and named. 404 for a
   * Workspace that is not the Organization's; 409 for one that is suspended or deleted, and past the
   * daily limit of invited addresses, which counts an address once however many Workspaces it
   * names. */
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op create(
    @path organizationId: EntityId,
    @body body: SiteCreateOrganizationInvitationInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreateOrganizationInvitationsResponse;
      }
    | SiteErrorResponse;

  /** Renew a pending Invitation of the Organization as a whole, one made on a Workspace's team
   * included: a fresh link that ends the old one, mailed best-effort and returned once. It counts
   * against the daily limit. 409 past it, or when none of its Workspaces takes a member. */
  @route("/{invitationId}/resend")
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op resend(@path organizationId: EntityId, @path invitationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteIssuedOrganizationInvitation;
      }
    | SiteErrorResponse;

  /** Revoke a pending Invitation of the Organization as a whole */
  @route("/{invitationId}")
  @delete
  @requiresOrganizationRole(OrganizationRole.owner)
  op delete(@path organizationId: EntityId, @path invitationId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

import "../transport/organization-roles.tsp";
import "./organization-invitations.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** An address to make a Billing member of the Organization */
model SiteCreateOrganizationBillingMemberInput {
  /** The address, as typed, judged as an invite into a Workspace judges one */
  email: SiteInvitationAddress;
}

/** What inviting a Billing member came to */
model SiteCreateOrganizationBillingMemberResponse {
  /** The Invitation that was mailed, with its link; null when the person was among the
   * Organization's people already and has the role now */
  invitation: SiteIssuedOrganizationInvitation | null;
}

@route("/organizations/{organizationId}/billing-members")
@tag("Site Organization Billing Members")
namespace SiteOrganizationBillingMembers {
  /** Make the holder of an address a Billing member (ADR 0411), who opens the Billing page and
   * nothing else. A person in one of the Organization's Workspaces, or with a role in it, gets the
   * role at once; anybody else gets an Invitation that names the role and no Workspace, which counts
   * against the daily limit of invited addresses and is resent and revoked as the Organization's
   * other Invitations are. A Billing member already changes nothing. 409 for an Organization Owner,
   * whose role includes Billing, and past the daily limit. */
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op create(
    @path organizationId: EntityId,
    @body body: SiteCreateOrganizationBillingMemberInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteCreateOrganizationBillingMemberResponse;
      }
    | SiteErrorResponse;

  /** Remove the Billing member role from the User. 404 for a User who does not have it. */
  @route("/{userId}")
  @delete
  @requiresOrganizationRole(OrganizationRole.owner)
  op delete(@path organizationId: EntityId, @path userId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

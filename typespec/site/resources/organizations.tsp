import "../transport/organization-roles.tsp";
import "./workspaces.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** An Organization, what every Workspace belongs to (ADR 0411), as its Organization Owners see it */
model SiteOrganizationResource {
  /** The Organization id */
  id: EntityId;

  /** The Organization's name */
  name: string;

  /** The revision of the Organization this answer shows (ADR 0119): a change names it */
  revision: Revision;
}

/** An Organization the authenticated User has a role in */
model SiteUserOrganization {
  /** The Organization id */
  id: EntityId;

  /** The Organization's name */
  name: string;

  /** The User's role in it */
  role: OrganizationRole;

  /** Whether the Organization has a Billing page: true on an installation configured for the
   * Account link, which either role opens */
  accountLinkAvailable: boolean;
}

/** A short-lived signed token that proves to the external account page who the person is in an
 * Organization, with the address of that page. */
model SiteAccountLinkResource {
  /** Address of the external account page */
  url: string;

  /** Signed token (a JWT, EdDSA) naming the user (`sub`), the Organization (`organization_id`) and
   * the role in it (`role`, `owner` or `billing_member`); it expires within minutes. Verify it with
   * the key set published at /.well-known/jwks.json. */
  token: string;

  /** When the token expires */
  expiresAt: Timestamp;
}

/** An Owner of a Workspace of the Organization */
model SiteOrganizationWorkspaceOwner {
  /** The Owner's User id */
  userId: EntityId;

  /** The Owner's display name */
  name: string;

  /** The Owner's email */
  email: EmailAddress;
}

/** A Workspace of the Organization, as its Organization Owners see it: who runs it and where it
 * stands, and none of its data. */
model SiteOrganizationWorkspaceResource {
  /** The Workspace id */
  id: EntityId;

  /** The Workspace's name */
  name: string;

  /** Its Owners who have access, the longest-standing first */
  owners: SiteOrganizationWorkspaceOwner[];

  /** When it was suspended; null while it is not */
  suspendedAt: Timestamp | null;

  /** When it was deleted; null while it is live */
  discardedAt: Timestamp | null;

  /** When the data of a deleted Workspace will be erased; null while it is live */
  eraseAt: Timestamp | null;
}

/** Rename an Organization. No Workspace is renamed with it. */
@takesTheRead(SiteOrganizationResource)
model SiteUpdateOrganizationInput {
  /** The new name */
  name: Name;

  /** The revision the form read. Unlike a Workspace's settings (ADR 0205), it is compared: a
   * rename on an older one is refused with 409 `revision_changed` (#4130). */
  revision: Revision;
}

@route("/organizations/{organizationId}")
@tag("Site Organizations")
namespace SiteOrganizations {
  /** Get the Organization */
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op get(@path organizationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOrganizationResource;
      }
    | SiteErrorResponse;

  /** Rename the Organization. Recorded in the Organization audit log. */
  @put
  @requiresOrganizationRole(OrganizationRole.owner)
  op update(
    @path organizationId: EntityId,
    @body body: SiteUpdateOrganizationInput,
  ):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOrganizationResource;
      }
    | SiteErrorResponse;

  /** The Staff holds active now on the Organization, oldest key first, each with its link; empty
   * while nothing holds it. For an Organization Owner or a Billing member. */
  @route("/holds")
  @get
  @requiresOrganizationRole(OrganizationRole.billingMember)
  op listHolds(@path organizationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOrganizationHold[];
      }
    | SiteErrorResponse;

  /** Mint an Account link token, for an Organization Owner or a Billing member: it is calculated
   * and stored nowhere. Answers 404 when the installation has no Account link configured. */
  @route("/account-link-tokens")
  @post
  @requiresOrganizationRole(OrganizationRole.billingMember)
  op createAccountLinkToken(@path organizationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteAccountLinkResource;
      }
    | SiteErrorResponse;
}

@route("/organizations/{organizationId}/workspaces")
@tag("Site Organizations")
namespace SiteOrganizationWorkspaces {
  /** List every Workspace of the Organization not yet erased, the oldest first. */
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op list(@path organizationId: EntityId):
    | {
        @statusCode statusCode: 200;
        @body body: SiteOrganizationWorkspaceResource[];
      }
    | SiteErrorResponse;

  /** Make the caller an Owner of a live Workspace of the Organization, also as a member or a
   * Deactivated member there. Recorded in the Workspace's Audit log; a caller who is its Owner
   * already changes nothing. */
  @post
  @route("/{workspaceId}/ownership")
  @requiresOrganizationRole(OrganizationRole.owner)
  op takeOwnership(
    @path organizationId: EntityId,
    @path workspaceId: EntityId,
  ):
    | {
        @statusCode statusCode: 204;
      }
    | SiteErrorResponse;
}

@route("/organizations/{organizationId}/owners/{userId}")
@tag("Site Organization Owners")
namespace SiteOrganizationOwners {
  /** Appoint the person an Organization Owner: an active member of a live Workspace of the
   * Organization, and 404 for anyone else. One who has the role already changes nothing. Takes no
   * body; recorded in the Organization audit log. */
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op appoint(@path organizationId: EntityId, @path userId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;

  /** Take the role from an Organization Owner, or give up one's own. 409 for the last one, who
   * appoints another or hands the Organization over first; 404 for a person who is no Organization
   * Owner. No Membership changes. Recorded in the Organization audit log. */
  @delete
  @requiresOrganizationRole(OrganizationRole.owner)
  op remove(@path organizationId: EntityId, @path userId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;

  /** Hand the Organization over to an Owner of one of its live Workspaces: they become an
   * Organization Owner and are told by email, and the caller stops being one, in one step. 404 for
   * a person in none of its Workspaces; 409 for one who owns none of them or is an Organization
   * Owner already. Takes no body; recorded in the Organization audit log. */
  @post
  @route("/hand-over")
  @requiresOrganizationRole(OrganizationRole.owner)
  op handOver(@path organizationId: EntityId, @path userId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

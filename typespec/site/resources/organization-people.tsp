import "../transport/organization-roles.tsp";
import "../list-search.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** A Workspace of the Organization, as the people list names it */
model SiteOrganizationPersonPlace {
  /** The Workspace id */
  id: EntityId;

  /** The Workspace's name */
  name: string;

  /** When the Workspace was deleted: it stays listed until it is erased; null for a live one */
  deletedAt: Timestamp | null;
}

/** A person's Membership in one Workspace of the Organization */
model SiteOrganizationPersonMembership {
  /** The Membership id, which a Reactivation names */
  id: EntityId;

  workspace: SiteOrganizationPersonPlace;

  /** The person's Role there */
  role: SiteMembershipRole;

  /** When the person was deactivated there; null while they have access */
  deactivatedAt: Timestamp | null;
}

/** A pending Invitation of a person to one Workspace of the Organization */
model SiteOrganizationPersonInvitation {
  /** The Invitation id */
  id: EntityId;

  workspace: SiteOrganizationPersonPlace;

  /** The Role the Invitation gives */
  role: SiteInvitableRole;
}

/** One person of an Organization: everything they have in it, and nothing of another */
model SiteOrganizationPerson {
  /** The person's address, which tells the rows apart */
  email: EmailAddress;

  /** The person's name; null for an address that is only invited */
  name: string | null;

  /** The person's User id; null for an address that is only invited */
  userId: EntityId | null;

  /** The person's role in the Organization; null for most people */
  organizationRole: OrganizationRole | null;

  /** The Workspaces the person is in, the Deactivated Memberships among them */
  memberships: SiteOrganizationPersonMembership[];

  /** The Workspaces the person is invited to and has not joined */
  invitations: SiteOrganizationPersonInvitation[];

  /** The pending Invitation to be a Billing member, which names no Workspace; null without one */
  billingInvitationId: EntityId | null;
}

/** What deactivating a person everywhere would do now, for its confirmation to name */
model SiteOrganizationDeactivationPreview {
  /** The Workspaces where the person has access and loses it */
  loses: SiteOrganizationPersonPlace[];

  /** Those of them whose only Owner the person is: the caller becomes an Owner there first */
  becomesOwnerOf: SiteOrganizationPersonPlace[];

  /** Whether the person is a Billing member, which ends too */
  endsBillingRole: boolean;
}

@route("/organizations/{organizationId}")
@tag("Site Organization People")
namespace SiteOrganizationPeople {
  /** List the people of the Organization: everyone with a Membership or a pending Invitation in one of
   * its Workspaces, or a role in it, by name. The search is a part of a name or of an address. */
  @route("/people")
  @list
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op list(@path organizationId: EntityId, ...PageQuery, ...SiteListSearch):
    | Page<SiteOrganizationPerson>
    | SiteErrorResponse;

  /** Reactivate a Deactivated member of one Workspace of the Organization with the Role they had, as
   * that Workspace's team does (ADR 0318), and record it in its Audit log. The caller needs no
   * Membership there. 404 for a Workspace that is not the Organization's or is deleted; 409 when the
   * member is not Deactivated. Takes no body. */
  @route("/workspaces/{workspaceId}/memberships/{membershipId}/reactivate")
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op reactivate(
    @path organizationId: EntityId,
    @path workspaceId: EntityId,
    @path membershipId: EntityId,
  ): NoContentResponse | SiteErrorResponse;

  /** Say what deactivating the person everywhere would do now. 404 for a User who is not among the
   * Organization's people; 409 for an Organization Owner, the caller included. */
  @route("/people/{userId}/deactivation")
  @get
  @requiresOrganizationRole(OrganizationRole.owner)
  op previewDeactivation(
    @path organizationId: EntityId,
    @path userId: EntityId,
  ): SiteOrganizationDeactivationPreview | SiteErrorResponse;

  /** Deactivate the person everywhere (ADR 0411): in every Workspace of the Organization that is not
   * erased, those in their 30 days after deletion included, all or nothing. Each is an ordinary
   * Deactivation (ADR 0318), recorded in that Workspace's Audit log, and their pending Invitations
   * into these Workspaces end. So do their Billing member role and a pending Invitation to it. Where they are the only Owner, the caller becomes an Owner first,
   * whether or not they are a member there. 404 for a User who is not among the Organization's
   * people; 409 for an Organization Owner, the caller included. Takes no body. */
  @route("/people/{userId}/deactivate")
  @post
  @requiresOrganizationRole(OrganizationRole.owner)
  op deactivateEverywhere(
    @path organizationId: EntityId,
    @path userId: EntityId,
  ): NoContentResponse | SiteErrorResponse;
}

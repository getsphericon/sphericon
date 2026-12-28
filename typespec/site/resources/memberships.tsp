using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A User's permission level in a Workspace */
enum SiteMembershipRole {
  owner,
  admin,
  member,
}

/** How a member got in */
enum SiteMembershipSource {
  creator,
  invitation,
  domain,
  link,

  /** An Organization Owner who made themself an Owner (ADR 0411) */
  organization,
}

/** A Membership — the join granting a User access to the workspace with a Role */
@resource("memberships")
@segment("memberships")
@parentResource(SiteWorkspaceResource)
model SiteMembershipResource {
  /** Unique identifier */
  @key("membershipId")
  id: EntityId;

  /** The member's User id */
  userId: EntityId;

  /** The member's email */
  email: EmailAddress;

  /** The member's display name */
  name: string;

  /** The member's role in this workspace */
  role: SiteMembershipRole;

  /** How the member got in */
  source: SiteMembershipSource;

  /** When the member joined */
  createdAt: Timestamp;

  /** When an Owner or Admin deactivated the member (ADR 0318); null for a member with access */
  deactivatedAt: Timestamp | null;

  /** Whether the member made the Workspace's standing Join link, which ends when they may no longer invite (ADR 0354) */
  hasJoinLink: boolean;
}

/** Change a member's role. Only an owner may grant/transfer the owner role. A Deactivated member's role cannot be changed (409). */
@takesTheRead(SiteMembershipResource)
model SiteUpdateMembershipInput {
  role: SiteMembershipRole;
}

// Bespoke (not WorkspaceCrud): members are created by accepting an Invitation,
// never via POST; only role change (PUT), Deactivation, Reactivation and Delete for good are exposed.
@tag("Site Memberships")
namespace SiteMemberships {
  /** List the workspace's members */
  @listsResource(SiteMembershipResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  op list(...ResourceCollectionParameters<SiteMembershipResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteMembershipResource[];
      }
    | SiteErrorResponse;

  /** Change a member's role (owner/admin only; owner-only to grant owner) */
  @updatesResource(SiteMembershipResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op update(
    ...ResourceParameters<SiteMembershipResource>,
    @body body: SiteUpdateMembershipInput,
  ): SiteMembershipResource | SiteErrorResponse;

  /** Deactivate a member (ADR 0318): they lose access at once, their Personal tokens and Agent connections in the
   * Workspace are revoked, and they stay listed as Deactivated until a Reactivation or Delete for good. Owner/admin
   * only; owner-only for an owner; the last owner cannot be deactivated (409). Takes no body. 409 when the member is
   * already Deactivated. */
  @action("deactivate")
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op deactivate(...ResourceParameters<SiteMembershipResource>):
    | SiteMembershipResource
    | SiteErrorResponse;

  /** Reactivate a Deactivated member with the Role they had (ADR 0318); the tokens and connections revoked at
   * deactivation do not come back. Owner/admin only; owner-only for an owner. Takes no body. 409 when the member is
   * not Deactivated. */
  @action("reactivate")
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op reactivate(...ResourceParameters<SiteMembershipResource>):
    | SiteMembershipResource
    | SiteErrorResponse;

  /** Delete a Deactivated member for good (ADR 0318): the Membership is deleted and the person may join again like
   * anyone. Owner/admin only; owner-only for an owner. 409 when the member is not Deactivated. */
  @deletesResource(SiteMembershipResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.membersManage])
  op delete(...ResourceParameters<SiteMembershipResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Reset the member's Second factor (owner/admin only; owner-only for an owner), which needs the same right in
   * every other Workspace of the member: clears an active or pending factor, its Recovery codes and Passkeys, ends
   * every session of theirs, records the reset in each of their Workspaces and mails them. The acting session is
   * untouched. 409 when the member has neither an active or pending Second factor nor a Passkey; 400 when the
   * member is the caller (who disables their own with a password and a code), or belongs to another Workspace where
   * the caller may not reset it (the refusal names no Workspace). */
  @action("reset-second-factor")
  @autoRoute
  @requiresPermissions(#[Permission.secondFactorManage])
  op resetSecondFactor(...ResourceParameters<SiteMembershipResource>):
    | NoContentResponse
    | SiteErrorResponse;
}

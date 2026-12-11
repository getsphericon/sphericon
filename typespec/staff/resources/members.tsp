using TypeSpec.Http;

namespace Sphericon;

/** A Staff account with its current grants and recorded disable time, if disabled. */
model StaffMemberResource extends StaffResource {
  permissions: StaffPermission[];
  disabledAt?: Timestamp;
}

model StaffMemberList {
  items: StaffMemberResource[];
}

@route("/members")
@tag("Staff Members")
namespace StaffMembers {
  /** List Staff accounts and their grants, including disabled accounts. */
  @get
  @requiresStaffPermissions(#[StaffPermission.staffMembersRead])
  op list(): StaffMemberList | Problem;

  /** Grant a permission the actor currently holds. Requires a recent TOTP confirmation. */
  @put
  @route("/{id}/grants/{permission}")
  @requiresStaffPermissions(#[StaffPermission.staffGrantsGrant])
  op grant(@path id: EntityId, @path permission: StaffPermission):
    | NoContentResponse
    | Problem;

  /** Revoke a permission. Existing sessions lose it on their next request. */
  @delete
  @route("/{id}/grants/{permission}")
  @requiresStaffPermissions(#[StaffPermission.staffGrantsRevoke])
  op revoke(@path id: EntityId, @path permission: StaffPermission):
    | NoContentResponse
    | Problem;

  /** Disable an account and end its sessions and login challenges. Requires a recent TOTP confirmation. */
  @post
  @route("/{id}/disable")
  @requiresStaffPermissions(#[StaffPermission.staffMembersDisable])
  op disable(@path id: EntityId): NoContentResponse | Problem;
}

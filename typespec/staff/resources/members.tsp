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

// The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).  The routes of its operations extend it.
@route("/members")
@tag("Staff Members")
namespace StaffMembers {
  /** List Staff accounts and their grants, including disabled accounts. */
  @get
  @requiresStaffPermissions(#[StaffPermission.staffMembersRead])
  op list(): StaffMemberList | Problem;

  /** Grant a permission the actor currently holds. Requires a recent TOTP confirmation. */
  @put
  @route("/{memberId}/grants/{permission}")
  @requiresStaffPermissions(#[StaffPermission.staffGrantsGrant])
  op grant(@path memberId: EntityId, @path permission: StaffPermission):
    | NoContentResponse
    | Problem;

  /** Revoke a permission. Existing sessions lose it on their next request. */
  @delete
  @route("/{memberId}/grants/{permission}")
  @requiresStaffPermissions(#[StaffPermission.staffGrantsRevoke])
  op revoke(@path memberId: EntityId, @path permission: StaffPermission):
    | NoContentResponse
    | Problem;

  /** Disable an account and end its sessions and login challenges. Requires a recent TOTP confirmation. */
  @post
  @route("/{memberId}/disable")
  @requiresStaffPermissions(#[StaffPermission.staffMembersDisable])
  op disable(@path memberId: EntityId): NoContentResponse | Problem;
}

import "../../common/cursor-pages.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** Who performed an audited change, as the Workspace's own team sees it */
enum StaffAuditActorKind {
  user,
  api_token,
  staff,
  service,
  system,
}

/** The actor of an Audit entry */
model StaffAuditActor {
  /** The kind of actor; a staff member carries no id and the name "Sphericon staff"; a service is a Service credential, named as the Staff member who issued it chose */
  kind: StaffAuditActorKind;

  /** The actor's id (a User id or an API token id); null for the system and a staff member */
  id: string | null;

  /** Display name snapshot taken when the entry was written */
  name: string | null;
}

/** One immutable Audit entry of a Workspace. Secrets are never recorded; they appear as changed only. */
model StaffAuditEntryResource is AuditEntryOf<StaffAuditActor>;

/** A page of a Workspace's Audit log, newest first */
model StaffAuditEntryList is CursorPage<StaffAuditEntryResource>;

@tag("StaffMember Workspaces")
@route("/workspaces/{workspaceId}/audit-entries")
namespace StaffWorkspaceAudit {
  /** One Workspace's Audit log, newest first. Empty when the instance has no Audit license, since nothing is then recorded. */
  @get
  @requiresStaffPermissions(#[StaffPermission.workspaceAuditLogRead])
  op list(
    @path workspaceId: EntityId,
    ...CursorQuery,

    /** Only entries recording this action. */
    @query action?: string,
  ): StaffAuditEntryList | Problem;
}

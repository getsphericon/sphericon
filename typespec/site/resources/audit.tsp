import "../transport/audit-log.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** The values that occur in a Workspace's Audit log, offered as the choices of its filter */
model SiteAuditFacets {
  /** Every actor with an entry in the log, by kind, then name, then id; one id-less staff member stands for the platform staff, and each actor carries its latest name snapshot */
  actors: AuditActor[];

  /** Every action with an entry in the log, sorted */
  actions: AuditAction[];

  /** Every target type with an entry in the log, sorted */
  targetTypes: string[];
}

/** A number of days an Audit log is kept: 1 to 3650 */
@minValue(1)
@maxValue(3650)
scalar RetentionDays extends int32;

/** How long the Audit log is kept; the Enterprise advanced-retention control */
model SiteAuditRetention {
  /** Entries older than this many days are pruned; null keeps them forever */
  retentionDays: RetentionDays | null;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the retention may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** A change of how long the Audit log is kept */
@takesTheRead(SiteAuditRetention)
model SiteAuditRetentionInput {
  /** Entries older than this many days are pruned; null keeps them forever */
  retentionDays: RetentionDays | null;
}

@tag("Site Audit")
namespace SiteAudit {
  /** List the workspace's Audit log, newest first (Enterprise; owner and admin only) */
  @get
  @requiresPermissions(#[Permission.auditRead])
  @action("audit-entries")
  @autoRoute
  op list(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...AuditFilter,
    ...PageQuery,
  ): Page<AuditEntryResource> | SiteErrorResponse;

  /** The actors, actions and target types that occur in the Audit log, for its filter (Enterprise; owner and admin only) */
  @get
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/audit-entries/facets")
  @requiresPermissions(#[Permission.auditRead])
  op facets(@path workspaceId: EntityId): SiteAuditFacets | SiteErrorResponse;

  /** Export the Audit log as CSV, newest first, narrowed by the same filter as the list (Enterprise; owner and admin only) */
  @get
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/audit-entries/export")
  @requiresPermissions(#[Permission.auditRead])
  op export(@path workspaceId: EntityId, ...AuditFilter):
    | {
        @header contentType: "text/csv";
        @header contentDisposition: string;
        @body body: string;
      }
    | SiteErrorResponse;

  /** Read the Audit log retention window (Enterprise; owner and admin only) */
  @get
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/audit-entries/retention")
  @requiresPermissions(#[Permission.auditConfigure])
  op getRetention(@path workspaceId: EntityId):
    | SiteAuditRetention
    | SiteErrorResponse;

  /** Set or clear the Audit log retention window; recorded as an Audit entry (Enterprise; owner and admin only) */
  @put
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/audit-entries/retention")
  @requiresPermissions(#[Permission.auditConfigure])
  op setRetention(
    @path workspaceId: EntityId,
    @body body: SiteAuditRetentionInput,
  ): SiteAuditRetention | SiteErrorResponse;
}

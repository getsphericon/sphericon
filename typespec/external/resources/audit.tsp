import "../transport/audit-log.tsp";

using TypeSpec.Http;

namespace Sphericon;

// A report or list computed from stored data: a noun with no id, so there is nothing to `@key`. The routes of its operations extend it.
@route("/audit-entries")
@tag("Audit")
namespace AuditEntries {
  /** List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope) */
  @summary("List the Audit log")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.auditRead])
  op list(...AuditFilter, ...NumberedQuery):
    | RateLimited<AuditEntryPage>
    | ApiProblem;
}

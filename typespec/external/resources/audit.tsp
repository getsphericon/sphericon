import "../transport/audit-log.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

// The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/audit-entries")
@tag("Audit")
namespace AuditEntries {
  /** List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope) */
  @list
  @get
  @requiresScopes(#[ApiTokenScope.auditRead])
  op list(...AuditFilter, ...CursorQuery):
    | RateLimited<AuditEntryList>
    | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** One row of the Audit stream (Enterprise): an Audit entry as a machine reads it. Entries are append-only, so a row is delivered once; a Staff member's entry shows as `staff` with the name "Sphericon staff" and no id, like on every read surface */
model ExportAuditRow {
  /** Unique identifier */
  id: EntityId;

  /** When the change happened */
  occurredAt: Timestamp;

  /** Who did it: `user`, `api_token`, `staff` or `system` */
  actorKind: string;

  /** The actor's id; absent for the system and for Staff */
  actorId: string | null;

  /** Display name of the actor when the entry was written */
  actorName: string | null;

  /** What the actor acted with: `session`, `personal_token`, `agent_connection` or `api_token`; absent for the system, Staff and work the server does for a User */
  credentialKind: AuditCredentialKind | null;

  /** The id of the token the actor acted with; absent for a session */
  credentialTokenId: string | null;

  /** Name of that token when the entry was written */
  credentialTokenName: string | null;

  /** An Agent connection's client name, as the client declared it when the entry was written */
  @untrusted
  credentialClientName: string | null;

  /** The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document */
  @untrusted
  credentialClientHost: string | null;

  /** What was done */
  action: AuditAction;

  /** What it was done to */
  targetType: string;

  /** The target's id */
  targetId: string | null;

  /** The target's name when the entry was written; absent for a Contact */
  targetName: string | null;

  /** Before/after of the changed fields as one JSON column; secrets appear as changed only */
  diff: JsonObject;

  /** Request id of the change */
  requestId: string | null;

  /** Client address of the change */
  ip: string | null;

  /** Client user agent of the change */
  userAgent: string | null;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last change timestamp: the cursor column */
  updatedAt: Timestamp;
}

@route("/export")
@tag("Export")
namespace Export {
  /**
   * Read the Workspace's Audit entries, oldest first (Enterprise; needs the `export:read`
   * scope and the `audit` feature). Each line of the body is an `ExportAuditRow`; every key
   * is always present. The Audit log list is the human read; this is the machine stream.
   */
  @get
  @route("/audit")
  @requiresScopes(#[ApiTokenScope.exportRead])
  op audit(...ExportPageQuery): ExportPage | ApiProblem;
}

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** One row of the Audit stream (Enterprise): an Audit entry as a machine reads it. Entries are append-only, so a row is delivered once; a Staff member's entry shows as `staff` with the name "Sphericon staff" and no id, like on every read surface */
model ExportAuditRow {
  /** Unique identifier */
  id: EntityId;

  /** When the change happened */
  occurred_at: Timestamp;

  /** Who did it: `user`, `api_token`, `staff` or `system` */
  actor_kind: string;

  /** The actor's id; absent for the system and for Staff */
  actor_id: string | null;

  /** Display name of the actor when the entry was written */
  actor_name: string | null;

  /** What the actor acted with: `session`, `personal_token`, `agent_connection` or `api_token`; absent for the system, Staff and work the server does for a User */
  credential_kind: AuditCredentialKind | null;

  /** The id of the token the actor acted with; absent for a session */
  credential_token_id: string | null;

  /** Name of that token when the entry was written */
  credential_token_name: string | null;

  /** An Agent connection's client name, as the client declared it when the entry was written */
  @untrusted
  credential_client_name: string | null;

  /** The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document */
  @untrusted
  credential_client_host: string | null;

  /** What was done */
  action: AuditAction;

  /** What it was done to */
  target_type: string;

  /** The target's id */
  target_id: string | null;

  /** The target's name when the entry was written; absent for a Contact */
  target_name: string | null;

  /** Before/after of the changed fields as one JSON column; secrets appear as changed only */
  diff: JsonObject;

  /** Request id of the change */
  request_id: string | null;

  /** Client address of the change */
  ip: string | null;

  /** Client user agent of the change */
  user_agent: string | null;

  /** Creation timestamp */
  created_at: Timestamp;

  /** Last change timestamp: the cursor column */
  updated_at: Timestamp;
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
  op audit(...ExportPageQuery): ExportPage | Problem;
}

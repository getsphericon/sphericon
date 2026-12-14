using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** The stream a Removal names the removed row of */
enum ExportRemovalStream {
  /** The Events stream */
  events,
}

/**
 * One row of the Removals stream: a row of another stream that was deleted, so a consumer deletes
 * it from its copy. Today it announces the open or click Event a refusal of Engagement tracking
 * deleted; an Erasure's deletions are announced by the Erasures stream. Apply it by `stream` and
 * `rowId`, even when an older page of that stream arrives after it. A row is never changed once
 * written.
 */
model ExportRemovalRow {
  /** Unique identifier */
  id: EntityId;

  /** The stream the removed row belonged to */
  stream: ExportRemovalStream;

  /** The id the removed row had in that stream */
  rowId: EntityId;

  /** When the row was removed */
  removedAt: Timestamp;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last change timestamp: the cursor column and the version of the row */
  updatedAt: Timestamp;
}

@route("/export")
@tag("Export")
namespace Export {
  /**
   * Read the Workspace's Removals, oldest first (Enterprise; needs the `export:read` scope).
   * Each line of the body is an `ExportRemovalRow`; every key is always present. A row is never
   * deleted for its age, so a consumer resumes from its cursor however long it was away.
   */
  @get
  @route("/removals")
  @requiresScopes(#[ApiTokenScope.exportRead])
  op removals(...ExportPageQuery): ExportPage | ApiProblem;
}

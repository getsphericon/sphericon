using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * One page of an Export stream (Enterprise, ADR 0045, ADR 0251): newline-delimited JSON, one row
 * per line with no envelope, so the body loads as ClickHouse `JSONEachRow`. The row
 * schema is named by each operation. The next cursor is the `X-Next-Cursor` header;
 * pass it as `cursor` for the next page. The cursor is the position after the last row of
 * the page and the next page includes everything at or after it, so nothing is lost across a page
 * edge and nothing is read twice: resume from the cursor, with no overlap. A page stops before
 * a row whose transaction has yet to commit, so a row that commits late is never passed over; a
 * page with no rows, which includes one that waits on a long transaction, returns the cursor it was
 * given. A row that changes is delivered again: keep the latest version per `id`.
 */
model ExportPage {
  @header contentType: "application/x-ndjson";

  /** Opaque cursor for the next page */
  @header("X-Next-Cursor") nextCursor: string;

  ...ApiResponseHeaders;
  @body body: bytes;
}

/** The query parameters every Export stream takes */
model ExportPageQuery {
  /** Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning */
  @query cursor?: string;

  /** Page size */
  @query
  @minValue(1)
  @maxValue(10000)
  limit?: int32 = 1000;
}

/** One row of the Events stream. A row is delivered again whenever it changes (an anonymous Event stitched onto a Contact, an `email.*` Event anonymized by an Erasure) */
model ExportEventRow {
  /** Unique identifier */
  id: EntityId;

  /** Event action */
  action: string;

  /** Event properties as one JSON column */
  properties: JsonObject;

  /** The Contact the Event is about; absent for an anonymous Event */
  contactId: EntityId | null;

  /** The anonymous device the Event came from */
  visitorId: string | null;

  /** The namespace of that visitor id; null when the Event has no visitor */
  visitorNamespace: VisitorNamespace | null;

  /** Canonical subject identifier snapshot; empty for an anonymous Event */
  subjectId: string;

  /** Email address snapshot; absent once anonymized */
  email: string | null;

  /** Phone number snapshot; absent once anonymized */
  phone: string | null;

  /** When the Event happened: the time the sender gave, or when it was published if it gave none */
  occurredAt: Timestamp;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last change timestamp: the version of the row */
  updatedAt: Timestamp;
}

@route("/export")
@tag("Export")
namespace Export {
  /**
   * Read the Workspace's Events, oldest change first (Enterprise; needs the `export:read`
   * scope). Each line of the body is an `ExportEventRow`; every key is always present.
   */
  @get
  @route("/events")
  @requiresScopes(#[ApiTokenScope.exportRead])
  op events(...ExportPageQuery): ExportPage | ApiProblem;
}

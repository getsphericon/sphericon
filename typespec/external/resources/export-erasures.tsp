using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * One row of the Erasures stream: the keys one Erasure matched on, so a consumer deletes the
 * same rows from its copy. Match on any of them: `contactId` on Events and Contacts,
 * `subjectId` on Events, `visitors` on Events (an Event matches when its `visitorId` and `visitorNamespace` are both the entry's), `emailHash` and `phoneHash` against
 * the SHA-256 (hex) of the lowercased address or of the phone number as stored. The address
 * and the phone themselves are never part of the stream. A row is never changed once written.
 */
model ExportErasureRow {
  /** Unique identifier */
  id: EntityId;

  /** The erased Contact; absent when the Erasure named an address or an anonymous Visitor with no Contact */
  contactId: EntityId | null;

  /** The customer's own id for the person (the Contact's `subjectId`, or its Sphericon id when it had none); empty when there was none */
  subjectId: string;

  /** The anonymous devices erased with the Contact, each with the namespace its id is in */
  visitors: ErasedVisitor[];

  /** SHA-256, as lowercase hex, of the lowercased email address; absent when there was none */
  emailHash: string | null;

  /** SHA-256, as lowercase hex, of the phone number; absent when there was none */
  phoneHash: string | null;

  /** When the Erasure happened */
  erasedAt: Timestamp;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last change timestamp: the cursor column and the version of the row */
  updatedAt: Timestamp;
}

@route("/export")
@tag("Export")
namespace Export {
  /**
   * Read the Workspace's Erasures, oldest first (Enterprise; needs the `export:read` scope).
   * Each line of the body is an `ExportErasureRow`; every key is always present. A row is never
   * deleted for its age, so a consumer resumes from its cursor however long it was away.
   */
  @get
  @route("/erasures")
  @requiresScopes(#[ApiTokenScope.exportRead])
  op erasures(...ExportPageQuery): ExportPage | ApiProblem;
}

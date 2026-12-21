using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

@route("/workspaces/{workspaceId}")
@tag("Site Automations")
namespace SiteEnrollments {
  /** List an Automation's Enrollments, newest first */
  @get
  @route("/automations/{automationId}/enrollments")
  @requiresPermissions(#[])
  op list(
    @path workspaceId: EntityId,
    @path automationId: EntityId,
    ...PageQuery,

    /** Only Enrollments in this progress state */
    @query progressState?: EnrollmentProgressState,

    /** Only enrollments for this contact ID. */
    @query search?: string,

    /** Only enrollments with a recorded HTTP failure. */
    @query withFailure?: boolean,
  ): Page<EnrollmentResource> | SiteErrorResponse;

  /** Get one Enrollment */
  @get
  @route("/enrollments/{enrollmentId}")
  @requiresPermissions(#[])
  op get(@path workspaceId: EntityId, @path enrollmentId: EntityId):
    | EnrollmentResource
    | SiteErrorResponse;
}

@route("/workspaces/{workspaceId}/automations/{automationId}/skipped-entries")
@tag("Site Automations")
namespace SiteSkippedEntries {
  /** List an automation's skipped entries, newest first: the entries its entry checks refused, each
   * with its reason */
  @get
  @requiresPermissions(#[])
  op list(
    @path workspaceId: EntityId,
    @path automationId: EntityId,
    ...PageQuery,

    /** Only the skipped entries of this contact */
    @query contactId?: EntityId,
  ): Page<SkippedEntryResource> | SiteErrorResponse;
}

using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@tag("Site Automations")
namespace SiteEnrollments {
  /** List an Automation's Enrollments, newest first */
  @get
  @action("enrollments")
  @autoRoute
  @requiresPermissions(#[])
  op list(
    ...ResourceParameters<SiteAutomationResource>,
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
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/workspaces/{workspaceId}/enrollments/{enrollmentId}")
  @requiresPermissions(#[])
  op get(@path workspaceId: EntityId, @path enrollmentId: EntityId):
    | EnrollmentResource
    | SiteErrorResponse;
}

@tag("Site Automations")
namespace SiteSkippedEntries {
  /** List an automation's skipped entries, newest first: the entries its entry checks refused, each
   * with its reason */
  @get
  @requiresPermissions(#[])
  @action("skipped-entries")
  @autoRoute
  op list(
    ...ResourceParameters<SiteAutomationResource>,
    ...PageQuery,

    /** Only the skipped entries of this contact */
    @query contactId?: EntityId,
  ): Page<SkippedEntryResource> | SiteErrorResponse;
}

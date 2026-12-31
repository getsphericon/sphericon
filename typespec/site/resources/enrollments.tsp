using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

@tag("Site Automations")
namespace SiteEnrollments {
  /** List an Automation's Enrollments, newest first */
  @list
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
  @list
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

/** An Enrollment as its Contact's page lists it: the Automation and where the Contact is in it */
model SiteContactEnrollment {
  /** Unique identifier */
  id: EntityId;

  /** The Automation the Contact was enrolled in, archived or not */
  automationId: EntityId;

  /** The name of the Automation */
  automationName: string;

  /** Where the Enrollment is */
  progressState: EnrollmentProgressState;

  /** When the Contact was enrolled */
  createdAt: Timestamp;

  /** When the Enrollment completed, failed, exited or reached its goal; null while it runs */
  endedAt: Timestamp | null;
}

@tag("Site Contacts")
namespace SiteContactEnrollments {
  /** List a Contact's Enrollments in every Automation, newest first */
  @list
  @get
  @requiresPermissions(#[])
  @action("enrollments")
  @autoRoute
  op list(...ResourceParameters<SiteContactResource>, ...PageQuery):
    | Page<SiteContactEnrollment>
    | SiteErrorResponse;
}

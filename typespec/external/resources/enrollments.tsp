using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A page of an Automation's Enrollments, with the exact totals of the Automation's Enrollments (ADR 0342) */
@example(#{ items: #[enrollmentExample], totalItems: 1, totalPages: 1 })
model EnrollmentPage is NumberedPage<EnrollmentResource>;

@tag("Enrollments")
namespace Enrollments {
  /** List an Automation's Enrollments, newest first. Needs the enrollments:read and contacts:read scopes. */
  @summary("List an Automation's Enrollments")
  @list
  @get
  @action("enrollments")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.enrollmentsRead, ApiTokenScope.contactsRead])
  op list(
    ...ResourceParameters<AutomationResource>,
    ...NumberedQuery,

    /** Only Enrollments in this progress state */
    @query progressState?: EnrollmentProgressState,
  ): RateLimited<EnrollmentPage> | ApiProblem;

  /** Get one Enrollment. Needs the enrollments:read and contacts:read scopes. */
  @summary("Read an Enrollment")
  @get
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/enrollments/{enrollmentId}")
  @requiresScopes(#[ApiTokenScope.enrollmentsRead, ApiTokenScope.contactsRead])
  op get(
    /** The id of the Enrollment to read */
    @path enrollmentId: EntityId,
  ): RateLimited<EnrollmentResource> | ApiProblem;

  /** Read an Enrollment's recorded path. Needs the enrollments:read and contacts:read scopes. */
  @summary("Read an Enrollment's timeline")
  @get
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/enrollments/{enrollmentId}/timeline")
  @requiresScopes(#[ApiTokenScope.enrollmentsRead, ApiTokenScope.contactsRead])
  op timeline(
    /** The id of the Enrollment whose timeline to read */
    @path enrollmentId: EntityId,
  ): RateLimited<EnrollmentTimeline> | ApiProblem;
}

/** A page of an Automation's skipped entries, with the exact totals of the Automation's skipped entries (ADR 0342) */
@example(#{ items: #[skippedEntryExample], totalItems: 1, totalPages: 1 })
model SkippedEntryPage is NumberedPage<SkippedEntryResource>;

@tag("Automations")
namespace SkippedEntries {
  /** List an automation's skipped entries, newest first: the entries its entry checks refused, each
   * with its reason. Needs the automations:read scope. */
  @summary("List an Automation's skipped entries")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.automationsRead])
  @action("skipped-entries")
  @autoRoute
  op list(
    ...ResourceParameters<AutomationResource>,
    ...NumberedQuery,

    /** Only the skipped entries of this contact */
    @query contactId?: EntityId,
  ): RateLimited<SkippedEntryPage> | ApiProblem;
}

/** An Enrollment as the API shows it, kept for the list's example */
const enrollmentExample: EnrollmentResource = #{
  id: "enr_01HZXA2B3C4D5E6F7G8H9J0K1M",
  automationId: "aut_01HZX9A1B2C3D4E5F6G7H8J9K0",
  contactId: "ct_01HZX8K2M4N6P8Q0R2S4T6V8W0",
  progressState: EnrollmentProgressState.active,
  ordinal: 1,
  timeline: #[],
  awaited: #[],
  http: #[],
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

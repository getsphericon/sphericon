using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A page of an Automation's Enrollments. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[enrollmentExample], nextCursor: null })
model EnrollmentList is CursorPage<EnrollmentResource>;

@tag("Enrollments")
namespace Enrollments {
  /** List an Automation's Enrollments, newest first. Needs the enrollments:read scope. */
  @list
  @get
  @action("enrollments")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.enrollmentsRead])
  op list(
    ...ResourceParameters<AutomationResource>,
    ...CursorQuery,

    /** Only Enrollments in this progress state */
    @query progressState?: EnrollmentProgressState,
  ): RateLimited<EnrollmentList> | ApiProblem;

  /** Get one Enrollment. Needs the enrollments:read scope. */
  @get
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/enrollments/{enrollmentId}")
  @requiresScopes(#[ApiTokenScope.enrollmentsRead])
  op get(
    /** The id of the Enrollment to read */
    @path enrollmentId: EntityId,
  ): RateLimited<EnrollmentResource> | ApiProblem;

  /** Read an Enrollment's recorded path. Needs the automations:read scope. */
  @get
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/enrollments/{enrollmentId}/timeline")
  @requiresScopes(#[ApiTokenScope.automationsRead])
  op timeline(
    /** The id of the Enrollment whose timeline to read */
    @path enrollmentId: EntityId,
  ): RateLimited<EnrollmentTimeline> | ApiProblem;
}

/** A page of an Automation's skipped entries. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[skippedEntryExample], nextCursor: null })
model SkippedEntryList is CursorPage<SkippedEntryResource>;

@tag("Automations")
namespace SkippedEntries {
  /** List an automation's skipped entries, newest first: the entries its entry checks refused, each
   * with its reason. Needs the automations:read scope. */
  @list
  @get
  @requiresScopes(#[ApiTokenScope.automationsRead])
  @action("skipped-entries")
  @autoRoute
  op list(
    ...ResourceParameters<AutomationResource>,
    ...CursorQuery,

    /** Only the skipped entries of this contact */
    @query contactId?: EntityId,
  ): RateLimited<SkippedEntryList> | ApiProblem;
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

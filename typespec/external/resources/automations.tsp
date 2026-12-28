using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** An automation's results over a period of Report days, read from its enrollments, with the
 * period just before it to compare with */
model AutomationResults {
  /** The period asked for */
  current: AutomationPeriodResults;

  /** As many Report days just before it */
  previous: AutomationPeriodResults;

  /** The current period by Report day, or by week when it is longer than 92 days, oldest first, a step with nothing at zero */
  series: AutomationResultsPoint[];
}

const automationResultsExample = #{
  current: automationPeriodResultsExample,
  previous: automationPeriodResultsExample,
  series: #[],
};

/** An Automation: an event-triggered, ordered sequence of steps. Edits write a draft beside the
 * live version, and only publishing (a send-class operation) changes what it does. Created
 * automations are always inactive, with the definition as their draft. */
@resource("automations")
@segment("automations")
@example(automationExample)
model AutomationResource {
  /** Unique identifier */
  @key("automationId")
  id: EntityId;

  /** Automation name */
  name: string;

  /** The topic it belongs to (ADR 0276); null for none. It is fixed once a marketing message of the automation was sent. */
  topicId: EntityId | null;

  /** The name recipients see on their Preference page, or null when unset. */
  publicName: Name | null;

  /** Whether it acts: active enrolls Contacts, inactive enrolls nobody */
  activityState: AutomationActivityState;

  /** What it does now: the version new enrollments begin on; null until first published */
  live: AutomationVersion | null;

  /** Unpublished changes, the one version above live; null when there are none */
  draft: AutomationVersion | null;

  /** When the automation was archived; null while it is kept */
  archivedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;

  /** The enrollments Deactivate ended: those active when it landed, now `exited` (ADR 0212). Answered by Deactivate only. */
  ended?: int32;
}

/** Filter of the automation list */
model AutomationsListFilter {
  /** true lists the archived automations instead of the kept ones; the default hides them */
  @query archived?: boolean;
}

/** An Automation in the list; its get answers the definitions */
@example(automationSummaryExample)
model AutomationSummary {
  ...OmitProperties<AutomationResource, "live" | "draft" | "ended">;

  /** Whether it has a published version */
  hasLive: boolean;

  /** Whether it has unpublished changes */
  hasDraft: boolean;
}

const automationSummaryExample: AutomationSummary = #{
  id: "aut_01HZX9A1B2C3D4E5F6G7H8J9K0",
  name: "Welcome",
  topicId: null,
  publicName: "Welcome messages",
  activityState: AutomationActivityState.active,
  archivedAt: null,
  revision: 2,
  createdAt: "2026-03-14T09:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
  hasLive: true,
  hasDraft: false,
};

/** A page of the Workspace's Automations, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[automationSummaryExample], totalItems: 1, totalPages: 1 })
model AutomationPage is NumberedPage<AutomationSummary>;

/**
 * An automation is archived, never deleted (ADR 0100): it has no delete. An archived automation is
 * read-only until it is unarchived: an edit, publish, revert or deactivate of it is a 409.
 */
@tag("Automations")
interface Automations
  extends ExternalCrudArchivableConditional<
      AutomationResource,
      "an Automation",
      "Automations",
      CreateAutomationInput,
      UpdateAutomationInput,
      ApiTokenScope.automationsRead,
      ApiTokenScope.automationsWrite,
      AutomationsListFilter,
      AutomationPage
    > {
  /** Publish an automation, conditional on `If-Match` (`428` without it, `412` when the automation has moved): the draft becomes live and the automation active, enrolling contacts; with no draft, the live version is resumed. 409 with neither, and 409 when any send step of the version going live sends through an integration that cannot send (disabled, archived, of another channel, or no default for the step's channel): only publishing is refused. So is a WhatsApp step whose template Meta does not offer as written. 409 for an archived automation too, and 409 postal_address_required when the version has an email send step and the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156), and 409 consent_statement_required when the version has an email send step and `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). 409 unverified_from when a send step sends from a From on no verified sending domain (ADR 0233): the From being the integration's, which the detail names; a step through a test inbox is never refused. Needs the automations:publish scope. */
  @summary("Publish an Automation")
  @action("publish")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsPublish])
  @effect(Effect.send)
  publish(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<AutomationResource>,
    ...IfMatch,
  ): ETagged<AutomationResource> | ApiProblem;

  /** Drop the draft, conditional on `If-Match`: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope. */
  @summary("Revert an Automation to its live version")
  @action("revert")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsWrite])
  @effect(Effect.change)
  revert(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<AutomationResource>,
    ...IfMatch,
  ): ETagged<AutomationResource> | ApiProblem;

  /** Read what publishing the automation would approve (ADR 0132): every author of a change to its draft since it was last published, every host its messages reach and the host of every HTTP step URL the draft adds, and the revision that was read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with the same problem and field (ADR 0203). Not send-class: over MCP no mcp:send. Needs the automations:read scope. */
  @summary("Review an Automation before it is published")
  @action("review")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsRead])
  review(...ResourceParameters<AutomationResource>):
    | RateLimited<AutomationDraftReview>
    | ApiProblem;

  /** Read the report: the engagement of the automation's emails over its whole history, the orders
   * and revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,
   * goal_reached, exited and failed enrollments, their average duration and the revenue credited),
   * each with the period just before it, and each Split of a version (the live one by default) with
   * its paths compared with the first on the goal rate (ADR 0192) and, beside it, on every Result of
   * the Workspace's list (ADR 0404). Needs the automations:read scope. */
  @summary("Read an Automation's report")
  @action("report")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsRead])
  report(
    ...ResourceParameters<AutomationResource>,

    /** The first Report day of the results, a date in the Workspace time zone. Without it, the 30 days that end on `to`. */
    @query from?: plainDate,

    /** The last Report day of the results, included, at most 366 days from `from`. Not after today, and today without it. */
    @query to?: plainDate,

    /** The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version */
    @query version?: int32,
  ): RateLimited<AutomationReport> | ApiProblem;

  /** Deactivate an automation (ADR 0212): it enrolls nobody new and every active enrollment ends now, `exited`, so no waiting step of theirs sends; a message already claimed goes out. The answer carries `ended`, the enrollments it ended. Takes no body. Not send-class: it only narrows reach, so it needs automations:write. 409 when it is archived. */
  @summary("Deactivate an Automation")
  @action("deactivate")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.automationsWrite])
  @effect(Effect.change)
  deactivate(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<AutomationResource>,
  ): ETagged<AutomationResource> | ApiProblem;
}

// A calculation or a request on a noun with no id: there is nothing to `@key`. The routes of its operations extend it.
@route("/http-step-previews")
@tag("Automations")
namespace HttpStepPreviews {
  /** Render an HTTP step's body for a Contact and validate it, calling nothing */
  @summary("Preview an HTTP step's body")
  @post
  @requiresScopes(#[ApiTokenScope.automationsWrite, ApiTokenScope.contactsRead])
  @effect(Effect.read)
  op create(@body body: DryRunHttpStepInput):
    | RateLimited<DryRunHttpStepResult>
    | ApiProblem;
}

@@doc(
  Automations.archive,
  "Archive an automation: it leaves the list, enrolls nobody (an active one is deactivated) and keeps its enrollments. It can be unarchived, inactive. Refused with 409 while it has active enrollments or an active rule enrolls contacts in it (`usedBy` names them)."
);

@@doc(
  Automations.unarchive,
  "Unarchive an archived automation: it is back in the list, inactive, and only publish makes it enroll again"
);

@@doc(
  Automations.update,
  "Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope."
);

/** An Automation as the API shows it */
const automationExample: AutomationResource = #{
  id: "aut_01HZX9A1B2C3D4E5F6G7H8J9K0",
  name: "Welcome",
  topicId: null,
  publicName: "Welcome messages",
  activityState: AutomationActivityState.active,
  live: automationVersionExample,
  draft: null,
  archivedAt: null,
  revision: 2,
  createdAt: "2026-03-14T09:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

@tag("Automations")
namespace AutomationPathPreviews {
  /** Preview one Contact's path through a draft or live Automation without running it. */
  @summary("Preview a Contact's path through an Automation")
  @post
  @requiresScopes(#[ApiTokenScope.automationsRead, ApiTokenScope.contactsRead])
  @effect(Effect.read)
  @mcp(#{ name: "automations_path_preview" })
  @action("path-preview")
  @autoRoute
  op preview(
    ...ResourceParameters<AutomationResource>,
    @body input: PathPreviewInput,
  ): RateLimited<PathPreviewResult> | ApiProblem;
}

@@doc(
  Automations.list,
  "List Automations, a page at a time, each without its versions, which the get answers"
);

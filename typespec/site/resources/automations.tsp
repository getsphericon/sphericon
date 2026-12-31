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

  /** The current period by step, oldest first, a step with nothing at zero */
  series: AutomationResultsPoint[];
}

const automationResultsExample = #{
  current: automationPeriodResultsExample,
  previous: automationPeriodResultsExample,
  series: #[],
};

/** The action offered for the saved definition, or why no action is offered. */
enum SitePublicationDecision {
  publish,
  resume,
  nothingToPublish,
  archived,
  discarded,
}

/** Request body for updating a automation from the frontend: the /api body without its `revision`, which a frontend write never names (ADR 0205) */
@takesTheRead(SiteAutomationResource)
model SiteUpdateAutomationInput {
  ...OmitProperties<UpdateAutomationInput, "revision">;
}

/** How many Contacts go through an automation, for a row of the list (ADR 0209) */
model AutomationEnrollmentCounts {
  /** Enrollments active now */
  inProgress: int32;

  /** Enrollments that began in the last 7 days */
  entered: int32;

  /** Enrollments that ended `failed` in the last 7 days, as Needs attention reports them; 0 for an archived automation (ADR 0099) */
  failed: int32;
}

/** The review and its publication decision, read at the same revision. */
model SiteAutomationDraftReview {
  ...AutomationDraftReview;
  publicationDecision: SitePublicationDecision;
}

/** A send step held for its WhatsApp template: it alone waits, and the rest of the automation goes on */
model AutomationStepTemplateHold {
  /** The step's id in the live version */
  stepId: StepId;

  /** What it waits for */
  standing: TemplateHoldStanding;
}

/** Automation resource used by the site UI */
@resource("automations")
@segment("automations")
@parentResource(SiteWorkspaceResource)
model SiteAutomationResource {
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

  /** The publication action available for this saved version. */
  publicationDecision: SitePublicationDecision;

  /** What it does now: the version new enrollments begin on; null until first published */
  live: AutomationVersion | null;

  /** Unpublished changes, the one version above live; null when there are none */
  draft: AutomationVersion | null;

  /** When the automation was archived; null while it is kept */
  archivedAt: Timestamp | null;

  /**
   * Warnings of the lint over each email step of the draft, else the live version (ADR 0040): the
   * steps that have any, in no particular order. Set on the single read and on the response of a
   * save; they never block a save or Publish
   */
  warnings?: AutomationStepWarnings[];

  /** The Enrollment counts over the last 7 days (ADR 0209). Counted on the list only; null on any other answer and for an automation without a live version */
  counts: AutomationEnrollmentCounts | null;

  /**
   * Why a send of this automation would be held now (ADR 0209), as Needs attention lists it: set on
   * the list for an active, kept automation whose first held send step would be held for a reason of
   * its own source; null on any other answer and for any other automation
   */
  holdReason: HoldReason | null;

  /** What the step behind a `template_unavailable` `holdReason` waits for, set where `holdReason` is; null otherwise */
  templateHold: TemplateHoldStanding | null;

  /** The send steps of the live version of an active automation held for their WhatsApp templates (ADR 0079), answered where the automation is read or saved for its editor; absent when none is held and on the list */
  templateHolds?: AutomationStepTemplateHold[];

  /** The revision of the state this answer shows (ADR 0119): Publish names it; an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;

  /** The enrollments Deactivate ended: those active when it landed, now `exited` (ADR 0212). Answered by Deactivate only. */
  ended?: int32;
}

/** The lint warnings of one email step of an automation (ADR 0040) */
model AutomationStepWarnings {
  /** The email step they are about */
  stepId: StepId;

  /** Its warnings, never empty */
  warnings: LintFinding[];
}

/** The state an automation is in, as the list shows it: draft until it is first published, then
 * active or inactive */
enum SiteAutomationState {
  draft,
  active,
  inactive,
}

/** What the automation list is ordered by */
enum SiteAutomationsSort {
  name,
  createdAt,
  updatedAt,
}

/** Filter and order of the automation list */
model SiteAutomationsListFilter {
  /** true lists the archived automations instead of the kept ones; the default hides them */
  @query archived?: boolean;

  /** Keeps the automations whose name contains this text, ignoring case */
  @query search?: string;

  /** Keeps the automations in one of these states; every state when absent */
  @query(#{ explode: true }) state?: SiteAutomationState[];

  /** true keeps the automations whose live version has an email step, in any of its paths */
  @query sendsEmail?: boolean;

  /** What the list is ordered by; the default is the id, ascending (ADR 0342) */
  @query sort?: SiteAutomationsSort;

  /** The direction of the order; the default is asc by id or by name, desc, the newest first, by a time */
  @query direction?: SortDirection;
}

/** The Conditions of a Branch being edited, whose need of an unknown path is asked */
model BranchUnknownPathInput {
  /** The Conditions of the Branch's listed paths, in order: one to nine, as a Branch lists */
  @minItems(1)
  @maxItems(9)
  conditions: BranchConditionInput[];
}

/** Whether a Branch needs its unknown path (ADR 0124) */
model BranchUnknownPathResult {
  /**
   * True when one of its Conditions can be unknown for a Contact (it counts an open or a click,
   * ADR 0123, or tests the Enrollment's own message, ADR 0122): Publish then refuses the Branch
   * without an unknown path, and with one when false
   */
  needed: boolean;
}

/**
 * An automation is archived, never deleted (ADR 0100): it has no delete. An archived automation is
 * read-only until it is unarchived: an edit, publish, revert or deactivate of it is a 409.
 */
@tag("Site Automations")
interface SiteAutomations
  extends WorkspaceCrudArchivable<
      SiteAutomationResource,
      CreateAutomationInput,
      SiteUpdateAutomationInput,
      #[],
      #[],
      SiteAutomationsListFilter
    > {
  /**
   * Publish an automation: the draft becomes live and the automation active, enrolling contacts;
   * with no draft, the live version is resumed. 409 with neither, and 409 when any send step of
   * the version going live sends through an integration that cannot send (disabled, archived, of
   * another channel, or no default for the step's channel): a draft may name such an integration,
   * only publishing it is refused. 409 for an archived automation too, and 409 postal_address_required
   * when the version has an email send step and the Workspace has no postal address (ADR 0156), and
   * 409 consent_statement_required when a Workspace of a `saas` Instance has no Consent statement
   * (ADR 0268), and
   * 409 unverified_from when a send step sends from a From on no verified sending domain (ADR 0233):
   * a step has none of its own, so it is its integration's, and the detail names the integration
   * and the From. A step through a test inbox is never refused; a publish that changes nothing is
   * not checked again. So is a WhatsApp step whose template Meta does not offer as written.
   */
  @action("publish")
  @autoRoute
  @requiresPermissions(#[])
  publish(
    ...ResourceParameters<SiteAutomationResource>,
    @body body: RevisionInput,
  ): SiteAutomationResource | SiteErrorResponse;

  /** Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. */
  @action("revert")
  @autoRoute
  @requiresPermissions(#[])
  revert(...ResourceParameters<SiteAutomationResource>):
    | SiteAutomationResource
    | SiteErrorResponse;

  /**
   * What publishing the automation would approve (ADR 0132): every author of a change to its draft
   * since it was last published, every host its messages reach and the host of every HTTP step URL
   * the draft adds, and the revision that was read on. Publish does not need it read, but it is
   * refused as Publish would refuse the draft, with the same problem and field (ADR 0203).
   */
  @action("review")
  @get
  @autoRoute
  @requiresPermissions(#[])
  review(...ResourceParameters<SiteAutomationResource>):
    | SiteAutomationDraftReview
    | SiteErrorResponse;

  /** Deactivate an automation (ADR 0212): it enrolls nobody new and every active enrollment ends now, `exited`, so no waiting step of theirs sends; a message already claimed goes out. The answer carries `ended`, the enrollments it ended. Takes no body. 409 when it is archived. */
  @action("deactivate")
  @autoRoute
  @requiresPermissions(#[])
  deactivate(...ResourceParameters<SiteAutomationResource>):
    | SiteAutomationResource
    | SiteErrorResponse;

  /**
   * Whether a Branch with these Conditions needs an unknown path, as Publish decides it: the editor
   * asks it of the version being edited
   */
  @effect("read")
  @action("unknown-path-checks")
  @autoRoute
  @post
  @requiresPermissions(#[])
  createUnknownPathCheck(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: BranchUnknownPathInput,
  ): BranchUnknownPathResult | SiteErrorResponse;

  /** Render an HTTP step's body for a Contact and validate it, calling nothing */
  @effect("read")
  @action("http-step-previews")
  @autoRoute
  @post
  @requiresPermissions(#[])
  createHttpStepPreview(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: DryRunHttpStepInput,
  ): DryRunHttpStepResult | SiteErrorResponse;
}

@tag("Site Automations")
namespace SiteAutomationReports {
  /**
   * The opens and clicks of an automation's messages, with a count per clicked link, and its
   * results over a period. The engagement figures are the automation's whole history: opens come
   * from the `email.opened` Events and clicks from the click Events of every Channel
   * (`message.clicked`).
   * The results are read from its enrollments for the chosen period and the one before it.
   */
  @get
  @requiresPermissions(#[])
  @action("report")
  @autoRoute
  op get(
    ...ResourceParameters<SiteAutomationResource>,

    /** The period the results are read over (defaults to 30d) */
    @query
    range?: SiteAnalyticsRange = SiteAnalyticsRange.`30d`,

    ...SiteReportDates,

    /** The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version */
    @query
    version?: int32,
  ): AutomationReport | SiteErrorResponse;
}

@@doc(
  SiteAutomations.archive,
  """
    Archive an automation: it leaves the list, enrolls nobody (an active one is deactivated) and
    keeps its enrollments. It can be unarchived, inactive. Refused with 409 while it has active
    enrollments or an active rule enrolls contacts in it (`usedBy` names them).
    """
);

@@doc(
  SiteAutomations.unarchive,
  "Unarchive an archived automation: it is back in the list, inactive, and only publish makes it enroll again"
);

@@doc(
  SiteAutomations.update,
  "Update an automation: its name, and its definition written to the draft. 409 when the automation is archived."
);

@tag("Site Automations")
namespace SiteAutomationPathPreviews {
  /** Preview one Contact's path through a draft or live Automation without running it. */
  @post
  @requiresPermissions(#[])
  @effect("read")
  @action("path-preview")
  @autoRoute
  op preview(
    ...ResourceParameters<SiteAutomationResource>,
    @body input: PathPreviewInput,
  ): PathPreviewResult | SiteErrorResponse;
}

/** An Automation offered as an enrollment target. */
model EnrollmentTarget {
  id: EntityId;
  name: Name;
}

/** Why a saved target cannot be newly selected. */
enum EnrollmentTargetUnavailableReason {
  self,
  archived,
  dateTrigger,
}

/** A saved target of the Workspace, including one that is no longer offered. */
model SavedEnrollmentTarget {
  ...EnrollmentTarget;
  unavailableReason: EnrollmentTargetUnavailableReason | null;
}

// Targets are suggestions computed for the editor and read back by `{targetId}`: no stored resource model. The routes of its operations extend it.
@route("/workspaces/{workspaceId}/automations/enrollment-targets")
@tag("Site Automations")
namespace SiteAutomationEnrollmentTargets {
  /** Search Automations that can be selected as an enrollment target, ordered by name and ID. */
  @list
  @get
  @requiresPermissions(#[])
  op list(
    @path workspaceId: EntityId,
    ...PageQuery,
    @query sourceAutomationId?: EntityId,
    @query search?: string,
  ): Page<EnrollmentTarget> | SiteErrorResponse;

  /** Read a saved target independently of suggestions, with its current availability. */
  @get
  @route("{targetId}")
  @requiresPermissions(#[])
  op get(
    @path workspaceId: EntityId,
    @path targetId: EntityId,
    @query sourceAutomationId?: EntityId,
  ): SavedEnrollmentTarget | SiteErrorResponse;
}

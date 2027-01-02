import "../transport/onsite-form-display.tsp";

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Who can see the On-site form. */
enum SiteOnsiteFormAudience {
  everyone,
  anonymous,
  known,
  inSegment,
  notInSegment,
}

/** The material and local rules a draft will use when published. */
model SiteOnsiteFormDefinition is OnsiteFormDefinition<
  SiteOnsiteFormURLRule,
  FormEntryCampaign,
  FormScheduleInput
>;

model OnsiteFormDefinition<URLRule, EntryCampaign, Schedule> {
  /** The ordered capture and success blocks and copied theme in Puck Data. */
  content: unknown;

  /** Condition (AND): whom the form shows to; the server decides it. */
  audience: SiteOnsiteFormAudience;

  /** The Segment selected for a membership or exclusion audience. A published version reads the
   * Segment's version it pinned at Publish, not its latest. */
  segmentId?: EntityId;

  ...FormDisplayRulesOf<URLRule, EntryCampaign>;

  /** Condition (AND): start and end of display. ISO dates or times without an offset use the Workspace zone. */
  schedule?: Schedule;
}

model FormScheduleInput {
  startsAt: string;
  endsAt: string;
}

/** A write replaces the draft of an On-site form. */
@takesTheRead(SiteOnsiteFormResource)
model SiteOnsiteFormInput {
  name: Name;
  definition: SiteOnsiteFormDefinition;
}

/** Create an inactive On-site form. Omitting format creates a popup. */
@takesTheRead(SiteOnsiteFormResource)
model SiteOnsiteFormCreateInput {
  name: Name;
  definition: SiteOnsiteFormDefinition;
  format?: SiteOnsiteFormFormat;
}

/** An On-site form and the revision a Publish approves. */
@resource("onsite-forms")
@segment("onsite-forms")
@parentResource(SiteWorkspaceResource)
model SiteOnsiteFormResource {
  @key("onsiteFormId")
  id: EntityId;

  name: string;
  format: SiteOnsiteFormFormat;
  revision: Revision;
}

/** Whether an On-site form can be displayed. */
enum SiteOnsiteFormActivityState {
  active,
  inactive,
}

/** What an On-site form's content does, read from its blocks. */
enum SiteOnsiteFormPurpose {
  /** It holds an answer control: a field, a checkbox or a submit button. */
  capture,

  /** It only shows a notice. */
  notice,
}

/** What the On-site form list is ordered by. */
enum SiteOnsiteFormsSort {
  /** The On-site priority of the version the list reads. */
  priority,
}

/** Filter and order of the On-site form list. */
model SiteOnsiteFormsListFilter {
  /** Keeps the forms with one of these purposes; every form when absent. */
  @query(#{ explode: true }) purpose?: SiteOnsiteFormPurpose[];

  /** What the list is ordered by; the default is the id, the newest first. */
  @query sort?: SiteOnsiteFormsSort;

  /** The direction of the order by priority; the default is desc, the high ones first. */
  @query direction?: SortDirection;
}

/** Publication state without the versioned definitions. */
model SiteOnsiteFormStatus {
  ...SiteOnsiteFormResource;
  activityState: SiteOnsiteFormActivityState;

  /** When the form was archived, or null while kept. */
  archivedAt: Timestamp | null;

  /** The published version number, or null before the first publication. */
  liveVersion: int32 | null;

  /** The unpublished version number, or null when there are no draft changes. */
  draftVersion: int32 | null;

  /** What the live version does, or the draft of a form never published. */
  purpose: SiteOnsiteFormPurpose;
}

model SiteOnsiteFormReadURLRule is SiteOnsiteFormURLRule;
model SiteOnsiteFormReadEntryCampaign is FormEntryCampaign;
model SiteOnsiteFormReadSchedule is FormScheduleInput;
model SiteOnsiteFormEditableDefinition is OnsiteFormDefinition<
  SiteOnsiteFormReadURLRule,
  SiteOnsiteFormReadEntryCampaign,
  SiteOnsiteFormReadSchedule
> {
  /** The version of the selected Segment this published version pinned at Publish, which the
   * audience reads (ADR 0316). Null in a draft, which pins when it is published, and when the
   * audience names no Segment. A write never takes it. */
  segmentVersion: VersionNumber | null;
}

/** The Segment version a published On-site form's audience pinned (ADR 0316) */
model SiteOnsiteFormLiveSegment {
  /** The id of the segment the live version's audience selects */
  segmentId: EntityId;

  /** The number of the segment version the live version pinned at Publish */
  segmentVersion: VersionNumber;
}

/** Publication status and the draft definition, or the live definition when no draft exists. */
model SiteOnsiteFormDetail {
  ...SiteOnsiteFormStatus;
  definition?: SiteOnsiteFormEditableDefinition;

  /** The segment version the live version pinned, which the draft's own `segmentVersion` (null until it is published) hides; null while nothing is published or its audience selects no segment */
  liveSegment: SiteOnsiteFormLiveSegment | null;
}

/** What follows a submit of an On-site form that asks for an email (ADR 0428). */
model SiteOnsiteFormAfterSubmit {
  /** Whether the Workspace sends marketing email only to a Verified address, so that a submit asks for the
   * confirmation email. It is the switch, not the outcome of one submit: an address that opted out of
   * everything is asked with the switch off too, and a Suppression or a limit can hold the email back
   * with it on. */
  confirmationEmail: boolean;

  /** Whether the success step holds a "check your inbox" block, which shows only while that
   * switch is on, whatever one submit sends. */
  checkInbox: boolean;
}

/** What Publish would approve for the saved form. */
model SiteOnsiteFormReview {
  /** The revision the publisher must name when approving this review. */
  revision: Revision;

  /** The draft's unapproved authors, earliest first. */
  authors: Author[];

  /** Hosts reached by the version under review, with unfamiliar hosts marked new. */
  hosts: ReviewHost[];

  /** What follows a submit now, or null when the version asks for no email. */
  afterSubmit: SiteOnsiteFormAfterSubmit | null;
}

model SiteOnsiteFormListItem {
  ...SiteOnsiteFormStatus;

  /** The On-site priority of the live version, or of the draft of a form never published. */
  priority: SiteOnsiteFormPriority;

  /** Recorded views over the last 30 Report days. */
  views: int64;

  /** Period submits divided by period views, or null when there are no recorded views. */
  submitRate: float64 | null;

  /** New Contacts created by this form over the last 30 Report days. */
  newContacts: int64;
}

model OnsiteFormFigures {
  views: int64;
  closes: int64;

  /** Clicks on URL buttons, across capture and success. */
  clicks: int64;

  /** Submits divided by recorded views, or null when there are no recorded views. */
  submitRate: float64 | null;

  submits: int64;
  newContacts: int64;

  /** New double opt-in Confirmations from this form, counted on the day the form was filled. */
  emailConfirmations: int64;

  /**
   * Form submits a bot check caught, each answered as accepted and recorded nowhere else. They are
   * not submits and take no part in the submit rate.
   */
  spam: int64;
}

model OnsiteFormReportDay {
  ...OnsiteFormFigures;

  /** The Report day, YYYY-MM-DD in the Workspace time zone. */
  day: string;

  capturedRevenue: MoneyAmount;
}

enum OnsiteFormReportDevice {
  desktop,
  mobile,
  `unknown`,
}

model OnsiteFormDeviceFigures {
  device: OnsiteFormReportDevice;
  figures: OnsiteFormFigures;
  capturedRevenue: MoneyAmount;
}

model OnsiteFormReport {
  totals: OnsiteFormFigures;

  /** Published version numbers, newest first, even when filtering by version. */
  versions: int32[];

  byDevice: OnsiteFormDeviceFigures[];
  reportingCurrency: CurrencyCode | null;

  /** Net revenue of Orders within the Attribution window of the last submit before each Order. */
  capturedRevenue: MoneyAmount;

  /** The last 30 Report days for the selected versions across all devices, oldest first. */
  daily: OnsiteFormReportDay[];
}

@tag("Site On-site forms")
namespace SiteOnsiteFormReports {
  @get
  @requiresPermissions(#[])
  @action("report")
  @autoRoute
  op get(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @query version?: int32,
  ): OnsiteFormReport | SiteErrorResponse;
}

@tag("Site On-site forms")
interface SiteOnsiteForms {
  /** List a Workspace's kept or archived On-site forms. */
  @listsResource(SiteOnsiteFormResource)
  @autoRoute
  @list
  @get
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SiteOnsiteFormResource>,
    ...PageQuery,
    ...ArchivedFilter,
    ...SiteListSearch,
    ...SiteOnsiteFormsListFilter,
  ): Page<SiteOnsiteFormListItem> | SiteErrorResponse;

  /** Read the form's activity and editable definition, including for archived forms. */
  @readsResource(SiteOnsiteFormResource)
  @autoRoute
  @get
  @requiresPermissions(#[])
  get(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormDetail
    | SiteErrorResponse;

  /** Create an inactive form with a draft. */
  @createsResource(SiteOnsiteFormResource)
  @autoRoute
  @post
  @requiresPermissions(#[])
  create(
    ...ResourceCollectionParameters<SiteOnsiteFormResource>,
    @body body: SiteOnsiteFormCreateInput,
  ): SiteOnsiteFormResource | SiteErrorResponse;

  /** Save the next draft. */
  @autoRoute
  @put
  @requiresPermissions(#[])
  update(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @body body: SiteOnsiteFormInput,
  ): SiteOnsiteFormDetail | SiteErrorResponse;

  /** Issue a temporary preview of the saved revision. */
  @action("preview")
  @autoRoute
  @requiresPermissions(#[])
  preview(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @body body: RevisionInput,
  ): SiteOnsiteFormPreview | SiteErrorResponse;

  /** Make the approved definition live. While marketing email goes only to a Verified address, a form
   * that asks for an email is refused with 409 `confirmation_email_required` until the confirmation
   * email is set up on a Sending domain that is verified now (ADR 0428). */
  @action("publish")
  @autoRoute
  @requiresPermissions(#[Permission.onsiteFormsPublish])
  publish(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @body body: RevisionInput,
  ): SiteOnsiteFormResource | SiteErrorResponse;

  /** Review a saved draft or the live version that would be reactivated. It is refused as its Publish
   * would be. */
  @action("review")
  @get
  @autoRoute
  @requiresPermissions(#[])
  review(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormReview
    | SiteErrorResponse;

  /** Drop the named draft and its approvals while keeping the live version. */
  @action("revert")
  @autoRoute
  @requiresPermissions(#[])
  revert(
    ...ResourceParameters<SiteOnsiteFormResource>,
    @body body: RevisionInput,
  ): SiteOnsiteFormResource | SiteErrorResponse;

  /** Stop showing the form. Visitors have one hour to finish the version already on screen. */
  @action("deactivate")
  @autoRoute
  @requiresPermissions(#[])
  deactivate(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormResource
    | SiteErrorResponse;

  /** Archive the form and stop accepting submissions from all versions immediately. */
  @action("archive")
  @autoRoute
  @requiresPermissions(#[])
  archive(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormResource
    | SiteErrorResponse;

  /** Restore the form as inactive. Previously closed versions remain closed. */
  @action("unarchive")
  @autoRoute
  @requiresPermissions(#[])
  unarchive(...ResourceParameters<SiteOnsiteFormResource>):
    | SiteOnsiteFormResource
    | SiteErrorResponse;
}

/** A temporary reference to a saved On-site form draft. */
model SiteOnsiteFormPreview {
  @secret
  token: string;
}

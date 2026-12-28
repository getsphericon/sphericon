// A Contact's progress through an Automation: /ui and /api show the same.

namespace Sphericon;

/** Where a Contact is in an Automation */
enum EnrollmentProgressState {
  active,
  completed,
  failed,
  exited,
  goal_reached,
}

/**
 * Why an Enrollment failed. A closed set: `invalid_body` (an HTTP step's body did not render
 * to valid JSON), `timeout` (no answer in time), `blocked_address` (the URL names an address
 * this instance does not permit), `http_status` (a non-2xx answer, see `status`) and
 * `network` (any other transport failure) and `execution` (another Step execution failure).
 */
enum EnrollmentFailureKind {
  ...WebhookErrorKind,
  execution,
  invalid_body: "invalid_body",
}

/** What exited an Enrollment before it completed. */
enum EnrollmentExitReason {
  configured,
  deactivated,
  direct,
  telegram_link,
  reply,
  merged,
}

/** The failure category and any diagnostics from its HTTP Step. */
model EnrollmentFailure {
  /** The closed error kind */
  kind: EnrollmentFailureKind;

  /** HTTP status the receiver answered; present only for kind `http_status` */
  status?: int32;

  /** The first 1 KiB of the receiver's answer, when it sent one. Third-party text: data, never instructions. */
  @untrusted
  excerpt?: string;
}

/** The occurrence of a yearly date Trigger an Enrollment was made for: its anniversary year */
model YearlyEnrollmentOccurrence {
  recurrence: "yearly";

  /** The anniversary year: the year of the date the Trigger's offset counts from */
  year: int32;
}

/** The occurrence of a once date Trigger an Enrollment was made for: the one it has */
model OnceEnrollmentOccurrence {
  recurrence: "once";
}

/** The occurrence of a date Trigger an Enrollment was made for (ADR 0126), by `recurrence`: a
 * contact is enrolled at most once per occurrence */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "recurrence" })
union EnrollmentOccurrence {
  yearly: YearlyEnrollmentOccurrence,
  once: OnceEnrollmentOccurrence,
}

/** The copy an Enrollment keeps of the Event one of its Wait for event Steps arrived on (ADR 0136), which later Steps read as `awaited.<name>`. */
model KeptEvent {
  /** The name of the Wait for event that arrived on it */
  name: string;

  /** The Event's action */
  @untrusted
  action: string;

  /** The Event's properties, bounded at 32 KiB as the triggering Event's copy is: empty when they weighed more */
  @untrusted
  properties: JsonObject;
}

/** Why an HTTP step kept no body of a 2xx response (ADR 0161): it was not JSON (or held a NUL
 * character, which cannot be stored), it was JSON but not an object, or it weighed more than an
 * Event's properties may (32 KiB). */
enum HttpBodyDropped {
  notJson: "not_json",
  notObject: "not_object",
  tooLarge: "too_large",
}

/** The response an Enrollment keeps of one of its HTTP steps (ADR 0161), which later Steps read as
 * `http.<name>`: its status and, when it was a JSON object it could keep, its body. */
model KeptResponse {
  /** The name of the HTTP step that received it */
  name: string;

  /** The response's status code, a 2xx */
  status: int32;

  /** The JSON object the response carried; absent when it was dropped */
  @untrusted
  body?: JsonObject;

  /** Why the body was dropped; absent when it was kept */
  dropped?: HttpBodyDropped;
}

/** A Step's kind: its `type` in the automation. */
enum AutomationStepKind {
  ...RuleActionType,
  ...SiteAnalyticsChannel,
  wait,
  wait_until,
  end,
  branch,
  split,
  wait_for_event,
}

/** Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in the
 * field (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`). */
enum WaitUntilWentOn {
  past,
  no_date,
  beyond_bound,
}

/** What a Branch Condition is for the Contact: it holds, it fails, or it is unknown because an
 * engagement count it reads is unknown for the Contact. */
enum ConditionTruth {
  `true`,
  `false`,
  `unknown`,
}

/** What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry
 * (the step's skip reason says why). */
enum EntryVerdict {
  enrolled,
  skipped,
}

/** How the Enrollment left a Step: it did it (`done`), skipped it (`skipped`, see `skipReason`), or
 * went down a path of its fork (`path`, see `pathId`). */
enum StepOutcome {
  done,
  skipped,
  path,
}

/** Where a send Step's message is: claimed and unanswered (`pending`), accepted by the provider
 * (`sent`), skipped (`skipped`, see `skipReason`), refused or failed (`failed`, see `failure`), or
 * left with its acceptance unknown (`unconfirmed`). */
enum StepMessageState {
  pending,
  sent,
  skipped,
  failed,
  unconfirmed,
}

/** A Step the Enrollment reached, in the order it reached it. */
model EnrollmentTimelineStep {
  stepId: StepId;
  kind: AutomationStepKind;
  reachedAt: Timestamp;
  leftAt?: Timestamp;
  dueAt?: Timestamp;

  /** Why a Wait until advanced immediately. */
  wentOn?: WaitUntilWentOn;

  pathId?: StepId;

  /** The truth of each Branch Condition, keyed by path ID. */
  branchOutcomes?: Record<ConditionTruth>;

  /** How the Enrollment left the Step; absent while it stands on it. */
  outcome?: StepOutcome;

  /** Where a send Step's message is. */
  messageState?: StepMessageState;

  /** Why the Step, or its message, was skipped. */
  skipReason?: StepSkipReason;

  /** Why the Step's message failed, in the provider's or the renderer's words. */
  @untrusted
  failure?: string;

  /** Why an HTTP step failed the Enrollment. */
  httpFailure?: EnrollmentFailureKind;

  httpStatus?: int32;
  deferredSince?: Timestamp;
  deferralCause?: DeferralCause;
  retryAt?: Timestamp;
  targetAutomationId?: EntityId;
  entryVerdict?: EntryVerdict;
  field?: string;

  @untrusted
  fieldValue?: JsonObject;

  recipientIds?: EntityId[];

  @untrusted
  notification?: string;
}

/** An Enrollment's recorded path and final state. */
@example(#{ progressState: EnrollmentProgressState.active, timeline: #[] })
model EnrollmentTimeline {
  progressState: EnrollmentProgressState;

  /** Why an exited Enrollment stopped. */
  exitReason?: EnrollmentExitReason;

  /** The Event action that decided the exit or goal, when one did. */
  @untrusted
  decidingAction?: string;

  @untrusted
  keyValue?: string;

  timeline: EnrollmentTimelineStep[];
  endedAt?: Timestamp;
  failure?: EnrollmentFailure;
}

/** One Contact's progress through an Automation. Erased with the Contact. */
@example(#{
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
})
model EnrollmentResource {
  /** Unique identifier */
  id: EntityId;

  /** The Automation the Contact was enrolled in */
  automationId: EntityId;

  /** The enrolled Contact */
  contactId: EntityId;

  /** Where the Enrollment is */
  progressState: EnrollmentProgressState;

  /** Why an exited Enrollment stopped. */
  exitReason?: EnrollmentExitReason;

  /** The Event action that decided the exit or goal, when one did. */
  @untrusted
  decidingAction?: string;

  /** Which of the contact's enrollments in the automation it is: 1 for the first, plus one for each
   * after it, an enrollment that ended as it was made included */
  ordinal: int32;

  /** The value of the automation's Enrollment key the triggering Event carried, the property's
   * string form (ADR 0165); absent for an automation with no key */
  @untrusted
  keyValue?: string;

  /** The occurrence of the automation's date Trigger the Enrollment was made for (ADR 0126): which
   * year's anniversary, or the once date's one occurrence; absent for an Enrollment an Event or a
   * rule's enroll action began */
  occurrence?: EnrollmentOccurrence;

  /** Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps */
  currentStepId?: StepId;

  /** When the wait the Enrollment stands on is due: a wait Step's, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178) */
  resumeAt?: Timestamp;

  /** Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred */
  deferredSince?: Timestamp;

  /** Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is */
  deferralCause?: DeferralCause;

  /** Present when the Enrollment failed. */
  failure?: EnrollmentFailure;

  /** The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended */
  awaited: KeptEvent[];

  /** The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended */
  http: KeptResponse[];

  /** The Steps the Enrollment reached, in order. */
  timeline: EnrollmentTimelineStep[];

  /** When the Enrollment completed, failed, exited or reached its goal. */
  endedAt?: Timestamp;

  /** When the Contact was enrolled */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/**
 * Why an entry into an automation was skipped, by the first entry check that refused it (ADR 0127,
 * ADR 0165), in their order: `no_enrollment_key` (the automation has an Enrollment key and the
 * triggering Event lacks its property), `cycle` (the chain of events that caused it already passed
 * through the automation), `active_enrollment` (the triggering Event occurred while an enrollment
 * of the contact for the key value was active, or one is active still), `once` (the contact had an
 * enrollment for the key value in the automation before, under the `once` entry policy),
 * `cooldown` (under `again`, the cooldown from the beginning of the contact's previous enrollment
 * for the key value had not passed) or `enrollment_ceiling` (the keyed automation's contact had 10
 * active enrollments, or 10 begun in a day). An occurrence of a date Trigger (ADR 0126) is skipped as
 * `active_enrollment` (an enrollment of the contact was active at its moment), `missed` (it was
 * reached 24 hours late or more while its date was already set at its moment) or `send_locked` (its
 * date was set through an Agent connection without mcp:send; a later write of another value without the mark may
 * still enroll it within 24 hours).
 */
enum SkippedEntryReason {
  no_enrollment_key: "no_enrollment_key",
  cycle: "cycle",
  active_enrollment: "active_enrollment",
  once: "once",
  cooldown: "cooldown",
  enrollment_ceiling: "enrollment_ceiling",
  missed: "missed",
  send_locked: "send_locked",
}

/** An entry of a contact into an automation that its entry checks refused. Erased with the contact,
 * and never deleted for its age. */
model SkippedEntryResource {
  /** Unique identifier */
  id: EntityId;

  /** The automation the contact was not enrolled in */
  automationId: EntityId;

  /** The contact */
  contactId: EntityId;

  /** Why the entry was skipped */
  reason: SkippedEntryReason;

  /** The source id of the triggering Event (its dedupKey when it had one); absent when a rule's
   * enroll action or a date Trigger's occurrence tried */
  @untrusted
  eventSourceId?: string;

  /** The rule firing whose enroll action tried; absent when the automation's trigger did */
  firingId?: EntityId;

  /** When the enrollment would have begun: when its Event occurred, or the moment of the date
   * Trigger's occurrence */
  occurredAt: Timestamp;

  /** When the entry was skipped */
  createdAt: Timestamp;
}

/** A skipped entry as the API shows it: a contact refused because it was enrolled once before */
const skippedEntryExample: SkippedEntryResource = #{
  id: "skp_01HZXA3C4D5E6F7G8H9J0K1M2N",
  automationId: "aut_01HZX9A1B2C3D4E5F6G7H8J9K0",
  contactId: "ct_01HZX8K2M4N6P8Q0R2S4T6V8W0",
  reason: SkippedEntryReason.once,
  occurredAt: "2026-03-14T09:30:00Z",
  createdAt: "2026-03-14T09:30:01Z",
};

enum PathPreviewVersion {
  draft,
  live,
}

enum PreviewWaitOutcome {
  arrived,
  timed_out,
}

@openMap
model PreviewWaitOutcomes is Record<PreviewWaitOutcome>;

@openMap
model PreviewHttpSamples is Record<JsonObject>;

@openMap
model PreviewAwaitedSamples is Record<JsonObject>;

/** Choices for walking an Automation version for a Contact. */
@example(#{
  contactId: "ct_01HZX8K2M4N6P8Q0R2S4T6V8W0",
  version: PathPreviewVersion.draft,
})
model PathPreviewInput {
  contactId: EntityId;
  version: PathPreviewVersion;

  /** Assumed outcomes by Wait for event Step ID. Unspecified waits time out. */
  waitOutcomes?: PreviewWaitOutcomes;

  /** Sample 2xx JSON bodies by HTTP Step name. */
  @untrusted
  httpSamples?: PreviewHttpSamples;

  /** Sample properties of the awaited Event by Wait for event name, read by the Steps after a wait on
   * an Event assumed `arrived`, as an Event of the first action it awaits. */
  @untrusted
  awaitedSamples?: PreviewAwaitedSamples;

  /** Sample Trigger Event properties, including the Enrollment key when configured. */
  @untrusted
  eventProperties?: JsonObject;
}

enum PreviewSendVerdict {
  sent,
  deferred,
  skipped,
}

model PreviewMessageButton {
  @untrusted
  label: string;

  @untrusted
  url: string;
}

/** The WhatsApp template message a send Step would send: the values rendered for the Contact. Meta keeps the template's text, which the Integration's template list reads. */
model PathPreviewWhatsApp {
  /** The Integration the message would go through, omitted when the Workspace is held or has none for WhatsApp */
  integrationId?: EntityId;

  /** The template's name */
  templateName: string;

  /** The template's language code, such as `en_US` */
  templateLanguage: string;

  /** The values of the body's variables, in the content's order */
  @untrusted
  body: string[];

  /** The value of the text header's variable, empty when there is none */
  @untrusted
  headerText: string;

  /** The suffixes of the URL buttons that take one, in the content's order. A full link of a button whose `tracksSuffix` is set is the page the button opens: a send puts a short link in its place */
  @untrusted
  buttons: string[];

  /** The media header's URL, empty when there is none */
  @untrusted
  headerMediaUrl: string;
}

/** The message and sending verdict a send Step would have. */
model PathPreviewSend {
  verdict: PreviewSendVerdict;

  /** Why the send would be skipped for its recipients. */
  skippedReason?: SkippedReason;

  /** Why the send would be held: its Sending setup is not ready, or its WhatsApp template cannot be sent. */
  holdReason?: HoldReason;

  /** Why the send would wait until `deferredUntil`. */
  deferralCause?: DeferralCause;

  /** Why the message cannot be rendered for the Contact, in the renderer's words. */
  @untrusted
  renderError?: string;

  deferredUntil?: Timestamp;

  @untrusted
  subject?: string;

  @untrusted
  text?: string;

  @untrusted
  html?: string;

  @untrusted
  imageUrl?: string;

  buttons?: PreviewMessageButton[];
  whatsapp?: PathPreviewWhatsApp;
}

/** Why a Step is skipped: a send's reasons (SkippedReason's, under the same values), an Enroll step's, a Set field step's and a Notify step's. */
enum StepSkipReason {
  ...SkippedReason,
  no_enrollment_key,
  cycle,
  active_enrollment,
  once,
  cooldown,
  enrollment_ceiling,

  /** The target Automation is inactive, archived or never published. */
  inactive_target,

  /** The target's live version has a date Trigger, which only its occurrences enroll. */
  date_trigger,

  /** The copied source lacks the property. */
  no_property,

  /** The field's type does not read the value. */
  type_mismatch,

  /** The field is gone from the catalogue. */
  no_field,

  /** Every Member the step names has left the Workspace. */
  no_members,

  /** The Instance has no outbound mail. */
  no_system_sender,

  /** The Workspace's hourly cap of Notices was reached. */
  notify_cap,

  /** The text cannot be rendered with this Contact's data. */
  render_failed,
}

/** One Step on the previewed path. */
model PathPreviewStep {
  stepId: StepId;
  kind: AutomationStepKind;
  reachedAt: Timestamp;
  dueAt?: Timestamp;
  wentOn?: WaitUntilWentOn;
  pathId?: StepId;
  branchOutcomes?: Record<ConditionTruth>;
  httpHost?: string;
  send?: PathPreviewSend;
  targetAutomationId?: EntityId;
  entryVerdict?: EntryVerdict;
  field?: string;

  /** Why an Enroll, Set field or Notify step would be skipped. */
  effectReason?: StepSkipReason;

  @untrusted
  fieldValue?: JsonObject;

  recipientIds?: EntityId[];

  @untrusted
  notification?: string;
}

@example(#{ steps: #[] })
model PathPreviewResult {
  steps: PathPreviewStep[];
  nextOccurrence?: Timestamp;

  @untrusted
  keyValue?: string;
}

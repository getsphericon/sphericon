// The Automation models /ui and /api show and take the same way: its steps, versions, write
// bodies, HTTP step dry run and report.

import "./engagement.tsp";
import "./open-figures.tsp";
import "./local-calendar.tsp";
import "./segments.tsp";
import "./rules.tsp";
import "./whatsapp-content.tsp";
import "./event-matchers.tsp";
import "./result-figures.tsp";

namespace Sphericon;

/** Whether an automation acts: active enrolls Contacts, inactive enrolls nobody. Which version is live is
 * the live and draft of the automation, not this state. */
enum AutomationActivityState {
  active,
  inactive,
}

/** One request header of an HTTP step. The value is a secret: it is never read back, and reads
 * blank. */
model AutomationHttpHeader {
  /** Header name. Content-Type, Content-Length, Host and the webhook-* headers are set by sphericon. */
  name: string;

  /** Header value: blank on a read */
  @secret
  value: string;
}

/** One request header of an HTTP step, as a request writes it */
model AutomationHttpHeaderInput {
  /** Header name. Content-Type, Content-Length, Host and the webhook-* headers are set by sphericon. */
  name: string;

  /** Header value. Omitted or blank, the header keeps the stored value of the header with this name. */
  @secret
  value?: string;
}

/** Closed error kind of an HTTP step's body */
enum AutomationHttpErrorKind {
  invalid_body,
}

/** Request body for rendering an HTTP step's body for a Contact */
@example(#{
  body: "{\"email\": \"{{ contact.email }}\"}",
  contactId: "ct_01HZX8K2M4N6P8Q0R2S4T6V8W0",
})
model DryRunHttpStepInput {
  /** The Liquid JSON body to render. No Enrollment stands behind a dry run, so `event` is empty */
  body: string;

  /** The Contact whose values fill the template */
  contactId: EntityId;
}

/** The body rendered for a Contact, or the kind of error that stopped it. Nothing is called. */
@example(#{ body: "{\"email\":\"ann@example.com\"}" })
model DryRunHttpStepResult {
  /** The rendered, valid JSON body. Absent when errorKind is set. */
  body?: string;

  /** Why the body could not be rendered */
  errorKind?: AutomationHttpErrorKind;

  /** Human-readable detail of the error */
  detail?: string;
}

/** The id of a Step or a path: a UUID, kept by every version of the automation. A client mints it
 * when it creates the Step or path and sends it back on every save; one sent without an id is given
 * one. Unique within a version, Steps and paths together. */
@format("uuid")
scalar StepId extends string;

/** A Step that sends an email through the Integration it names */
model EmailStep {
  /** The Step's id */
  id: StepId;

  type: "email";

  /** Email subject */
  @untrusted
  subject: string;

  /** The line an inbox shows after the subject; empty for none */
  @untrusted
  previewText: string;

  /** The message's style, copied from the Brand kit when the Step was written without one */
  style: MessageStyle;

  /** Email body as HTML, the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null. Binds the Contact's fields plus `event.action` and `event.properties`: the Event the Enrollment began on (the one a Rule fired on, when a Rule enrolled), copied when it began; empty when no Event began it */
  @untrusted
  body: string;

  /** The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written */
  @untrusted
  doc: EmailBlock[] | null;

  /** The Integration the Step sends through, of the email Channel; null is the Channel's default. Each send step names its own, so one automation may send through several (ADR 0081). */
  integrationId: EntityId | null;
}

/** A Step that sends an email, as a request writes it */
model EmailStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "email";

  /** Email subject */
  subject: string;

  /** The line an inbox shows after the subject; empty for none */
  previewText?: PreviewText;

  /** The message's style. A Step is written whole: one written without a style takes the Workspace's Brand kit's as it is at that save */
  style?: MessageStyleInput;

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document, style or preview text refuses the whole save, naming the Step and every reason. Null is as omitted: a Step with nothing written yet. */
  doc?: EmailBlock[] | null;

  /** The Integration the Step sends through, of the email Channel; null or omitted is the Channel's default */
  integrationId?: EntityId | null;
}

/** A Step that sends a Telegram message through the Integration it names */
model TelegramStep {
  /** The Step's id */
  id: StepId;

  type: "telegram";

  /** The message: Telegram's HTML subset (b, strong, i, em, u, ins, s, strike, del, a with an http(s) href, code, pre, tg-spoiler, blockquote) with Liquid merge tags, whose values are escaped. With an image, its caption. */
  @untrusted
  text: string;

  /** The label of an unsubscribe button under the message; empty for none */
  @untrusted
  unsubscribeButton: string;

  /** The https image sent with the message; empty for a text message */
  @untrusted
  imageUrl: string;

  /** The link buttons under the message, one per row, in order */
  buttons: TelegramButton[];

  /** Whether a link in the text unfolds a preview; no effect with an image */
  linkPreview: boolean;

  /** The Integration the Step sends through, of the Telegram Channel; null is the Channel's default */
  integrationId: EntityId | null;
}

/** A Step that sends a Telegram message, as a request writes it */
model TelegramStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "telegram";

  /** The message, as on a stored Telegram Step. Up to 4096 characters as written, or 1024 with an image (its caption): publishing a longer one is refused. */
  text: string;

  /** The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out; empty or omitted adds no button. */
  @maxLength(64)
  unsubscribeButton?: string;

  /** An https image sent with the message; the text becomes its caption. Omitted or empty for a text message. */
  imageUrl?: string;

  /** Up to 8 link buttons under the message, one per row, in order. */
  @maxItems(8)
  buttons?: TelegramButtonInput[];

  /** Whether a link in the text unfolds a preview. On when omitted; no effect with an image. */
  linkPreview?: boolean;

  /** The Integration the Step sends through, of the Telegram Channel; null or omitted is the Channel's default */
  integrationId?: EntityId | null;
}

/** A Step that sends an SMS through the Integration it names */
model SmsStep {
  /** The Step's id */
  id: StepId;

  type: "sms";

  /** The text: plain text with Liquid merge tags (the Contact's fields, `event.action` and `event.properties`, `unsubscribe_url`), whose values are written as they are. It is sent to the Contact's phone with nothing appended. */
  @untrusted
  text: string;

  /** Whether the links of the text go out as short tracked links, whose clicks record `message.clicked` (ADR 0083) */
  linkTracking: boolean;

  /** The Integration the Step sends through, of the SMS Channel; null is the Channel's default */
  integrationId: EntityId | null;
}

/** A Step that sends an SMS, as a request writes it */
model SmsStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "sms";

  /** The text, as on a stored SMS Step: each http(s) link a short tracked link on the Tracking domain unless `linkTracking` is false; the save refuses a text over the part limit, its links counted as short links. */
  text: string;

  /** Whether the links of the text go out as short tracked links (ADR 0083). On when omitted. */
  linkTracking?: boolean;

  /** The Integration the Step sends through, of the SMS Channel; null or omitted is the Channel's default */
  integrationId?: EntityId | null;
}

/** A Step that sends a WhatsApp message through the Integration it names */
model WhatsAppStep {
  /** The Step's id */
  id: StepId;

  type: "whatsapp";

  /** The template and its values; null while none is chosen. Besides the Contact's fields a value binds `event.action`, `event.properties` and `unsubscribe_url` */
  content: StoredWhatsAppContent | null;

  /** The Integration the Step sends through, of the WhatsApp Channel; null is the Channel's default */
  integrationId: EntityId | null;
}

/** A Step that sends a WhatsApp message, as a request writes it */
model WhatsAppStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "whatsapp";

  /** The template and its values, as on a stored WhatsApp Step; null or omitted while none is chosen. Publish refuses a template Meta does not offer as written: not chosen, gone, unapproved, not marketing, or with a variable unmapped or a button URL since changed. */
  content?: WhatsAppContent | null;

  /** The Integration the Step sends through, of the WhatsApp Channel; null or omitted is the Channel's default */
  integrationId?: EntityId | null;
}

/** A Step that waits before the next one */
model WaitStep {
  /** The Step's id */
  id: StepId;

  type: "wait";

  /** Delay before the next Step, in seconds */
  seconds: int32;
}

/** A Step that waits before the next one, as a request writes it */
model WaitStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "wait";

  /** Delay before the next Step, in seconds */
  @minValue(0)
  seconds: int32;
}

/** Wait until the next moment a local time comes, on chosen weekdays or on any day, in the
 * Contact's time zone, or the Workspace time zone when the Contact has no valid one (ADR 0126) */
model WaitUntilTimeOfDay {
  form: "time_of_day";

  /** The local time of day */
  localTime: LocalTime;

  /** The weekdays the local time counts on; empty is every day */
  weekdays: Weekday[];
}

/** Wait until the next moment a local time comes, as a request writes it */
model WaitUntilTimeOfDayInput {
  form: "time_of_day";

  /** The local time of day */
  localTime: LocalTime;

  /** The weekdays the local time counts on, each at most once; omitted or empty is every day */
  weekdays?: Weekday[];
}

/** Wait until the next occurrence of a date the Contact holds (ADR 0126), at or after the moment
 * the Enrollment reaches the Step: `offsetDays` before or after the date, at `localTime` in the
 * Contact's time zone, or the Workspace time zone when the Contact has no valid one. A yearly date
 * waits for its next anniversary, from the year after the date's own; a once date for the date
 * itself. When there is no such moment within 366 days the Enrollment goes on at once, and the
 * report counts why: the moment has passed (`past`), the Contact holds no date in the field
 * (`no_date`), or it lies more than 366 days ahead (`beyond_bound`). */
model WaitUntilDate {
  form: "date";
  ...DateOccurrence;
}

/** Wait until the next occurrence of a date the Contact holds, as a request writes it */
model WaitUntilDateInput {
  form: "date";
  ...DateOccurrenceInput;
}

/** The moment a Wait until holds an Enrollment until, by `form` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union WaitUntilMoment {
  time_of_day: WaitUntilTimeOfDay,
  date: WaitUntilDate,
}

/** The moment a Wait until holds an Enrollment until, by `form`, as a request writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "form" })
union WaitUntilMomentInput {
  time_of_day: WaitUntilTimeOfDayInput,
  date: WaitUntilDateInput,
}

/** A Step that holds the Enrollment until a calendar moment (ADR 0126): the moment is computed
 * once, from when the Enrollment reaches the Step, and kept, so neither a restart nor a time zone
 * changed during the wait moves it. A moment equal to the arrival waits zero. */
model WaitUntilStep {
  /** The Step's id */
  id: StepId;

  type: "wait_until";

  /** The moment the Enrollment waits for */
  until: WaitUntilMoment;
}

/** A Step that holds the Enrollment until a calendar moment, as a request writes it */
model WaitUntilStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "wait_until";

  /** The moment the Enrollment waits for */
  until: WaitUntilMomentInput;
}

/** A Step that applies a Tag to the enrolled Contact */
model ApplyTagStep {
  /** The Step's id */
  id: StepId;

  type: "apply_tag";

  /** The Tag's name */
  tag: string;
}

/** A Step that applies a Tag, as a request writes it */
model ApplyTagStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "apply_tag";

  /** The Tag's name, trimmed: a name blank once trimmed is refused */
  @minLength(1)
  tag: string;
}

/** A Step that removes a Tag from the enrolled Contact */
model RemoveTagStep {
  /** The Step's id */
  id: StepId;

  type: "remove_tag";

  /** The Tag's name */
  tag: string;
}

/** A Step that removes a Tag, as a request writes it */
model RemoveTagStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "remove_tag";

  /** The Tag's name, trimmed: a name blank once trimmed is refused */
  @minLength(1)
  tag: string;
}

/** A Step that POSTs a JSON body to a hook URL (ADR 0039). Its URL, header values and signing secret are secrets: never read back, they read blank, and a blank one written keeps the stored one. */
model HttpStep {
  /** The Step's id: send it back on edit so the Step keeps its secrets */
  id: StepId;

  type: "http";

  /** The Step's name, fixed when it is created: later Steps read the response it kept as
   * `http.<name>` (ADR 0161) */
  name: StepName;

  /** The Liquid JSON request body, bound as an email Step's body is */
  body: string;

  /** Hook URL to POST to: a secret, blank on a read */
  @secret
  url: string;

  /** The request headers, each with its value blank */
  headers: AutomationHttpHeader[];

  /** Signing secret: a secret, blank on a read */
  @secret
  secret: string;

  /** Whether a signing secret is stored */
  hasSecret: boolean;
}

/** A Step that POSTs a JSON body to a hook URL, as a request writes it. A secret omitted or blank keeps the stored value of the Step with the same id; a URL with another scheme, host or port asks for the header values and the signing secret again. */
model HttpStepInput {
  /** The Step's id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets. */
  id?: StepId;

  type: "http";

  /** The Step's name, fixed when it is created: later Steps read the response it kept as
   * `http.<name>` (ADR 0161). A save that renames the Step, or gives it a name another HTTP step
   * or Wait for event of the Automation holds, in any version, is refused, naming the Step. */
  name: StepName;

  /** The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty */
  body: string;

  /** Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https. */
  @secret
  url?: string;

  /** Up to 5 request headers */
  @maxItems(5)
  headers?: AutomationHttpHeaderInput[];

  /** Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret. */
  @secret
  secret?: string;

  /** Remove the signing secret on save */
  clearSecret?: boolean;
}

/** A Step that finishes its path and ends the Enrollment as `completed` at once (ADR 0124): a path
 * stops early by design, which is no exit. It is the last Step of its path. */
model EndStep {
  /** The Step's id */
  id: StepId;

  type: "end";
}

/** A Step that finishes its path, as a request writes it. A Step after it in the same path refuses
 * the save, naming that Step. */
model EndStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "end";
}

/** A Step that enrolls the Contact in another Automation while the Enrollment goes on to its next Step (ADR 0125). A hand-off is an Enroll step followed by an End. The new Enrollment stands on the target's live version, begins at the Step's moment with a copy of this Enrollment's `event`, and meets the target's own entry checks: a refused entry skips the Step with its reason and the Enrollment goes on. */
model EnrollStep {
  /** The Step's id */
  id: StepId;

  type: "enroll";

  /** The Automation to enroll the Contact in */
  automationId: EntityId;
}

/** A Step that enrolls the Contact in another Automation, as a request writes it. A save refuses the Automation itself and one the Workspace does not have, and Publish one that is archived. */
model EnrollStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "enroll";

  /** The Automation to enroll the Contact in */
  automationId: EntityId;
}

/** A Set field Step's copy of one property: whose it is in `subject`, its key in a field of its own, so a key holding a dot is one key. A Step copies a property of the Event the Enrollment began with, of the Event an earlier Wait for event arrived on, or of the body an earlier HTTP step kept; where the source lacks the property the Step is skipped with `no_property`. */
model SetFieldStepProperty {
  kind: "property";

  /** Whose property it is */
  subject: StepPropertySource;

  /** The property's key */
  key: string;
}

/** A Set field Step's copy of one property, as a request writes it */
model SetFieldStepPropertyInput {
  kind: "property";

  /** Whose property it is: `trigger`, `awaited` with the name of a Wait for event, or `http` with the name of an HTTP step, that can come before the Step (refused on save otherwise) */
  subject: StepPropertySourceInput;

  /** The property's key */
  key: string;
}

/** What a Set field Step writes, by `kind`: a literal, nothing (a clear) or a copy of one property */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SetFieldStepValue {
  literal: SetFieldLiteral,
  clear: SetFieldClear,
  property: SetFieldStepProperty,
}

/** What a Set field Step writes, by `kind`, as a request writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SetFieldStepValueInput {
  literal: SetFieldLiteralInput,
  clear: SetFieldClearInput,
  property: SetFieldStepPropertyInput,
}

/** A Step that gives one Custom field of the Contact a value, or clears it, as the Enrollment goes on to its next Step (ADR 0125). It is a Rule's Set field Action with the Step's id beside it. It never creates a Custom field and never writes a core attribute. The write is the `system` actor's and records `contact.field_changed` only when the value changes. Where the source (the `event` the Enrollment began with, the Event a Wait for event arrived on, or the body an earlier HTTP step kept) lacks the property, the Step is skipped with `no_property`; where the field's type does not read the value, with `type_mismatch`; where the field is gone from the catalogue or changed type since the version was published, with `no_field`. The Enrollment goes on in every case. */
model SetFieldStep {
  /** The Step's id */
  id: StepId;

  type: "set_field";

  /** The Custom field's key, one of the Workspace's catalogue */
  field: string;

  /** What it writes */
  value: SetFieldStepValue;
}

/** A Step that sets a Custom field, as a request writes it. A key the catalogue has no field of, and a literal the field's type does not read, are refused. */
model SetFieldStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "set_field";

  /** The Custom field's key, one of the Workspace's catalogue */
  field: string;

  /** What it writes: a Step copies a property of `trigger`, the Event the Enrollment began with, of `awaited`, the Event an earlier Wait for event arrived on, or of the body of an earlier HTTP step's response (`http`) */
  value: SetFieldStepValueInput;
}

/** A Step that mails chosen Members of the Workspace a Notice about the Contact, from the System sender, in a fixed frame that names the Automation, the Contact and links to the Contact (ADR 0125). It is a Rule's Notify Action with the Step's id beside it. The Notice is queued with the Enrollment's move and delivered off it: an exit right after the Step cannot recall it and a failed delivery never fails the Enrollment. Over the Workspace's hourly cap, with no Member left or with no System sender, the Step is skipped with `notify_cap`, `no_members` or `no_system_sender`; where the text cannot be rendered with the Contact's data (it goes past what a render may do), with `render_failed`. The Enrollment goes on in every case. */
model NotifyStep {
  /** The Step's id */
  id: StepId;

  type: "notify";

  /** The Memberships to mail, one to ten, as saved: one of a Member who left is still listed */
  membershipIds: EntityId[];

  /** The author's text, Liquid in plain text that names the Contact's fields and `event` */
  @untrusted
  text: string;
}

/** A Step that notifies Members, as a request writes it */
model NotifyStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "notify";

  /** The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. A Membership that is not the Workspace's is refused, so a draft naming a Member who left must drop them before it is saved again. */
  @minItems(1)
  @maxItems(10)
  membershipIds: EntityId[];

  /** The author's text, Liquid in plain text, at most 1,000 characters: it names the Contact's fields and `event` (`event.action`, `event.properties.<key>`). A text that does not parse is refused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and never a link. */
  @maxLength(1000)
  text: string;
}

/** A Step that records an Unsubscribe of the Contact's own Destination on a Channel from a Sending source (ADR 0277), exactly as an opt-out by any other route does: a Confirmation that `everything` withdraws is withdrawn, and the same Events follow. It is a Rule's Record opt-out Action with the Step's id beside it, and its `via` is `action`. Covered email sends are skipped and the Enrollment advances unless a configured exit matches. A Contact with no Destination on the Channel is skipped with `no_destination`, and the Enrollment goes on; an opt-out that already stands succeeds and changes nothing. There is no Step that lifts an opt-out. */
model RecordOptOutStep {
  /** The Step's id */
  id: StepId;

  type: "record_opt_out";

  /** The Channel whose Destination opts out; on Telegram the opt-out covers every bot of the Workspace, as one by any route does */
  channel: ChannelStateChannel;

  /** What the Contact leaves */
  sendingSource: SendingSource;
}

/** A Step that records an opt-out, as a request writes it. It is checked when saved as the API's create of an Unsubscribe is: `sms`, `telegram` and `whatsapp` take `everything` only, `email` takes `everything`, `broadcasts` or an Automation of the Workspace, archived or not. */
model RecordOptOutStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "record_opt_out";

  /** The Channel whose Destination opts out */
  channel: ChannelStateChannel;

  /** What the Contact leaves */
  sendingSource: SendingSourceInput;
}

/** A path of a Branch: the Condition that sends an Enrollment down it and its Steps */
model BranchPath {
  /** The path's id */
  id: StepId;

  /** The Condition an Enrollment takes the path on, when no path above it is taken */
  condition: BranchCondition;

  /** The path's Steps, in order; none goes on to the Step after the Branch */
  steps: PathStep[];
}

/** A path of a Branch, as a request writes it */
model BranchPathInput {
  /** The path's id; omitted, the path is given one */
  id?: StepId;

  /** The Condition an Enrollment takes the path on, when no path above it is taken. A path
   * without a test refuses the save, naming the Branch. */
  condition: BranchConditionInput;

  /** The path's Steps, in order; none goes on to the Step after the Branch */
  steps: PathStepInput[];
}

/** A Step that sends each Enrollment down the first of its paths whose Condition holds, on the
 * Contact's live data when the Enrollment reaches it (ADR 0124), and down `otherwise` when none
 * does. A Condition that is unknown for the Contact (an engagement count of a Destination that is
 * not tracked, ADR 0123, or a test of the Enrollment's own message that cannot be known, ADR 0122)
 * before any holds sends it down `unknown`. The paths rejoin at the Step
 * after the Branch. */
model BranchStep {
  /** The Step's id */
  id: StepId;

  type: "branch";

  /** The paths, in the order their Conditions are tested */
  paths: BranchPath[];

  /** The path taken when no Condition holds */
  otherwise: AutomationPath;

  /** The path taken when the first Condition that does not fail is unknown; present only on a
   * Branch whose Conditions can be unknown */
  `unknown`?: AutomationPath;
}

/** A Branch, as a request writes it. Publish refuses it without `unknown` when a Condition counts
 * an open or a click or tests the Enrollment's own message, and with `unknown` when none does. */
model BranchStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "branch";

  /** The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` a
   * Branch has at most ten (`unknown` is not counted) */
  @minItems(1)
  @maxItems(9)
  paths: BranchPathInput[];

  /** The path taken when no Condition holds */
  otherwise: AutomationPathInput;

  /** The path taken when the first Condition that does not fail is unknown */
  `unknown`?: AutomationPathInput;
}

/** A path of a Split: its share of the Contacts and its Steps */
model SplitPath {
  /** The path's id */
  id: StepId;

  /** The path's share of the Contacts that reach the Split, a whole percentage */
  weight: int32;

  /** The path's Steps, in order; none is a holdout, sent nothing, that goes on to the Step after
   * the Split */
  steps: SplitPathStep[];
}

/** A path of a Split, as a request writes it */
model SplitPathInput {
  /** The path's id; omitted, the path is given one */
  id?: StepId;

  /** The path's share of the Contacts that reach the Split, a whole percentage. The weights of a
   * Split's paths sum to 100, or the save is refused, naming the Split. */
  @minValue(1)
  weight: int32;

  /** The path's Steps, in order; none is a holdout, sent nothing, that goes on to the Step after
   * the Split */
  steps: SplitPathStepInput[];
}

/** A Step that sends each Enrollment down one of its paths by weight (ADR 0124): a hash of the
 * Contact, the Split and the Enrollment's ordinal chooses the path, so the same Enrollment always
 * takes the same path and a new Enrollment of the Contact draws again. In an Automation with a
 * yearly date Trigger the anniversary year takes the ordinal's place, so the Contact draws again
 * each year (ADR 0126). An empty path is a holdout. The paths rejoin at the Step after the Split. */
model SplitStep {
  /** The Step's id */
  id: StepId;

  type: "split";

  /** How long after an Enrollment passes the Split its goal still counts for the Split's path, in
   * days (ADR 0192) */
  conversionWindowDays: int32;

  /** The paths, in order. The first is the control every other path is compared with. */
  paths: SplitPath[];
}

/** A Split, as a request writes it. Its paths' weights sum to 100. */
model SplitStepInput {
  /** The Step's id; omitted, the Step is given one */
  id?: StepId;

  type: "split";

  /** How long after an Enrollment passes the Split its goal still counts for the Split's path, in
   * days, 1 to 30 (ADR 0192). 7 when omitted. */
  @minValue(1)
  @maxValue(30)
  conversionWindowDays?: int32 = 7;

  /** The paths, in order: two to ten. The first is the control every other path is compared with. */
  @minItems(2)
  @maxItems(10)
  paths: SplitPathInput[];
}

/** The name of a Wait for event (ADR 0136) or an HTTP step (ADR 0161), which later Steps read what
 * it kept by, as `awaited.<name>` or `http.<name>`: lower-case letters, digits and underscores,
 * starting with a letter. It belongs to one Step id across every version of its Automation, and no
 * other Wait for event or HTTP step there holds it. */
@pattern("^[a-z][a-z0-9_]*$")
@maxLength(64)
scalar StepName extends string;

/** A Wait for event waits for an Event one of its Event matchers matches, on the Contact its
 * Condition, if any, holds for (ADR 0124, ADR 0180) */
model AwaitedEvent {
  kind: "event";

  /** The Event matchers it waits for: an Event of a matcher's action whose properties pass its
   * filter */
  matchers: WaitEventMatcher[];

  /** The tests the Contact and the Event the Enrollment began with must pass when the Event is
   * handled; absent, every matching Event arrives */
  condition?: WaitForEventCondition;
}

/** A Wait for event waits for an Event one of its Event matchers matches, as a request writes it */
model AwaitedEventInput {
  kind: "event";

  /** The Event matchers it waits for, at least one, none twice: an Event of a matcher's action whose
   * properties pass its filter. A matcher on an action an exit or the goal of the version matches
   * with no filter refuses the save, naming the Step: that Event would end the enrollment, never
   * take `arrived`. */
  @minItems(1)
  matchers: WaitEventMatcherInput[];

  /** The tests the Contact and the Event the Enrollment began with must pass when the Event is
   * handled, read on the Contact's live data; false and unknown leave the Enrollment waiting.
   * Omitted, every matching Event arrives. */
  condition?: WaitForEventConditionInput;
}

/** A Wait for event waits for an open or a click of the message a send Step sent to this
 * Enrollment (ADR 0124), with the meaning of a Branch's test of that message (ADR 0122): its first
 * human open or click, whenever it happened, one before the Enrollment reached the Step included. It
 * takes `unknown` at once when the message went out untracked or its tracking was withdrawn since
 * (ADR 0120), when the send Step was skipped and when the Enrollment never passed it, and at the
 * timeout, instead of `timedOut`, when its tracking was withdrawn during the wait. The Step must be a
 * send Step that can come before the Wait for event: an email Step for `opened`, any send Step for
 * `clicked`. A Step it names cannot be removed. An exit or the goal of the version that matches the
 * open, or the click, on the Step's Channel with no filter refuses the save, naming the Step: it would
 * end the enrollment, never take `arrived`. */
model AwaitedMessage {
  kind: "message";

  /** The send Step's id */
  step: StepId;

  /** Whether it waits for an open or a click of the message */
  engagement: MessageEngagement;
}

model AwaitedMessageInput is AwaitedMessage;

/** What a Wait for event waits for, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WaitForEventAwaits {
  event: AwaitedEvent,
  message: AwaitedMessage,
}

/** What a Wait for event waits for, by `kind`, as a request writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WaitForEventAwaitsInput {
  event: AwaitedEventInput,
  message: AwaitedMessageInput,
}

/** A Step that holds the Enrollment until what it awaits arrives or its timeout passes (ADR
 * 0124), then takes `arrived` or `timedOut`, or `unknown` when it waits for an open or a click
 * that it cannot know of; the paths rejoin at the Step after it. An Event counts when one of its
 * matchers matches it, its Condition, if any, holds for the Contact, and it is the Contact's,
 * occurred at or after the moment the Enrollment reached the Step and no later than the timeout, and
 * is neither a machine open or click, loaded history nor the Event that
 * began the Enrollment. One that occurred within the window but was recorded late is taken at the
 * timeout. An Event an exit or the goal matches ends the Enrollment instead. */
model WaitForEventStep {
  /** The Step's id */
  id: StepId;

  type: "wait_for_event";

  /** The Step's name, fixed when it is created */
  name: StepName;

  /** How long the Step waits, in seconds from the moment the Enrollment reaches it */
  @minValue(1)
  timeoutSeconds: int32;

  /** What the Step waits for */
  awaits: WaitForEventAwaits;

  /** The path taken when what the Step awaits arrives in time */
  arrived: AutomationPath;

  /** The path taken when the timeout passes first */
  timedOut: AutomationPath;

  /** The path taken when the Step waits for an open or a click (`message`) and cannot know whether
   * one happened; never present when it waits for an Event */
  `unknown`?: AutomationPath;
}

/** A Wait for event, as a request writes it */
model WaitForEventStepInput {
  /** The Step's id; omitted, the Step is given one. A Step saved before keeps its name: send its
   * id back, since a save that gives a name another Step id of the Automation holds, in any
   * version, is refused, naming the Step. */
  id?: StepId;

  type: "wait_for_event";

  /** The Step's name, fixed when it is created: a save that renames the Step, or gives two Wait for
   * event Steps of the Automation the same name, is refused, naming the Step */
  name: StepName;

  /** How long the Step waits, in seconds, as a wait's delay is: at least one */
  @minValue(1)
  timeoutSeconds: int32;

  /** What the Step waits for */
  awaits: WaitForEventAwaitsInput;

  /** The path taken when what the Step awaits arrives in time */
  arrived: AutomationPathInput;

  /** The path taken when the timeout passes first */
  timedOut: AutomationPathInput;

  /** The path taken when the Step waits for an open or a click (`message`) and cannot know whether
   * one happened. Publish refuses a Wait for event on a message without it, and a save refuses it
   * on a Wait for event on an Event. */
  `unknown`?: AutomationPathInput;
}

/** One Step of an automation, by `type` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union AutomationStep {
  email: EmailStep,
  telegram: TelegramStep,
  sms: SmsStep,
  whatsapp: WhatsAppStep,
  wait: WaitStep,
  wait_until: WaitUntilStep,
  apply_tag: ApplyTagStep,
  remove_tag: RemoveTagStep,
  http: HttpStep,
  end: EndStep,
  branch: BranchStep,
  split: SplitStep,
  wait_for_event: WaitForEventStep,
  enroll: EnrollStep,
  set_field: SetFieldStep,
  notify: NotifyStep,
  record_opt_out: RecordOptOutStep,
}

/** One Step of an automation, by `type`, as a request writes it. A field of another kind is refused. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union AutomationStepInput {
  email: EmailStepInput,
  telegram: TelegramStepInput,
  sms: SmsStepInput,
  whatsapp: WhatsAppStepInput,
  wait: WaitStepInput,
  wait_until: WaitUntilStepInput,
  apply_tag: ApplyTagStepInput,
  remove_tag: RemoveTagStepInput,
  http: HttpStepInput,
  end: EndStepInput,
  branch: BranchStepInput,
  split: SplitStepInput,
  wait_for_event: WaitForEventStepInput,
  enroll: EnrollStepInput,
  set_field: SetFieldStepInput,
  notify: NotifyStepInput,
  record_opt_out: RecordOptOutStepInput,
}

// A fork's listed paths hold their Steps through a union of their own, the same arms as
// AutomationStep: ogen breaks a recursion only at an object, so the union a fork's path reaches
// must be one that no Step union above it is still being built from. Each fork kind has its own:
// a union shared by two forks is reached again, through the other fork, while it is being built.

/** One Step of a Branch's listed path, by `type`: the arms of AutomationStep */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union PathStep {
  email: EmailStep,
  telegram: TelegramStep,
  sms: SmsStep,
  whatsapp: WhatsAppStep,
  wait: WaitStep,
  wait_until: WaitUntilStep,
  apply_tag: ApplyTagStep,
  remove_tag: RemoveTagStep,
  http: HttpStep,
  end: EndStep,
  branch: BranchStep,
  split: SplitStep,
  wait_for_event: WaitForEventStep,
  enroll: EnrollStep,
  set_field: SetFieldStep,
  notify: NotifyStep,
  record_opt_out: RecordOptOutStep,
}

/** One Step of a Branch's listed path, by `type`, as a request writes it: the arms of AutomationStepInput */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union PathStepInput {
  email: EmailStepInput,
  telegram: TelegramStepInput,
  sms: SmsStepInput,
  whatsapp: WhatsAppStepInput,
  wait: WaitStepInput,
  wait_until: WaitUntilStepInput,
  apply_tag: ApplyTagStepInput,
  remove_tag: RemoveTagStepInput,
  http: HttpStepInput,
  end: EndStepInput,
  branch: BranchStepInput,
  split: SplitStepInput,
  wait_for_event: WaitForEventStepInput,
  enroll: EnrollStepInput,
  set_field: SetFieldStepInput,
  notify: NotifyStepInput,
  record_opt_out: RecordOptOutStepInput,
}

/** One Step of a Split's path, by `type`: the arms of AutomationStep */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union SplitPathStep {
  email: EmailStep,
  telegram: TelegramStep,
  sms: SmsStep,
  whatsapp: WhatsAppStep,
  wait: WaitStep,
  wait_until: WaitUntilStep,
  apply_tag: ApplyTagStep,
  remove_tag: RemoveTagStep,
  http: HttpStep,
  end: EndStep,
  branch: BranchStep,
  split: SplitStep,
  wait_for_event: WaitForEventStep,
  enroll: EnrollStep,
  set_field: SetFieldStep,
  notify: NotifyStep,
  record_opt_out: RecordOptOutStep,
}

/** One Step of a Split's path, by `type`, as a request writes it: the arms of AutomationStepInput */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union SplitPathStepInput {
  email: EmailStepInput,
  telegram: TelegramStepInput,
  sms: SmsStepInput,
  whatsapp: WhatsAppStepInput,
  wait: WaitStepInput,
  wait_until: WaitUntilStepInput,
  apply_tag: ApplyTagStepInput,
  remove_tag: RemoveTagStepInput,
  http: HttpStepInput,
  end: EndStepInput,
  branch: BranchStepInput,
  split: SplitStepInput,
  wait_for_event: WaitForEventStepInput,
  enroll: EnrollStepInput,
  set_field: SetFieldStepInput,
  notify: NotifyStepInput,
  record_opt_out: RecordOptOutStepInput,
}

/** A path of Steps, in the order an Enrollment walks them. A version's Steps are its root path. */
model AutomationPath {
  /** The path's id */
  id: StepId;

  /** The path's Steps, in order */
  steps: AutomationStep[];
}

/** A path of Steps, as a request writes it */
model AutomationPathInput {
  /** The path's id; omitted, the path is given one */
  id?: StepId;

  /** The path's Steps, in order */
  steps: AutomationStepInput[];
}

/** Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,
 * ever; `again` enrolls it again once its previous enrollment ended, however it ended, and the
 * cooldown from that enrollment's beginning passed. Either way a contact has at most one active
 * enrollment in an automation, or one per value of its Enrollment key, by which the policy and the
 * cooldown then count. */
enum EntryPolicy {
  once,
  again,
}

/** The least time, in whole hours, from the beginning of a contact's previous enrollment in an
 * automation to the beginning of the next, under the `again` entry policy: at least one hour */
@minValue(1)
@maxValue(596523)
scalar EntryCooldownHours extends int32;

/** System Event actions eligible to start an Automation on at least one Channel. */
@systemEventSelection("start")
enum AutomationStartAction {
  ...SystemEventAction,
}

/** A System event selected to start an Automation. All applicable Channels are selected by default. */
model AutomationStartSystemSelection {
  kind: "system";
  action: AutomationStartAction;
  channels?: ChannelStateChannel[];
}

/** The System or customer Event that starts an Automation. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationStartSelection {
  system: AutomationStartSystemSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

/** The selected System or customer Event, as a request writes it. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationStartSelectionInput {
  system: AutomationStartSystemSelectionInput,
  customer: CustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

model AutomationStartSystemSelectionInput is AutomationStartSystemSelection;

/** A Trigger that enrolls a Contact on an Event (ADR 0133): its action, and an optional filter on
 * that Event's own properties, so `order.completed` where `status` is `paid` starts on paid orders
 * only. An Event that fails the filter is no entry: it enrolls no one and is not a skipped entry. */
model EventTrigger {
  kind: "event";
  selection: AutomationStartSelection;

  /** The tests of the Event's own properties it must pass; absent, every Event of the action
   * enrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag of
   * the Workspace. Equality tests of `customFieldKey` on contact.field_changed must name a
   * Custom field of the Workspace. On a message's sent, delivery and engagement Events it may
   * name the Broadcast or Automation that
   * sent the message (`sentBy`). */
  filter?: EventFilter;

  /** Whether a contact enrolls again, after its previous enrollment ended, on a later Event or a
   * rule's enroll action */
  entryPolicy: EntryPolicy;

  /** Under `again`, the least time in hours from the beginning of a contact's previous enrollment
   * to the next; an entry sooner is skipped as `cooldown` */
  cooldownHours: EntryCooldownHours;

  /** The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, by
   * whose value a contact may have several active enrollments at once, one per value; the entry
   * policy and the cooldown count per value. An Event without the property enrolls no one and is
   * skipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in a
   * day, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying the
   * property ends only the enrollment of its value. Empty, a contact has one active enrollment. */
  enrollmentKey: string;
}

/** A Trigger that enrolls a Contact on an Event (ADR 0133), as a request writes it */
model EventTriggerInput {
  kind: "event";
  selection: AutomationStartSelectionInput;

  /** The tests of the Event's own properties it must pass; omitted, every Event of the action
   * enrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag of
   * the Workspace. Equality tests of `customFieldKey` on contact.field_changed must name a
   * Custom field of the Workspace. On a message's sent, delivery and engagement Events it may
   * name the Broadcast or Automation that
   * sent the message (`sentBy`). */
  filter?: EventFilterInput;

  /** Whether a contact enrolls again, after its previous enrollment ended, on a later Event or a
   * rule's enroll action; omitted is `once` */
  entryPolicy?: EntryPolicy = EntryPolicy.once;

  /** Under `again`, the least time in hours from the beginning of a contact's previous enrollment
   * to the next, at least one; omitted is one */
  cooldownHours?: EntryCooldownHours = 1;

  /** The Enrollment key (ADR 0165): the name of a property of the triggering Event, such as
   * `order_id`, by whose value a contact may have several active enrollments at once, one per
   * value; a property name, checked for form only, and trimmed. Omitted or blank, a contact has one
   * active enrollment. */
  enrollmentKey?: string;
}

/** A Trigger that enrolls a Contact on a date it holds (ADR 0126): on each anniversary of its
 * birthday or of a datetime Custom field, or once on such a field, `offsetDays` before or after it,
 * at `localTime` in the Contact's time zone, or in the Workspace time zone when the Contact has no
 * valid one. A yearly date enrolls a Contact at most once per anniversary year, the year of the date
 * the offset counts from, and a once date at most once ever; an occurrence while the previous
 * enrollment is still active is skipped. Only occurrences after the automation was published
 * enroll, at most 24 hours late, and the enrollment begins at the occurrence's moment with no
 * triggering Event. A date Trigger has no entry policy, cooldown or Enrollment key, and no rule's
 * enroll action may name its automation. */
model DateTrigger {
  kind: "date";
  ...DateOccurrence;
}

/** A Trigger that enrolls a Contact on a date it holds (ADR 0126), as a request writes it */
model DateTriggerInput {
  kind: "date";
  ...DateOccurrenceInput;
}

/** What enrolls a Contact in an automation. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationTrigger {
  event: EventTrigger,
  date: DateTrigger,
}

/** What enrolls a Contact in an automation, as a request writes it. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationTriggerInput {
  event: EventTriggerInput,
  date: DateTriggerInput,
}

/** System Event actions eligible for Automation exit on at least one Channel. */
@systemEventSelection("exit")
enum AutomationExitAction {
  ...SystemEventAction,
}

model AutomationExitSystemSelection {
  kind: "system";
  action: AutomationExitAction;
  channels?: ChannelStateChannel[];
}

model AutomationExitSystemSelectionInput is AutomationExitSystemSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationExitSelection {
  system: AutomationExitSystemSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationExitSelectionInput {
  system: AutomationExitSystemSelectionInput,
  customer: CustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

/** System Event actions eligible for Automation wait on at least one Channel. */
@systemEventSelection("wait")
enum AutomationWaitAction {
  ...SystemEventAction,
}

model AutomationWaitSystemSelection {
  kind: "system";
  action: AutomationWaitAction;
  channels?: ChannelStateChannel[];
}

model AutomationWaitSystemSelectionInput is AutomationWaitSystemSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationWaitSelection {
  system: AutomationWaitSystemSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationWaitSelectionInput {
  system: AutomationWaitSystemSelectionInput,
  customer: CustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

/** An Event matcher that a Wait for event awaits (ADR 0124). */
model WaitEventMatcher {
  selection: AutomationWaitSelection;
  filter?: EventFilter;
}

model WaitEventMatcherInput {
  selection: AutomationWaitSelectionInput;
  filter?: EventFilterInput;
}

/** An Event matcher that exits an Automation Enrollment. */
model AutomationExitMatcher {
  selection: AutomationExitSelection;
  filter?: EventFilter;

  /** For email.unsubscribed, require the source opted out of to cover this Automation's
   * marketing email. Use true to match this Automation, its Topic, or all marketing email. */
  coversAutomationEmail?: boolean;
}

model AutomationExitMatcherInput {
  selection: AutomationExitSelectionInput;
  filter?: EventFilterInput;

  /** For email.unsubscribed, require the source opted out of to cover this Automation's
   * marketing email. Use true to match this Automation, its Topic, or all marketing email. */
  coversAutomationEmail?: boolean;
}

/** The structure that an Automation author may want to review before publishing (ADR 0285) */
enum AutomationStructuralWarningCode {
  purchase_ending_missing,
  send_before_wait,
  repeat_order_skipped,
}

/** The editor setting associated with a structural warning */
enum AutomationWarningSetting {
  exitEvents,
  entryPolicy,
}

/** Advice computed from this version's definition. A warning alone never blocks Publish. */
model AutomationStructuralWarning {
  /** The structure that was found */
  code: AutomationStructuralWarningCode;

  /** The setting to review, when the warning refers to a setting */
  setting?: AutomationWarningSetting;

  /** The Step to review, when the warning refers to a Step */
  stepId?: StepId;
}

/** One version of an automation's definition: what publishing makes it do (ADR 0065) */
model AutomationVersion {
  /** 1 for the first version, plus one per version after it */
  number: int32;

  /** What enrolls a contact */
  trigger: AutomationTrigger;

  /** The Event matchers that end an active enrollment early, as exited. Only an Event that
   * occurred once the enrollment began counts; machine opens and clicks never do. */
  exitEvents: AutomationExitMatcher[];

  /** The Event matcher that ends an active enrollment as goal_reached; an Event that matches it and
   * an exit reaches the goal. Null when there is none. */
  goalEvent: EventMatcher | null;

  /** The version's Steps: its root path */
  steps: AutomationPath;

  /** Structural warnings of this exact definition. A warning alone never blocks Publish. */
  structuralWarnings?: AutomationStructuralWarning[];
}

/** Request body for creating an automation (always created inactive) */
@example(#{
  name: "Welcome",
  trigger: #{
    kind: "event",
    selection: #{
      kind: "system",
      action: AutomationStartAction.contactCreated,
    },
  },
  steps: #{
    steps: #[
      #{ type: "wait", seconds: 3600 },
      #{ type: "apply_tag", tag: "welcomed" }
    ],
  },
})
model CreateAutomationInput {
  name: Name;

  /** The topic the automation belongs to (ADR 0276): leaving the topic skips the covered email and Telegram sends in every automation in it, and SMS stays channel-wide, so the topic changes nothing there. A matching exit event ends the enrollment. Optional: null or omitted is none, and a topic can be added later. An archived topic cannot be given. */
  topicId?: EntityId | null;

  /** The name recipients see on their Preference page. Required at Publish if a version sends. */
  publicName?: Name;

  /** What enrolls a contact */
  trigger: AutomationTriggerInput;

  /** The Event matchers that end an active enrollment early. They may share an action with the
   * trigger, with each other and with the goal. */
  exitEvents?: AutomationExitMatcherInput[];

  /** The Event matcher that ends an active enrollment as goal_reached; it may share an action with
   * the trigger and the exits. Null or omitted is none. */
  goalEvent?: EventMatcherInput | null;

  /** The version's Steps: its root path */
  steps?: AutomationPathInput;
}

/** Request body for updating an automation. The name changes at once; the trigger, exit and
 * goal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the live
 * version's, and only publishing makes the draft live. */
@example(#{ name: "Welcome series" })
model UpdateAutomationInput {
  name?: Name;

  /** The topic the automation belongs to (ADR 0276); null removes it, omitted keeps it. It belongs to the automation, not to a version: it needs no Publish and acts at once. It is fixed once a marketing message of the automation was sent: a change or a removal is then refused with 409 `topic_fixed`, and a new automation is the way. Adding one to an automation with none is always allowed, a Test send does not count as a message sent, and an archived topic cannot be given. */
  topicId?: EntityId | null;

  /** The name recipients see on their Preference page. Changes at once. Null clears it when the live version has no Send step. */
  publicName?: Name | null;

  /** What enrolls a contact; replaces the Trigger, its filter, entry policy, cooldown and
   * Enrollment key with it, and omitted keeps it */
  trigger?: AutomationTriggerInput;

  /** The Event matchers that end an active enrollment early; replaces the list, omitted keeps it */
  exitEvents?: AutomationExitMatcherInput[];

  /** The Event matcher that ends an active enrollment as goal_reached; null removes it, omitted
   * keeps it */
  goalEvent?: EventMatcherInput | null;

  /** The version's Steps: its root path */
  steps?: AutomationPathInput;
}

/** How many enrollments began, and how many ended with each outcome */
model AutomationResultCounts {
  /** Enrollments that began: their triggering Event occurred in it */
  entered: int32;

  /** Enrollments that walked every step and ended in it */
  completed: int32;

  /** Enrollments that ended in it because their goal event was recorded */
  goalReached: int32;

  /** Enrollments that left early in it, for example after a matching exit event. A
   * skipped send (no address, an opt-out from the Channel, a suppression) moves on instead. */
  exited: int32;

  /** Enrollments that ended in it on a step that failed */
  failed: int32;
}

/**
 * One period of an automation's results. Each count is what happened in the period: an
 * enrollment counts as entered on the Report day it began and under its outcome on the Report day
 * it ended, whenever it began, so an enrollment still running counts as entered only.
 */
model AutomationPeriodResults {
  ...AutomationResultCounts;

  /** The period's first Report day, `YYYY-MM-DD` in the Workspace time zone */
  from: string;

  /** The period's last Report day, included */
  to: string;

  /** Distinct contacts among the enrollments that began in the period: fewer than `entered` when a
   * contact entered more than once */
  contacts: int32;

  /** Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day of
   * the moment it would have begun */
  skipped: AutomationSkippedCounts;

  /** Mean time in whole seconds from the beginning to the end of the enrollments that ended in
   * the period, whatever their outcome; null when none ended */
  averageDurationSeconds: int64 | null;

  /** The orders credited to the automation that were completed in the period, and the net change
   * of its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064) */
  revenue: MessageRevenue;

  /** The period's send cohort (ADR 0191): the revenue credited to clicks of the automation's
   * messages sent in the period, whenever its Movements are dated, refunds included, over the
   * tracked messages sent in it; untracked messages excluded, not revenue per Contact. It differs
   * from `revenue`, which is dated by Movements. */
  revenuePerRecipient: RevenuePerRecipient;
}

/** How many entries into an automation were skipped, by reason */
model AutomationSkippedCounts {
  /** Entries caused by a chain of events that already passed through the automation */
  cycle: int32;

  /** Entries whose Event occurred while an enrollment of the contact was active */
  activeEnrollment: int32;

  /** Entries of a contact enrolled in the automation before, which enrolls a contact once */
  once: int32;

  /** Entries sooner after the beginning of the contact's previous enrollment than the cooldown */
  cooldown: int32;

  /** Entries whose Event lacked the property the automation's Enrollment key names */
  noEnrollmentKey: int32;

  /** Entries of a contact that had 10 active enrollments in the keyed automation, or 10 begun in a
   * day */
  enrollmentCeiling: int32;

  /** Occurrences of a date Trigger (ADR 0126) the scheduler reached 24 hours late or more while
   * their date was already set at their moment, which enroll no one; a date set after its
   * occurrence counts nothing */
  missed: int32;

  /** Occurrences of a date Trigger whose date was set through an Agent connection without mcp:send, which
   * enroll no one while it stays so; a later write of another value without the mark may still enroll the same
   * occurrence within 24 hours, which then counts as entered too */
  sendLocked: int32;
}

/** One step of an automation's results: a Report day, or in a period longer than 92 days a week from
 * Monday, of which the first and the last may be cut by the period */
model AutomationResultsPoint {
  ...AutomationResultCounts;
  ...AnalyticsDays;
}

/** The counts shared by every Channel an Automation has sent on. */
model AutomationEngagementCounts {
  /** Human click Events on this Channel, including repeated clicks. */
  clicks: int32;

  /** Outbound messages answered by an opt-out. The count survives a Contact's Erasure. */
  unsubscribed: int32;
}

/** Email delivery and engagement for this Automation. */
model AutomationEmailFigures {
  ...AutomationEngagementCounts;
  channel: "email";

  /** Human open Events, including repeats. */
  opens: OpenCount;

  /** Machine open Events, including repeats. */
  machineOpens: OpenCount;

  /** Outbound messages with a provider delivery stamp, excluding Test inbox captures. */
  delivered: int32;

  /** Outbound messages with a bounce stamp. */
  bounced: int32;

  /** Outbound messages with a complaint stamp. */
  complained: int32;

  /** Outbound messages captured by a Test inbox. */
  captured: int32;
}

/** SMS delivery and engagement for this Automation. */
model AutomationSmsFigures {
  ...AutomationEngagementCounts;
  channel: "sms";

  /** Outbound messages with a provider delivery stamp. */
  delivered: int32;

  /** Outbound messages with an undelivered stamp. */
  undelivered: int32;
}

/** Telegram engagement for this Automation. */
model AutomationTelegramFigures {
  ...AutomationEngagementCounts;
  channel: "telegram";
}

/** WhatsApp delivery and engagement for this Automation. */
model AutomationWhatsAppFigures {
  ...AutomationEngagementCounts;
  channel: "whatsapp";

  /** Outbound messages with a delivery stamp, or read with no delivery report. */
  delivered: int32;

  /** Outbound messages the person read; read receipts can be off, so no read does not mean unread. */
  read: int32;

  /** Outbound messages with an undelivered stamp. */
  undelivered: int32;
}

/** One Channel's delivery and engagement figures. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "channel" })
union AutomationChannelFigures {
  email: AutomationEmailFigures,
  sms: AutomationSmsFigures,
  telegram: AutomationTelegramFigures,
  whatsapp: AutomationWhatsAppFigures,
}

/** One Result's figure over one Channel's messages */
model AutomationChannelResult {
  channel: ChannelStateChannel;
  ...WorkspaceResultFigure;
}

/** One Result of the Workspace's list over the Automation's whole history (ADR 0404) */
model AutomationWorkspaceResult {
  ...WorkspaceResultNamedFigure;

  /** Those of `count` that happened after the Enrollment that sent the clicked message ended */
  afterEnd: int32;

  /** The same figure for each Channel that has sent */
  channels: AutomationChannelResult[];
}

/** An automation's engagement figures over its whole history and its results over a period */
@example(#{
  channels: #[
    #{
      channel: "email",
      opens: #{ value: 120, confidence: FigureConfidence.low },
      machineOpens: #{ value: 35, confidence: FigureConfidence.low },
      clicks: 48,
      delivered: 410,
      bounced: 6,
      complained: 1,
      captured: 0,
      unsubscribed: 3,
    }
  ],
  revenue: #{ reportingCurrency: "USD", orders: 6, amount: "294.00" },
  revenuePerRecipient: #{
    reportingCurrency: "USD",
    amount: "294.00",
    trackedMessages: 400,
    value: 0.735,
    creditClosesAt: null,
  },
  links: #[#{ url: "https://example.com/offer", clicks: 48 }],
  results: automationResultsExample,
  workspaceResults: #[],
  goalResultId: null,
  steps: #[],
  versionSteps: #[],
  paths: #[],
  waitUntilSteps: #[],
  enrollSteps: #[],
  setFieldSteps: #[],
  notifySteps: #[],
  optOutSteps: #[],
  splits: #[],
})
model AutomationReport {
  /** Delivery and engagement over the Automation's whole send history, one block per Channel
   * that sent, even if a later version removed it. */
  channels: AutomationChannelFigures[];

  /** Orders credited to the automation and their net revenue, over its whole history (ADR 0064) */
  revenue: MessageRevenue;

  /** The automation's attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact */
  revenuePerRecipient: RevenuePerRecipient;

  /** One entry per clicked link, most clicked first */
  links: LinkClicks[];

  /** What the automation's enrollments did over the chosen period and the period before it */
  results: AutomationResults;

  /** Each Result after a click of any of the Automation's messages, over its whole history
   * whatever the period (ADR 0404), in the list's order; empty while the list is */
  @maxItems(20)
  workspaceResults: AutomationWorkspaceResult[];

  /** The Result whose matcher is that of the goal of the live version, else of the draft, filter
   * included; null when the goal is no Result */
  goalResultId: EntityId | null;

  /** The send Steps' messages by Step id, each summed over every version that had the Step and
   * sorted by the newest of those versions, then by its place there: one entry per Step any of the
   * automation's messages was sent from or an active enrollment's send waits at now */
  steps: AutomationStepFigures[];

  /** The send Steps' messages by version and Step id, in version order and, within a version, in
   * its Step order */
  versionSteps: AutomationVersionStepFigures[];

  /** Each path of a Branch (its unknown path included), of a Split and of a Wait for event by its
   * fork's Step id and its own id: the enrollments that took it and how many of them reached the
   * goal, over the automation's whole history, each summed over every version that had the path.
   * Sorted by the newest of those versions, then by the fork's place there and the path's place in
   * the fork: one entry per path an enrollment took, so a path none took has none */
  paths: AutomationPathFigures[];

  /** Each Wait until by its Step id, summed over every version that had it: the enrollments that
   * left it in the current period without waiting, because its date had no moment ahead within 366
   * days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one that
   * every enrollment waited on has none */
  waitUntilSteps: AutomationWaitUntilFigures[];

  /** Each Enroll step by its Step id, summed over every version that had it: the Enrollments it
   * made and the entries it skipped, by reason, counted in the current period on the moment the
   * Enrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step any
   * Enrollment left in the period. */
  enrollSteps: AutomationEnrollFigures[];

  /** Each Set field step by its Step id, summed over every version that had it: the Enrollments it
   * wrote for and those it skipped, by reason, counted in the current period on the moment the
   * Enrollment left the Step (ADR 0125). In Step id order: one entry per Set field step any
   * Enrollment left in the period. */
  setFieldSteps: AutomationSetFieldFigures[];

  /** Each Notify step by its Step id, summed over every version that had it: the Enrollments whose
   * Notice it queued and those it skipped, by reason, counted in the current period on the moment
   * the Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step any
   * Enrollment left in the period. */
  notifySteps: AutomationNotifyFigures[];

  /** Each Record opt-out step by its Step id, summed over every version that had it: the Enrollments
   * whose Contact it opted out, or found opted out already, and those it skipped, by reason,
   * counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step id
   * order: one entry per Record opt-out step any Enrollment left in the period. */
  optOutSteps: AutomationOptOutFigures[];

  /** Each Split of the version read (the `version` query, the live one by default): its paths'
   * figures over that version's enrollments and each path other than the first, the control,
   * against the control (ADR 0192). Publishing a new version starts the comparison again, so an
   * earlier version is read by its number. Empty for a version with no Split */
  splits: AutomationSplitFigures[];
}

/** What one Set field step did in the current period, over every version that had it */
model AutomationSetFieldFigures {
  /** The Set field step's id, the same in every version */
  stepId: StepId;

  /** Enrollments the Step wrote the field for, or cleared it */
  done: int32;

  /** Enrollments the Step skipped, the sum of `skipped` */
  skippedTotal: int32;

  /** The skips by reason */
  skipped: AutomationSetFieldSkippedCounts;
}

/** How many times a Set field step was skipped, by reason */
model AutomationSetFieldSkippedCounts {
  /** The `event` the Enrollment began with lacked the property */
  noProperty: int32;

  /** The field's type does not read the value copied */
  typeMismatch: int32;

  /** The field is gone from the catalogue, or its type changed since the version was published */
  noField: int32;
}

/** What one Notify step did in the current period, over every version that had it */
model AutomationNotifyFigures {
  /** The Notify step's id, the same in every version */
  stepId: StepId;

  /** Enrollments whose Notice the Step queued */
  done: int32;

  /** Enrollments the Step skipped, the sum of `skipped` */
  skippedTotal: int32;

  /** The skips by reason */
  skipped: AutomationNotifySkippedCounts;
}

/** How many times a Notify step was skipped, by reason */
model AutomationNotifySkippedCounts {
  /** Every Member the Step names had left the Workspace */
  noMembers: int32;

  /** The Workspace's hourly cap of Notices was reached */
  notifyCap: int32;

  /** The Instance has no outbound mail, so no System sender */
  noSystemSender: int32;

  /** The text could not be rendered with the Contact's data */
  renderFailed: int32;
}

/** What one Record opt-out step did in the current period, over every version that had it */
model AutomationOptOutFigures {
  /** The Record opt-out step's id, the same in every version */
  stepId: StepId;

  /** Enrollments whose Contact the Step opted out or found opted out already */
  done: int32;

  /** Enrollments the Step skipped, the sum of `skipped` */
  skippedTotal: int32;

  /** The skips by reason */
  skipped: AutomationOptOutSkippedCounts;
}

/** How many times a Record opt-out step was skipped, by reason */
model AutomationOptOutSkippedCounts {
  /** The Contact had no Destination on the Step's Channel: no address, phone number or Telegram chat to opt out */
  noDestination: int32;
}

/** What one Enroll step did in the current period, over every version that had it */
model AutomationEnrollFigures {
  /** The Enroll step's id, the same in every version */
  stepId: StepId;

  /** Enrollments the Step made in the target */
  done: int32;

  /** Entries the Step skipped, the sum of `skipped` */
  skippedTotal: int32;

  /** The skipped entries by reason */
  skipped: AutomationEnrollSkippedCounts;
}

/** How many entries an Enroll step skipped, by reason. They are the entry checks' reasons, in their order, `inactiveTarget`, the target being inactive or archived, and `dateTrigger`, the target's live version having a date Trigger: no check is made then, and nothing is recorded in the target. */
model AutomationEnrollSkippedCounts {
  /** The entry was refused as no key: the Event copied lacks the property the target's Enrollment key names */
  noEnrollmentKey: int32;

  /** The enrolling Enrollment's chain already passed through the target */
  cycle: int32;

  /** The Contact had an active Enrollment in the target */
  activeEnrollment: int32;

  /** The Contact had been enrolled in the target before, under its `once` Entry policy */
  once: int32;

  /** The Contact's previous Enrollment in the target began sooner than its cooldown */
  cooldown: int32;

  /** The Contact had 10 active Enrollments in the keyed target, or 10 begun in a day */
  enrollmentCeiling: int32;

  /** The target was inactive or archived, so no entry check was made */
  inactiveTarget: int32;

  /** The target's live version has a date Trigger, which only its occurrences enroll into, so no entry check was made */
  dateTrigger: int32;
}

/** What a figure of a Split's comparison is: the share of counted enrollments whose contact recorded
 * the goal action within the Conversion window, the share of tracked messages clicked, or the
 * revenue per tracked message */
enum ComparedFigure {
  goal_rate,
  click_rate,
  revenue_per_recipient,
}

/** Why a figure of a Split is not given */
enum AbsentFigureReason {
  /** The version has no goal action, so no enrollment can convert */
  no_goal,

  /** The paths of the Split do not each hold one send Step on one Channel, so the messages of one are
   * not the other's to compare */
  paths_unlike,
}

/** What a comparison says: `collecting` until each side holds 100 counted samples and 10
 * successes, then `significant` when its interval at 95% (shared over every comparison of the Split)
 * excludes zero, else `not_significant`. The reading stays valid however often it is read. */
enum ComparisonStatus {
  collecting,
  significant,
  not_significant,
}

/** The sign of a significant difference: the path against the control */
enum ComparisonDirection {
  better,
  worse,
}

/** A figure of a Split the comparison does not give, and why */
model AbsentFigure {
  figure: ComparedFigure;
  reason: AbsentFigureReason;
}

/** One side of a comparison: a path, its counted samples, how many of them succeeded and the
 * figure's value over them. For a Result the samples are the counted enrollments and the successes
 * those with the Result */
model ComparedPath {
  /** The path's id, the same in every version that has it */
  pathId: StepId;

  /** Counted samples: for the goal rate, the enrollments that left the Split at least the Conversion window ago */
  count: int32;

  /** Samples that succeeded: conversions, enrollments with the Result, clicked messages or credited
   * orders */
  successes: int32;

  /** The figure's value over the samples: a rate in [0,1], or revenue per message in the main unit of the Reporting currency (dollars for USD) */
  value: float64;
}

/** A path of a Split against the first on one figure */
model PathComparison {
  figure: ComparedFigure;

  /** The first path of the Split */
  control: ComparedPath;

  /** The path compared with it */
  path: ComparedPath;

  /** The path's value minus the control's, given while collecting too */
  difference: float64;

  /** The lower bound of the true difference at 95% shared over the Split's comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all) */
  lower?: float64;

  /** The upper bound of the true difference, absent as `lower` is */
  upper?: float64;

  status: ComparisonStatus;

  /** Whether the path is better or worse than the control; present only when `status` is `significant` */
  direction?: ComparisonDirection;
}

/** One path of a Split over the version read */
model AutomationSplitPathFigures {
  /** The path's id, the same in every version that has it */
  pathId: StepId;

  /** Enrollments of the version that took the path */
  enrollments: int32;

  /** Enrollments among them that left the Split at least the Conversion window ago: the ones read */
  counted: int32;

  /** Counted enrollments whose contact recorded the version's goal action within the Conversion window after leaving the Split, whatever the enrollment did afterwards. Absent when the version has no goal */
  conversions?: int32;
}

/** The counted enrollments of one path of a Split whose contact had a Result */
model AutomationSplitResultPath {
  /** The path's id, the same in every version that has it */
  pathId: StepId;

  /** Enrollments among the path's counted ones whose contact had the Result within the Conversion
   * window after leaving the Split, each once however many times it happened */
  conversions: int32;
}

/** A path of a Split against the first on one Result. It has no status and no direction: no Result
 * is called significant, since among many comparisons some differ by chance (ADR 0404) */
model WorkspaceResultComparison {
  /** The first path of the Split */
  control: ComparedPath;

  /** The path compared with it */
  path: ComparedPath;

  /** The path's share minus the control's */
  difference: float64;

  /** The lower bound of the true difference, at the level the Split's other figures share (a Result
   * is not one of the comparisons that level is divided over; with no other figure it is divided
   * over the paths compared with the first); absent while the interval has no width to give */
  lower?: float64;

  /** The upper bound of the true difference, absent as `lower` is */
  upper?: float64;
}

/** One Result of the Workspace's list over the paths of a Split (ADR 0404). It counts Events, not
 * credited clicks: the live Events the Result's matcher selects, by a person, that had their Contact
 * when they were recorded, within the Conversion window after the enrollment left the Split,
 * whatever the enrollment did afterwards. An Event loaded as history, one linked to its Contact
 * later and an order Event of the tracker count for no path, so the figure may differ from the
 * Summary's */
model AutomationSplitWorkspaceResult {
  resultId: EntityId;
  name: Name;

  /** The Split's paths in order, the control first */
  paths: AutomationSplitResultPath[];

  /** Each path other than the first against it */
  comparisons: WorkspaceResultComparison[];
}

/** A Split of one version, its paths compared with the first (ADR 0192). The figures are those of
 * that version's enrollments alone */
model AutomationSplitFigures {
  /** The Split's Step id, the same in every version */
  stepId: StepId;

  /** The version's number */
  version: int32;

  /** How long after an enrollment passes the Split its goal still counts for its path, in days */
  conversionWindowDays: int32;

  /** The Split's paths in order, the control first */
  paths: AutomationSplitPathFigures[];

  /** Each path other than the first against it, on every figure given */
  comparisons: PathComparison[];

  /** The figures not given, each with its reason */
  absent: AbsentFigure[];

  /** Every Result of the Workspace's list over the Split's paths, in the list's order; empty while
   * the list is */
  @maxItems(20)
  workspaceResults: AutomationSplitWorkspaceResult[];
}

/** The enrollments that went on at once from one Wait until on a date instead of waiting, by why:
 * read from what each kept when it reached the Step, counted on the moment it left it */
model AutomationWaitUntilFigures {
  /** The Wait until's Step id, the same in every version */
  stepId: StepId;

  /** Its moment had passed: a once date before the arrival */
  past: int32;

  /** The contact held no date in the field, or a value that is no date */
  noDate: int32;

  /** Its moment lay more than 366 days ahead, such as a yearly date whose value is itself in the
   * future */
  beyondBound: int32;
}

/** The enrollments that took one path of a fork, over every version that had it */
model AutomationPathFigures {
  /** The fork's Step id, the same in every version */
  stepId: StepId;

  /** The path's id, the same in every version */
  pathId: StepId;

  /** Enrollments that took the path */
  enrollments: int32;

  /** Enrollments among them that ended because their goal event was recorded */
  goalReached: int32;
}

/** The messages of one send Step, over every version that had it */
model AutomationStepFigures {
  /** The Step's id, the same in every version */
  stepId: StepId;

  /** Delivery and engagement on the Step's Channel across its sending versions */
  figures: AutomationChannelFigures;

  /** Messages the provider accepted */
  sent: int32;

  /** Tracked messages a person clicked, each once; over `revenuePerRecipient.trackedMessages` it
   * is the Step's click rate */
  clicked: int32;

  /** Each Result after a click of these messages (ADR 0404): its rate is over the same tracked
   * messages as the click rate */
  @maxItems(20)
  workspaceResults: WorkspaceResultNamedFigure[];

  /** Messages handed to the provider whose answer never came (ADR 0245): never sent again, and the
   * enrollment moved on to the next step as after a sent one. Not in `sent` */
  unconfirmed: int32;

  /** Messages skipped: the contact had no address on the step's Channel, had opted out of it, or
   * was suppressed. The enrollment moved on to the next step. */
  skipped: int32;

  /** The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in its
   * order, one none was skipped for at zero; they add up to `skipped` */
  skippedByReason: SkippedReasonCount[];

  /** The active enrollments standing on the Step whose send waits now, by the cause of its latest
   * Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero */
  waitingByCause: DeferralCauseCount[];

  /** Messages sent whose Sending window judged them by a single time zone (ADR 0134): the
   * recipient could be in one zone only. Zero on a Channel with no Sending window. */
  singleZone: int32;

  /** The revenue of the Orders credited to clicks of the Step's messages over its tracked messages,
   * over every version that had the Step (ADR 0191): every Automation credit names its Step, so the
   * Steps' amounts and tracked messages add up to the automation's `revenuePerRecipient` */
  revenuePerRecipient: RevenuePerRecipient;
}

/** The messages one version's send Step sent */
model AutomationVersionStepFigures {
  /** The version's number */
  version: int32;

  /** The Step's id */
  stepId: StepId;

  /** Delivery and engagement on the Step's Channel in this sending version */
  figures: AutomationChannelFigures;

  /** Messages the provider accepted */
  sent: int32;

  /** Tracked messages a person clicked, each once; over `revenuePerRecipient.trackedMessages` it
   * is the Step's click rate */
  clicked: int32;

  /** Each Result after a click of these messages (ADR 0404): its rate is over the same tracked
   * messages as the click rate */
  @maxItems(20)
  workspaceResults: WorkspaceResultNamedFigure[];

  /** Messages handed to the provider whose answer never came, as in AutomationStepFigures */
  unconfirmed: int32;

  /** Messages skipped, as in AutomationStepFigures */
  skipped: int32;

  /** The skipped messages by Skipped reason, as in AutomationStepFigures */
  skippedByReason: SkippedReasonCount[];

  /** The active enrollments of the version standing on the Step whose send waits now, by cause, as
   * in AutomationStepFigures */
  waitingByCause: DeferralCauseCount[];

  /** Messages sent whose Sending window judged them by a single time zone, as in
   * AutomationStepFigures */
  singleZone: int32;

  /** The revenue of the Orders credited to clicks of the version's Step's messages over its
   * tracked messages, as in AutomationStepFigures */
  revenuePerRecipient: RevenuePerRecipient;
}

/** One period of an automation's results, shared by the report's current and previous period */
const automationPeriodResultsExample: AutomationPeriodResults = #{
  entered: 40,
  completed: 30,
  goalReached: 5,
  exited: 3,
  failed: 2,
  from: "2026-02-12",
  to: "2026-03-13",
  contacts: 40,
  skipped: #{
    cycle: 0,
    activeEnrollment: 1,
    once: 2,
    cooldown: 0,
    noEnrollmentKey: 0,
    enrollmentCeiling: 0,
    missed: 0,
    sendLocked: 0,
  },
  averageDurationSeconds: 86400,
  revenue: #{ reportingCurrency: "USD", orders: 6, amount: "294.00" },
  revenuePerRecipient: #{
    reportingCurrency: "USD",
    amount: "294.00",
    trackedMessages: 60,
    value: 4.9,
    creditClosesAt: null,
  },
};

/** The version of an automation that waits an hour after a contact is created and then tags it */
const automationVersionExample: AutomationVersion = #{
  number: 1,
  trigger: #{
    kind: "event",
    selection: #{
      kind: "system",
      action: AutomationStartAction.contactCreated,
    },
    entryPolicy: EntryPolicy.once,
    cooldownHours: 1,
    enrollmentKey: "",
  },
  exitEvents: #[],
  goalEvent: null,
  steps: #{
    id: "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    steps: #[
      #{
        id: "1b4e28ba-2fa1-11d2-883f-0016d3cca427",
        type: "wait",
        seconds: 3600,
      },
      #{
        id: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
        type: "apply_tag",
        tag: "welcomed",
      }
    ],
  },
};

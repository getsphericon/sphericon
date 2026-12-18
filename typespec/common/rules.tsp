// The Rule models /site and /api show and take the same way: its Actions, versions, write bodies,
// dry run and firings.

import "./segments.tsp";
import "./signing-secret.tsp";

namespace Sphericon;

/** Whether a Rule acts: active reacts to Events, inactive acts on nothing. Which version is live is the
 * live and draft of the Rule, not this state. */
enum RuleActivityState {
  active,
  inactive,
}

/** Kind of Rule action */
enum RuleActionType {
  apply_tag,
  remove_tag,
  enroll,
  http,
  notify,
  set_field,
  record_opt_out,
}

// The Actions of a Rule are a union by `type` (ADR 0125). Each member is one model, and a Step of
// an Automation takes the same body by spreading it beside its id (`NotifyStep`, `EnrollStep`), so
// a Notify or an Enroll reads the same in a Rule and in an Automation. A Rule has no id on its
// Actions but an http Action's, which names it across the Rule's versions.

/** An Action that applies a Tag to the Contact */
model ApplyTagAction {
  type: "apply_tag";

  /** The Tag's name */
  tag: string;
}

/** An Action that applies a Tag, as a request writes it */
model ApplyTagActionInput {
  type: "apply_tag";

  /** The Tag's name, trimmed: a name blank once trimmed is refused */
  tag: string;
}

/** An Action that removes a Tag from the Contact */
model RemoveTagAction {
  type: "remove_tag";

  /** The Tag's name */
  tag: string;
}

/** An Action that removes a Tag, as a request writes it */
model RemoveTagActionInput {
  type: "remove_tag";

  /** The Tag's name, trimmed: a name blank once trimmed is refused */
  tag: string;
}

/** An Action that enrolls the Contact in an Automation's live version, once ever */
model EnrollAction {
  type: "enroll";

  /** The Automation to enroll the Contact in */
  automationId: EntityId;
}

/** An Action that enrolls the Contact in an Automation, as a request writes it */
model EnrollActionInput is EnrollAction;

/** An Action that mails chosen Members of the Workspace a Notice about the Contact, from the
 * System sender, in a fixed frame that names the Rule, the Contact and links to the Contact. The
 * recipients are Memberships, never addresses: a Member who left the Workspace stops getting it.
 * Over the Workspace's hourly cap, with no Member left, with no System sender or with a text that
 * cannot be rendered with the Contact's data, the Action is skipped, with `notify_cap`,
 * `no_members`, `no_system_sender` or `render_failed`. */
model NotifyAction {
  type: "notify";

  /** The Memberships to mail, one to ten, as saved: one of a Member who left is still listed */
  membershipIds: EntityId[];

  /** The author's text, Liquid in plain text that names the Contact's fields and `event` */
  @untrusted
  text: string;
}

/** An Action that notifies Members, as a request writes it */
model NotifyActionInput {
  type: "notify";

  /** The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. A
   * Membership that is not the Workspace's is refused, so a draft naming a Member who left must
   * drop them before it is saved again. */
  @minItems(1)
  @maxItems(10)
  membershipIds: EntityId[];

  /** The author's text, Liquid in plain text, at most 1,000 characters: it names the Contact's
   * fields and `event` (`event.action`, `event.properties.<key>`). A text that does not parse is
   * refused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and never
   * a link. */
  @maxLength(1000)
  text: string;
}

/** A Set field's literal: a JSON value the Custom field's type reads. A boolean field reads a
 * boolean, a number field a number, a string field a string and a datetime field a string in an
 * ISO form; a value of another type, an object, a list and null are refused on save. */
model SetFieldLiteral {
  kind: "literal";

  /** The value to write, as the author saved it */
  @untrusted
  value: unknown;
}

/** A Set field's literal, as a request writes it */
model SetFieldLiteralInput {
  kind: "literal";

  /** The value to write: a JSON value the Custom field's type reads, with no coercion (`"42"` is
   * no number) */
  value: unknown;
}

/** A Set field that removes the Custom field's value from the Contact */
model SetFieldClear {
  kind: "clear";
}

/** A Set field that removes the value, as a request writes it */
model SetFieldClearInput is SetFieldClear;

/** A Set field that copies one property of an Event: whose it is in `subject`, its key in a field
 * of its own, so a key holding a dot is one key. A Rule admits only the Event it fired on. Where
 * the Event lacks the property, the Action is skipped with `no_property`; where the Custom
 * field's type does not read the value, with `type_mismatch`; where the field is gone from the
 * catalogue, with `no_field`. */
model SetFieldProperty {
  kind: "property";

  /** Whose property it is */
  subject: RulePropertySource;

  /** The property's key */
  key: string;
}

/** A Set field that copies one property of an Event, as a request writes it */
model SetFieldPropertyInput {
  kind: "property";

  /** Whose property it is: a Rule admits only `trigger`, the Event it fired on */
  subject: RulePropertySourceInput;

  /** The property's key */
  key: string;
}

/** What a Set field writes, by `kind`: a literal, nothing (a clear) or a copy of one property of an Event */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SetFieldValue {
  literal: SetFieldLiteral,
  clear: SetFieldClear,
  property: SetFieldProperty,
}

/** What a Set field writes, by `kind`, as a request writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SetFieldValueInput {
  literal: SetFieldLiteralInput,
  clear: SetFieldClearInput,
  property: SetFieldPropertyInput,
}

/** An Action that gives one Custom field of the Contact a value, or clears it. It never creates a
 * Custom field and never writes a core attribute. */
model SetFieldAction {
  type: "set_field";

  /** The Custom field's key, one of the Workspace's catalogue */
  field: string;

  /** What it writes */
  value: SetFieldValue;
}

/** An Action that sets a Custom field, as a request writes it. A key the catalogue has no field
 * of, and a literal the field's type does not read, are refused. */
model SetFieldActionInput {
  type: "set_field";

  /** The Custom field's key, one of the Workspace's catalogue */
  field: string;

  /** What it writes */
  value: SetFieldValueInput;
}

/** An Action that records an Unsubscribe of the Contact's own Destination on a Channel from a Sending source (ADR 0277), exactly as an opt-out by any other route does: covered email sends are skipped, a Confirmation that `everything` withdraws is withdrawn, and the same Events follow. Its `via` is `action`. A Contact with no Destination on the Channel is skipped with `no_destination`; an opt-out that already stands succeeds and changes nothing. There is no Action that lifts an opt-out, and the Event it records fires no Rule. */
model RecordOptOutAction {
  type: "record_opt_out";

  /** The Channel whose Destination opts out; on Telegram the opt-out covers every bot of the Workspace, as one by any route does */
  channel: ChannelStateChannel;

  /** What the Contact leaves */
  sendingSource: SendingSource;
}

/** An Action that records an opt-out, as a request writes it. It is checked when saved as the API's create of an Unsubscribe is: `sms` and `telegram` take `everything` only, `email` takes `everything`, `broadcasts`, or an Automation or a Topic of the Workspace, archived or not. */
model RecordOptOutActionInput {
  type: "record_opt_out";

  /** The Channel whose Destination opts out */
  channel: ChannelStateChannel;

  /** What the Contact leaves */
  sendingSource: SendingSourceInput;
}

/** An Action that POSTs a JSON body to a URL (ADR 0039). Its URL, header values and signing secret
 * are secrets: never read back. */
model HttpAction {
  type: "http";

  /** Action id. Send it back on edit so the Action keeps its secrets. */
  id: string;

  /** Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped */
  body: string;

  /** The request headers, only the names are returned */
  headers: AutomationHttpHeader[];

  /** Whether a signing secret is stored */
  hasSecret: boolean;
}

/** An Action that POSTs a JSON body to a URL, as a request writes it */
model HttpActionInput {
  type: "http";

  /** Action id. Assigned on save; send it back on edit so the Action keeps its secrets. */
  id?: string;

  /** URL to POST to. A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https. */
  url?: string;

  /** Up to 5 request headers */
  @maxItems(5)
  headers?: AutomationHttpHeaderInput[];

  /** Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON */
  body?: string;

  /** Signing secret: when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret. */
  secret?: SigningSecret;

  /** Remove the signing secret on save */
  clearSecret?: boolean;
}

/** One Action of a Rule, run in order when the Rule fires, by `type` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union RuleAction {
  apply_tag: ApplyTagAction,
  remove_tag: RemoveTagAction,
  enroll: EnrollAction,
  http: HttpAction,
  notify: NotifyAction,
  set_field: SetFieldAction,
  record_opt_out: RecordOptOutAction,
}

// The action a request sends is closed at every depth, the one a response returns stays open (ADR
// 0148): one shape, two models.

/** One Action of a Rule, by `type`, as a request writes it. A field of another kind is refused. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union RuleActionInput {
  apply_tag: ApplyTagActionInput,
  remove_tag: RemoveTagActionInput,
  enroll: EnrollActionInput,
  http: HttpActionInput,
  notify: NotifyActionInput,
  set_field: SetFieldActionInput,
  record_opt_out: RecordOptOutActionInput,
}

/** An available System action that can fire a Rule on at least one Channel. */
enum RuleTriggerAction {
  `automation.completed`,
  `automation.enrolled`,
  `automation.exited`,
  `automation.goal_reached`,
  `contact.created`,
  `contact.field_changed`,
  `contact.tagged`,
  `contact.untagged`,
  `email.clicked`,
  `email.engagement_tracking_denied`,
  `email.engagement_tracking_granted`,
  `email.opened`,
  `email.resubscribed`,
  `email.unsubscribed`,
  `marketing.confirmed`,
  `onsite_form.submitted`,
  `sms.clicked`,
  `sms.confirmed`,
  `sms.delivered`,
  `sms.engagement_tracking_denied`,
  `sms.engagement_tracking_granted`,
  `sms.received`,
  `sms.undelivered`,
  `sms.unsubscribed`,
  `telegram.bound`,
  `telegram.clicked`,
  `telegram.engagement_tracking_denied`,
  `telegram.engagement_tracking_granted`,
  `telegram.received`,
  `telegram.resubscribed`,
  `telegram.unbound`,
  `telegram.unsubscribed`,
}

/** A System Event chosen to fire a Rule. Omitted Channels select all applicable Channels. */
model RuleSystemEventSelection {
  kind: "system";
  action: RuleTriggerAction;
  channels?: ChannelStateChannel[];
}

/** A System Event selection, as a request writes it. */
model RuleSystemEventSelectionInput is RuleSystemEventSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union RuleEventSelection {
  system: RuleSystemEventSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union RuleEventSelectionInput {
  system: RuleSystemEventSelectionInput,
  customer: CustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

/** One Event that can fire a Rule. Its filter applies to the properties of that occurrence. */
model RuleTriggerEvent {
  selection: RuleEventSelection;
  filter?: EventFilter;
}

/** One Event that can fire a Rule, as a request writes it. */
model RuleTriggerEventInput {
  selection: RuleEventSelectionInput;
  filter?: EventFilterInput;
}

/** One version of a Rule's definition (ADR 0065): its Trigger events, Condition and Actions */
model RuleVersion {
  /** 1 for the first version, plus one per version after it */
  number: int32;

  /** The Event actions that make the Rule fire; any one of them does */
  triggerEvents: RuleTriggerEvent[];

  /** The Contact must match this condition for the Rule to fire; an empty group matches every Contact */
  condition: RuleCondition;

  /** The Rule's ordered Actions */
  actions: RuleAction[];
}

/** How one Action of a Firing ended */
enum RuleActionStatus {
  succeeded,
  failed,
  skipped,
  pending,
}

/** What one Action did when a Rule fired */
model RuleActionResult {
  /** The Action's kind */
  type: RuleActionType;

  /** How it ended; a skipped Action is an expected outcome, not an error */
  status: RuleActionStatus;

  /** Why it failed or was skipped */
  @untrusted
  detail?: string;
}

/** Request body for creating a Rule: it is created inactive, with its definition as the draft */
@example(#{
  name: "Tag buyers",
  triggerEvents: #[
    #{ selection: #{ kind: "customer", action: "order.completed" } }
  ],
  actions: #[#{ type: "apply_tag", tag: "buyer" }],
})
model CreateRuleInput {
  name: Name;

  /** The Event actions that make the Rule fire; at least one */
  @minItems(1)
  triggerEvents: RuleTriggerEventInput[];

  condition?: RuleConditionInput;

  /** The Actions to run, in order */
  actions?: RuleActionInput[];
}

/** Request body for updating a Rule. The name is the Rule's own; the Trigger events, condition and Actions write the draft, and the ones left out keep the draft's, else the live version's. */
@example(#{ name: "Tag repeat buyers" })
model UpdateRuleInput {
  name?: Name;

  /** The Event actions that make the Rule fire; at least one */
  @minItems(1)
  triggerEvents?: RuleTriggerEventInput[];

  condition?: RuleConditionInput;

  /** The Actions to run, in order */
  actions?: RuleActionInput[];
}

/** Request body for dry-running a Rule on a stored Event */
@example(#{ eventId: "evt_01HZXB4D5E6F7G8H9J0K1M2N3P" })
model DryRunRuleInput {
  /** The stored Event to try the Rule on */
  eventId: EntityId;
}

/** Whether a stored Event would fire a Rule, and if not, why */
enum RuleDryRunOutcome {
  would_fire,
  not_triggered,
  no_contact,
  machine,
  backfill,
  condition_not_met,
}

/** One Action a Rule would run, described without running it */
model RuleDryRunAction {
  /** The Action's kind */
  type: string;

  /** One line saying what the Action would do */
  summary: string;
}

/** What a stored Event would do to a Rule. Nothing was written or run. */
@example(#{
  outcome: RuleDryRunOutcome.would_fire,
  actions: #[#{ type: "apply_tag", summary: "Apply the tag buyer" }],
})
model RuleDryRunResource {
  /** Whether the Rule would fire and, if not, why */
  outcome: RuleDryRunOutcome;

  /** The Actions that would run, in order; empty unless the Rule would fire */
  actions: RuleDryRunAction[];
}

/** One execution of a Rule for one Event, with what each Action did. Erased with the Contact. */
model RuleFiringResource {
  /** Unique identifier */
  id: EntityId;

  /** The Rule that fired */
  ruleId: EntityId;

  /** The Contact the Event was for */
  contactId: EntityId;

  /** The Trigger event: the action of the Event that fired the Rule */
  @untrusted
  action: string;

  /** The Event's source id: the same Event delivered twice fires a Rule once */
  @untrusted
  eventSourceId: string;

  /** One result per Action run so far, in the Rule's order */
  results: RuleActionResult[];

  /** When the last Action finished; absent while Actions are still to run */
  completedAt?: Timestamp;

  /** When the Rule fired */
  createdAt: Timestamp;
}

/** The version of a Rule that tags a Contact who bought something */
const ruleVersionExample: RuleVersion = #{
  number: 1,
  triggerEvents: #[
    #{ selection: #{ kind: "customer", action: "order.completed" } }
  ],
  condition: #{
    kind: "group",
    combinator: ConditionCombinator.and,
    entries: #[],
  },
  actions: #[#{ type: "apply_tag", tag: "buyer" }],
};

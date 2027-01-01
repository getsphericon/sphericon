using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * A request header of an http Action as the frontend reads it. Its value is a secret and is never
 * read back: it reads blank, which a write takes as the stored value of the header of this name.
 */
model SiteRuleHttpHeader {
  /** Header name. Content-Type, Content-Length, Host and the webhook-* headers are set by sphericon. */
  name: string;

  /** Header value: blank on a read, and a blank value written keeps the stored value of the header with this name */
  @secret
  value: string;
}

/** A request header of an http Action as the frontend writes it */
model SiteRuleHttpHeaderInput {
  /** Header name. Content-Type, Content-Length, Host and the webhook-* headers are set by sphericon. */
  name: string;

  /** Header value; blank keeps the stored value of the header with this name */
  @secret
  value: string;
}

/** How a set_field of the frontend gets its value, as the contract's `SetFieldValue` is discriminated */
enum SetFieldValueKind {
  literal,
  clear,
  property,
}

/**
 * One Action of a Rule as the frontend edits it (ADR 0206): one flat shape with the fields of every
 * kind, each as its input holds it. A write reads the fields of its `type` and ignores the others,
 * so an Action switched to another kind may carry what it held as the kind it was. The URL, the
 * header values and the signing secret are secrets: never read back, they read blank, and a blank
 * one written keeps the stored one of the Action with the same `id`; a URL with another scheme, host or
 * port asks for the header values and the signing secret again. Besides its kind, they are a
 * new Action's defaults.
 */
model SiteRuleActionFields {
  /** Action kind */
  type: RuleActionType;

  /** Tag name to apply to or remove from the Contact (apply_tag and remove_tag) */
  tag: string = "";

  /** Automation to enroll the Contact in, once ever (enroll); null while none is chosen */
  automationId: EntityId | null = null;

  /** The Memberships to mail (notify), one to ten of the Workspace's. A Membership that is not the Workspace's is refused on save, so a draft naming a Member who left must drop them first. */
  membershipIds: EntityId[] = #[];

  /** The author's text (notify): Liquid in plain text, at most 1,000 characters, naming the Contact's fields and `event`. A text that does not parse is refused. */
  @maxLength(1000)
  text: string = "";

  /** The Custom field to write (set_field): its key, one of the Workspace's catalogue */
  field: string = "";

  /** What a set_field writes: a literal, nothing, or a property of the Event the Rule fired on */
  valueKind: SetFieldValueKind = SetFieldValueKind.literal;

  /** The literal a set_field writes (set_field with a literal): a JSON value the field's type reads, absent while none is given */
  @untrusted
  literal?: unknown;

  /** The key of the property a set_field copies from the Event the Rule fired on (set_field with a property) */
  propertyKey: string = "";

  /** The Channel whose Destination opts out (record_opt_out) */
  optOutChannel: ChannelStateChannel = ChannelStateChannel.email;

  /** What the Contact leaves (record_opt_out): the kind of Sending source. `sms`, `telegram` and `whatsapp` take `everything` only. */
  optOutSourceKind: SendingSourceKind = SendingSourceKind.everything;

  /** The Automation an `automation` Sending source names (record_opt_out); null while none is chosen, and for any other kind */
  optOutAutomationId: EntityId | null = null;

  /** The Topic a `topic` Sending source names (record_opt_out), archived or not; null while none is chosen, and for any other kind */
  optOutTopicId: EntityId | null = null;

  /** Action id (http): assigned on save, blank before. An http Action written with the id it was read with keeps the secrets it leaves blank. */
  id: string = "";

  /** URL to POST to (http): up to 2 KiB, http or https. A secret: reads blank, and blank keeps the stored URL. */
  @secret
  url: string = "";

  /** Up to 5 request headers (http) */
  @maxItems(5)
  headers: SiteRuleHttpHeaderInput[] = #[];

  /** Liquid JSON request body (http): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON */
  body: string = "";

  /** Signing secret (http): when set, the request is signed with Standard Webhooks; a base64 key, optionally prefixed `whsec_`. Reads blank, and blank keeps the stored secret. */
  @secret
  secret: string = "";

  /** Remove the signing secret on save (http); false on a read */
  clearSecret: boolean = false;

  /** Whether a signing secret is stored (http); taken and ignored on a write */
  hasSecret: boolean = false;
}

/** One Action of a Rule as the frontend reads it: every field given */
@withoutDefaultValues
model SiteRuleAction {
  ...OmitProperties<SiteRuleActionFields, "headers">;

  /** Up to 5 request headers (http), each with its value blank */
  headers: SiteRuleHttpHeader[];
}

/** One Action of a Rule's update: every field given, as a read gives them */
@withoutDefaultValues
model SiteRuleActionEdit {
  ...SiteRuleActionFields;
}

/** One Action of a Rule as the frontend writes it: its kind, and the other fields, each left out taking its default */
model SiteRuleActionInput {
  ...PickProperties<SiteRuleActionFields, "type">;
  ...OptionalProperties<OmitProperties<SiteRuleActionFields, "type">>;
}

/**
 * The fields of a Rule the frontend edits (ADR 0203): its name, and the definition an edit writes to
 * its draft, with a new Rule's defaults.
 */
model SiteRuleFields {
  /** Rule name */
  name: Name = "";

  /** The Event actions that make the Rule fire; at least one */
  @minItems(1)
  triggerEvents: RuleTriggerEventInput[] = #[];

  /** The Contact must match this condition for the Rule to fire; an empty group matches every Contact, and a new Rule's left out is one. It has no declared default: the server's generator implements none for an object. */
  condition: RuleConditionInput;

  /** The Actions to run, in order */
  actions: SiteRuleActionInput[] = #[];
}

/** One version of a Rule's definition as the frontend reads it (ADR 0065) */
model SiteRuleVersion {
  /** 1 for the first version, plus one per version after it */
  number: int32;

  /** The Event actions that make the Rule fire; any one of them does */
  triggerEvents: RuleTriggerEvent[];

  /** The Contact must match this condition for the Rule to fire; an empty group matches every Contact */
  condition: RuleCondition;

  /** The Rule's ordered Actions */
  actions: SiteRuleAction[];
}

/** Request body for creating a rule from the frontend: the fields it edits, each from its default. It is created inactive, with its definition as the draft. */
model SiteCreateRuleInput {
  ...OptionalProperties<SiteRuleFields>;
}

/** Request body for updating a rule from the frontend: every field it edits, written whole (ADR 0203). The name is the Rule's own; the Trigger events, condition and Actions write the draft. The read's other members are taken and ignored (ADR 0206). */
@takesTheRead(SiteRuleResource)
@withoutDefaultValues
model SiteUpdateRuleInput {
  ...OmitProperties<SiteRuleFields, "actions">;

  /** The Actions to run, in order */
  actions: SiteRuleActionEdit[];
}

/** The fields of a Rule as the frontend reads them: its draft's definition, else its live version's */
@withoutDefaultValues
model SiteRuleFieldsAsIs {
  ...OmitProperties<SiteRuleFields, "triggerEvents" | "condition" | "actions">;

  /** The Event actions that make the Rule fire; any one of them does */
  triggerEvents: RuleTriggerEvent[];

  /** The Contact must match this condition for the Rule to fire; an empty group matches every Contact */
  condition: RuleCondition;

  /** The Actions to run, in order */
  actions: SiteRuleAction[];
}

/** The state a Rule is in, as the list shows it: draft until it is first published, then active or
 * inactive */
enum SiteRuleState {
  draft,
  active,
  inactive,
}

/** What the Rule list is ordered by */
enum SiteRulesSort {
  name,
  updatedAt,
}

/** Filter and order of the Rule list */
model SiteRulesListFilter {
  /** Keeps the Rules whose name contains this text, ignoring case */
  @query search?: string;

  /** Keeps the Rules in one of these states; every state when absent */
  @query(#{ explode: true }) state?: SiteRuleState[];

  /** What the list is ordered by; the default is the id, ascending (ADR 0342) */
  @query sort?: SiteRulesSort;

  /** The direction of the order; the default is asc by id or by name, desc, the newest first, by a time */
  @query direction?: SortDirection;
}

/** The review and its publication decision, read at the same revision. */
model SiteRuleDraftReview {
  ...RuleDraftReview;
  publicationDecision: SitePublicationDecision;
}

/** Rule resource used by the site UI: a stateless reaction to an Event. Its definition is versioned (ADR 0065): an edit writes the draft, and Publish makes it live. Created Rules are inactive. Its Trigger events, condition and Actions are the version an edit starts from: the draft's, else the live version's. */
@resource("rules")
@segment("rules")
@parentResource(SiteWorkspaceResource)
model SiteRuleResource {
  /** Unique identifier */
  @key("ruleId")
  id: EntityId;

  ...SiteRuleFieldsAsIs;

  /** Whether it acts: active reacts to Events, inactive acts on nothing */
  activityState: RuleActivityState;

  /** The publication action available for this saved version. */
  publicationDecision: SitePublicationDecision;

  /** What the Rule does now; null until it is first published */
  live: SiteRuleVersion | null;

  /** Unpublished changes, the one version above live; null when there are none */
  draft: SiteRuleVersion | null;

  /** When the Rule last became active by Publish. It acts only on Events recorded after it. */
  activatedAt: Timestamp | null;

  /** When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept. */
  discardedAt: Timestamp | null;

  /** When the Rule last fired. Read on the list only; null on any other answer and for a Rule that never fired */
  lastFiredAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): Publish names it; an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

@tag("Site Rules")
interface SiteRules
  extends WorkspaceCrud<
      SiteRuleResource,
      SiteCreateRuleInput,
      SiteUpdateRuleInput,
      #[],
      #[],
      #[],
      SiteRulesListFilter
    > {
  /** Publish a Rule: its draft becomes live, or with no draft its live version is resumed, and an inactive Rule becomes active and reacts to Events recorded from now on, never to past ones. 409 with neither draft nor live version. */
  @action("publish")
  @autoRoute
  @requiresPermissions(#[])
  publish(...ResourceParameters<SiteRuleResource>, @body body: RevisionInput):
    | SiteRuleResource
    | SiteErrorResponse;

  /** Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live. */
  @action("revert")
  @autoRoute
  @requiresPermissions(#[])
  revert(...ResourceParameters<SiteRuleResource>):
    | SiteRuleResource
    | SiteErrorResponse;

  /**
   * What publishing the Rule would approve (ADR 0132): every author of a change to its draft since it
   * was last published, the host of every HTTP Action URL the draft adds, and the revision that was
   * read on. Publish does not need it read, but it is refused as Publish would refuse the draft, with
   * the same problem and field (ADR 0203).
   */
  @action("review")
  @get
  @autoRoute
  @requiresPermissions(#[])
  review(...ResourceParameters<SiteRuleResource>):
    | SiteRuleDraftReview
    | SiteErrorResponse;

  /** Dry-run a Rule on a stored Event: whether it would fire and which Actions would run. Writes and runs nothing. */
  @effect("read")
  @action("firing-previews")
  @autoRoute
  @post
  @requiresPermissions(#[])
  createFiringPreview(
    ...ResourceParameters<SiteRuleResource>,
    @body body: DryRunRuleInput,
  ): RuleDryRunResource | SiteErrorResponse;

  /** Deactivate a Rule: it stops firing */
  @action("deactivate")
  @autoRoute
  @requiresPermissions(#[])
  deactivate(...ResourceParameters<SiteRuleResource>):
    | SiteRuleResource
    | SiteErrorResponse;
}

@tag("Site Rules")
namespace SiteRuleFirings {
  /** List a Rule's Firings, newest first */
  @list
  @get
  @requiresPermissions(#[])
  @action("firings")
  @autoRoute
  op list(
    ...ResourceParameters<SiteRuleResource>,
    ...PageQuery,

    /** Only Firings triggered by this Event action. */
    @query action?: string,

    /** Only Firings with a recorded Action whose name or type contains this text, ignoring case. */
    @query search?: string,
  ): Page<RuleFiringResource> | SiteErrorResponse;
}

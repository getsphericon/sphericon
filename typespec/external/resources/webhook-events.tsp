// The payloads a Webhook endpoint receives (ADR 0222): one model per event type, gathered in the
// WebhookEvent union by `type`. No operation answers them; they are in the contract so that a
// receiver can generate its types. TypeSpec emits no OpenAPI `webhooks` object: `mise run generate` writes it from the union
// (mise/scripts/generate-webhooks.ts, ADR 0345).

using TypeSpec.OpenAPI;

namespace Sphericon;

/** What made the change a delivery tells of (ADR 0421): the kinds of actor an Audit entry names, the
 * person themselves, and the credentials that act for a User. `WebhookChangeSource.kind` says what each
 * means */
enum WebhookChangeSourceKind {
  ...AuditActorKind,
  contact,
  personal_token,
  agent_connection,
}

/** What made the change a delivery tells of: whose request, page or message published the event. An event published later in answer to a change, by a Rule, an Automation or a background job, says `system` and not the source of the change it answers. A User or a staff member is never identified here. */
model WebhookChangeSource {
  /** The kind, an open enum (ADR 0345): `WebhookChangeSourceKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know. `contact`: the person themselves, known or not, by a page, a link, a form or a message to a bot. `user`: a User signed in to the app. `api_token`: a request with an API token of the Workspace. `organization_token`: a request with an Organization token. `personal_token`: a request with a Personal token. `agent_connection`: a request through an Agent connection. `staff`: the platform's own staff. `system`: the app (a Rule, an Automation, a background job), or a provider or another connected service that reported it. */
  @extension("x-open-enum", "WebhookChangeSourceKind")
  kind: string;

  /** The API token of an `api_token` change, by its id: a receiver that writes with the token knows its own changes by it. Null for every other kind */
  apiTokenId: EntityId | null;
}

/** One delivery to a Webhook endpoint, of the event type `Type` with its `Data`. The body is signed by the Standard Webhooks scheme (`webhook-id`, `webhook-timestamp`, `webhook-signature`); route a delivery by its `type`. */
model WebhookEventOf<Type extends string, Data> {
  /** The delivery's id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too. */
  id: string;

  /** The event type: a System event's action, an operational subscription, or a customer's own action */
  type: Type;

  /** When the event happened */
  occurredAt: Timestamp;

  /** The Workspace the event belongs to */
  workspaceId: EntityId;

  /** The subject the Event names (an email address or the customer's subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change) */
  subject: string | null;

  /** The Contact the event is about; null for an anonymous Event and for an event about no Contact */
  contactId: EntityId | null;

  /** What made the change; a Redelivery sends the source the first delivery had */
  changeSource: WebhookChangeSource;

  /** What happened, shaped by `type` */
  data: Data;
}

/** The version and the Step of the Automation message an Event is about */
model WebhookAutomationStep {
  /** The Automation's version, by its number */
  version: int32;

  /** The Step's id, the same in every version */
  stepId: string;
}

/** The data of `contact.created` */
model ContactCreatedWebhookData {
  contactId: EntityId;

  /** The Contact's email address */
  email: string;

  /** How the Contact first came to exist. */
  createdVia: ContactCreatedVia;
}

/** The data of `contact.erased` (ADR 0021): the person's keys, so the receiver erases its own copies */
model ContactErasedWebhookData {
  /** The erased Contact's subject id, or its id when it had none */
  subjectId: string;

  /** What the request named the person by */
  identifierKind: ErasureIdentifierKind;

  /** Who requested the Erasure */
  requesterKind: ErasureRequesterKind;

  /** The User or API token that requested it */
  requesterId: EntityId;

  /** The erased Contact's id, which points at nothing any more; null when no Contact matched */
  contactId: EntityId | null;

  /** The anonymous devices erased with the person, each with the namespace its id is in */
  visitors: ErasedVisitor[];

  /** SHA-256 (hex) of the lowercased email address; null when there was none */
  emailHash: string | null;

  /** SHA-256 (hex) of the phone number; null when there was none */
  phoneHash: string | null;
}

/** The part of the product that asked for a send: the kind of its Outbound message, or a Test send */
enum MessageSurface {
  ...CapturedMessageSurface,
  preference,
}

/** The data of `email.opened`, which `email.unsubscribed` extends */
model EmailEngagementWebhookData {
  /** When the provider or the tracker observed it; null when it was not observed apart from the event */
  observedAt: Timestamp | null;

  contactId: EntityId | null;

  /** The address the email went to */
  email: string;

  /** The Broadcast the email came from; null for any other email */
  broadcastId: EntityId | null;

  /** The Automation the email came from; null for any other email */
  automationId: EntityId | null;

  /** The Automation message's version and Step; null for any other email */
  automationStep: WebhookAutomationStep | null;

  /** The Message the event is about */
  outboundMessageId: EntityId | null;

  /** The provider's id of the message */
  providerMessageId: string | null;

  /** The link of a click; null for any other event */
  url: string | null;

  /** Whether software, not the person, opened or clicked */
  machine: boolean;

  /** The surface that sent the email */
  surface: MessageSurface | null;

  /** The kind of the Sending source the email was sent under */
  sendingSource: SendingSourceKind | null;

  /** The Sending domain the email was sent from */
  sendingDomain: string | null;

  /** Whether the email went to a sender that delivers nowhere outside (a Test inbox) */
  captured: boolean;

  /** How the person unsubscribed, on `email.unsubscribed`; null on every other event */
  via: OptOutVia | null;
}

/** The data of `email.unsubscribed`: an email's data, which names the Topic when the address left one (ADR 0276). `sendingSource` is then `topic`, and `broadcastId` and `automationId` go on naming the message whose link was used, when there was one */
model EmailUnsubscribedWebhookData {
  ...EmailEngagementWebhookData;

  /** The Topic of a `topic` Sending source; null on every other kind */
  topicId: EntityId | null;
}

/** The data of `email.delayed`, `email.dropped`, `email.bounced` and `email.complained` */
model EmailDeliveryWebhookData {
  /** When the provider observed it */
  observedAt: Timestamp | null;

  /** The Contact of the address; null when the address belongs to no Contact */
  contactId: EntityId | null;

  /** The address the email went to */
  email: string;

  /** The RFC 3463 status code of a bounce */
  statusCode: string | null;

  /** `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it */
  bounceKind: BounceKind | null;

  /** The provider that reported it, its id in the provider catalog */
  provider: string | null;

  /** The provider's short explanation of a bounce, delay or drop */
  reason: string | null;

  /** The provider's id of the message */
  providerMessageId: string | null;

  /** The Message the report was linked to */
  outboundMessageId: EntityId | null;

  broadcastId: EntityId | null;
  automationId: EntityId | null;

  /** The surface that sent the email */
  surface: MessageSurface | null;

  sendingSource: SendingSourceKind | null;

  /** The Sending domain the email was sent from */
  sendingDomain: string | null;

  /** Whether the email went to a sender that delivers nowhere outside (a Test inbox) */
  captured: boolean;
}

/** The data of `email.confirmed` (ADR 0013) */
model EmailConfirmedWebhookData {
  contactId: EntityId | null;

  /** The confirmed address */
  email: string;

  provenance: ConfirmationProvenance;

  /** The confirming client's address, on a double opt-in */
  ip: string | null;

  /** The wording the person was shown, on an imported Confirmation */
  wording: string | null;

  /** Where the consent was collected, on an imported Confirmation */
  source: string | null;

  /** The brand the person agreed to hear from, on an imported Confirmation */
  brand: string | null;
}

/** The data of `email.verified` (ADR 0428) */
model EmailVerifiedWebhookData {
  contactId: EntityId;

  /** The verified address */
  email: string;

  /** How it was verified */
  via: EmailVerifiedVia;
}

/** The data of `sms.confirmed` (ADR 0077) */
model SmsConfirmedWebhookData {
  contactId: EntityId | null;

  /** Whether a keyword Confirmation also lifted an SMS opt-out. Null for imported and earlier proof. */
  liftedRefusal: boolean | null;

  /** The confirmed number in E.164 */
  phone: string;

  provenance: ConfirmationProvenance;

  /** The wording the person was shown, on an imported Confirmation */
  wording: string | null;

  /** Where the consent was collected, on an imported Confirmation */
  source: string | null;

  /** The brand the person agreed to hear from, on an imported Confirmation */
  brand: string | null;
}

/** The data of `whatsapp.confirmed` (ADR 0077) */
model WhatsappConfirmedWebhookData {
  contactId: EntityId | null;

  /** Whether a keyword Confirmation also lifted a WhatsApp opt-out. Null for imported and earlier proof. */
  liftedRefusal: boolean | null;

  /** The confirmed number in E.164 */
  phone: string;

  provenance: ConfirmationProvenance;

  /** The wording the person was shown, on an imported Confirmation */
  wording: string | null;

  /** Where the consent was collected, on an imported Confirmation */
  source: string | null;

  /** The brand the person agreed to hear from, on an imported Confirmation */
  brand: string | null;
}

/** The data of `whatsapp.unsubscribed` */
model WhatsappUnsubscribedWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The number that opted out, in E.164 */
  phone: string;

  /** How the person stopped */
  via: OptOutVia;

  /** The Sending source left: everything, but for one chosen on the Preference page */
  scope: OptOutWebhookScope;

  broadcastId: EntityId | null;
  automationId: EntityId | null;
}

/** The data of `whatsapp.received` */
model WhatsappReceivedWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The number the message came from, in E.164 */
  phone: string;

  integrationId: EntityId;

  /** The text, cut at 1 KiB */
  text: string;
}

/** The data of `whatsapp.read` */
model WhatsappReadWebhookData {
  observedAt: Timestamp | null;
  contactId: EntityId | null;
  email: string | null;
  destination: string | null;
  integrationId: EntityId;
  outboundMessageId: EntityId;
  providerMessageId: string | null;
  broadcastId: EntityId | null;
  automationId: EntityId | null;
  automationStep: WebhookAutomationStep | null;
  enrollmentId: EntityId | null;
  surface: MessageSurface | null;
  sendingSource: SendingSourceKind | null;
}

/** The data of `whatsapp.resubscribed` */
model WhatsappResubscribedWebhookData {
  /** The Sending source the person returned to */
  source: SendingSourceKind;

  automationId: EntityId | null;
  topicId: EntityId | null;
  contactId: EntityId;
  email: string | null;

  /** The number that returned, in E.164 */
  phone: string;

  /** How the person returned */
  via: string;

  observedAt: Timestamp;
}

/** The data of `whatsapp.number_changed` (ADR 0155) */
model WhatsappNumberChangedWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The number the person had before, in E.164: the Contact's, which keeps its consent */
  oldPhone: string;

  /** The number the person has now, in E.164; null when WhatsApp did not tell it */
  newPhone: string | null;

  observedAt: Timestamp;
}

/** An anonymous device with the namespace its id is in */
model ErasedVisitor {
  /** The visitor id */
  visitorId: string;

  /** Whose id it is: the tracker's or a customer data platform's */
  `namespace`: VisitorNamespace;
}

/** The data of a customer's own Event, whose `type` is its action */
model CustomerEventWebhookData {
  /** The Contact the Event resolved to; null for an anonymous Event */
  contactId: EntityId | null;

  /** The anonymous device the Event came from */
  visitorId: string | null;

  /** The namespace of that visitor id; null when the Event has no visitor */
  visitorNamespace: VisitorNamespace | null;

  /** The subject id the Event named */
  subjectId: string | null;

  email: string | null;
  phone: string | null;

  /** The Event's properties, as they were sent */
  properties: JsonObject;
}

/** The data of `contact.tagged` and `contact.untagged` */
model ContactTagWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The Tag's name */
  tag: string;
}

/** The data of `contact.field_changed` */
model ContactFieldChangedWebhookData {
  contactId: EntityId;
  email: string | null;
  ...ContactFieldEventProperties;
}

/** The Enrollment identity carried by its beginning and every terminal outcome. */
model EnrollmentWebhookData {
  contactId: EntityId;
  email: string | null;
  automationId: EntityId;
  ...EnrollmentIdentityProperties;
}

model EnrollmentCompletedWebhookData {
  ...EnrollmentWebhookData;
  ...EnrollmentTerminalProperties;
}

model EnrollmentGoalWebhookData {
  ...EnrollmentCompletedWebhookData;
  ...EnrollmentDecisionProperties;
}

model EnrollmentExitWebhookData {
  ...EnrollmentCompletedWebhookData;
  ...EnrollmentExitProperties;
}

model EnrollmentFailedWebhookData {
  ...EnrollmentCompletedWebhookData;
  ...EnrollmentFailedProperties;
}

/** The data of `telegram.bound` */
model TelegramBindingWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The Telegram bot's Integration */
  integrationId: EntityId;
}

/** The data of `telegram.unbound` */
model TelegramUnboundWebhookData {
  ...TelegramBindingWebhookData;

  /** Why the Contact lost the chat */
  via: TelegramUnboundVia;

  /** Set on `gone`, a machine observation (ADR 0301) */
  machine: boolean;
}

/** The data of `telegram.received`, a message from the person to the Workspace */
model TelegramReceivedWebhookData {
  contactId: EntityId;
  email: string | null;
  integrationId: EntityId;

  /** The message, cut at 1 KiB */
  text: string;
}

/** The data of `sms.received`, a message from the person to the Workspace */
model SmsReceivedWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The number the text came from, in E.164 */
  phone: string;

  integrationId: EntityId;

  /** The text, cut at 1 KiB */
  text: string;
}

/** The final outcome of one logical Outbound message. */
model MessageOutcomeWebhookData {
  automationStep: WebhookAutomationStep | null;
  enrollmentId: EntityId | null;
  channel: ChannelStateChannel;
  contactId: EntityId | null;
  email: string | null;
  destination: string | null;
  integrationId: EntityId | null;
  broadcastId: EntityId | null;
  automationId: EntityId | null;
  outboundMessageId: EntityId;
  surface: MessageSurface;
  sendingSource: SendingSourceKind | null;
  sendingDomain: string | null;
  providerMessageId: string | null;
  reason: MessageOutcomeReason | null;
  captured: boolean;
}

model MessageSentWebhookEvent is WebhookEventOf<
  "message.sent",
  MessageOutcomeWebhookData
>;

model MessageSkippedWebhookEvent is WebhookEventOf<
  "message.skipped",
  MessageOutcomeWebhookData
>;

model MessageFailedWebhookEvent is WebhookEventOf<
  "message.failed",
  MessageOutcomeWebhookData
>;

model MessageUnconfirmedWebhookEvent is WebhookEventOf<
  "message.unconfirmed",
  MessageOutcomeWebhookData
>;

model MessageSentWebhookData {
  contactId: EntityId;
  email: string | null;
  integrationId: EntityId | null;

  /** Where the message went: the number in E.164, the Telegram user id */
  destination: string;

  broadcastId: EntityId | null;
  automationId: EntityId | null;

  /** The Message */
  outboundMessageId: EntityId;

  /** The surface that sent the message */
  surface: MessageSurface | null;

  sendingSource: SendingSourceKind | null;
}

/** A delivery observation and the message references known when it was recorded. */
model MessageDeliveryWebhookData {
  automationStep: WebhookAutomationStep | null;
  enrollmentId: EntityId | null;
  providerMessageId: string | null;
  channel: MessageDeliveryChannel;
  observedAt: Timestamp | null;
  contactId: EntityId | null;
  email: string | null;
  destination: string | null;
  integrationId: EntityId | null;
  outboundMessageId: EntityId | null;
  broadcastId: EntityId | null;
  automationId: EntityId | null;
  surface: MessageSurface | null;
  sendingSource: SendingSourceKind | null;
  sendingDomain: string | null;
  reason: string | null;
  captured: boolean;

  /** The provider's code of an undelivered text */
  errorCode: string | null;
}

/** A tracked link visit correlated with its Outbound message. */
model MessageClickWebhookData {
  channel: ChannelStateChannel;
  email: string | null;
  enrollmentId: EntityId | null;
  surface: MessageSurface | null;
  sendingSource: SendingSourceKind | null;
  sendingDomain: string | null;
  providerMessageId: string | null;

  /** When the click was observed */
  observedAt: Timestamp | null;

  contactId: EntityId | null;

  /** Where the message went: an email address, a phone number in E.164, or a Telegram user ID */
  destination: string;

  integrationId: EntityId | null;

  /** The link's target */
  url: string;

  broadcastId: EntityId | null;
  automationId: EntityId | null;
  automationStep: WebhookAutomationStep | null;
  outboundMessageId: EntityId;

  /** Whether software, not the person, clicked */
  machine: boolean;
}

model MessageClickedWebhookEvent is WebhookEventOf<
  "message.clicked",
  MessageClickWebhookData
>;

/** The Sending source the Telegram user left. Chat and provider stops cover everything. */
model OptOutWebhookScope {
  kind: SendingSourceKind;

  /** The Automation of an `automation` scope; null on every other kind */
  automationId: EntityId | null;

  /** The Topic of a `topic` scope; null on every other kind */
  topicId: EntityId | null;
}

/** The data of `telegram.unsubscribed` */
model TelegramUnsubscribedWebhookData {
  scope: OptOutWebhookScope;
  contactId: EntityId;
  email: string | null;
  integrationId: EntityId | null;
  via: OptOutVia;
  broadcastId: EntityId | null;
  automationId: EntityId | null;
}

/** The data of `sms.unsubscribed` */
model SmsUnsubscribedWebhookData {
  contactId: EntityId;
  email: string | null;

  /** The number in E.164 */
  phone: string;

  via: OptOutVia;
  broadcastId: EntityId | null;
  automationId: EntityId | null;
}

/** The data of `email.resubscribed` (ADR 0013) */
model EmailResubscribedWebhookData {
  contactId: EntityId;
  email: string;

  /** The Sending source the address returned to */
  source: SendingSourceKind;

  /** The Automation of an `automation` source; null on every other kind */
  automationId: EntityId | null;

  /** The Topic of a `topic` source; null on every other kind */
  topicId: EntityId | null;

  /** How it returned: `confirmation`, `page` for the Preference page, `api` where the customer's server lifted an opt-out it recorded (ADR 0270), or `account` where a User of the Instance agreed to the operator's mailings again in their account settings (ADR 0231) */
  via: ConsentReturnVia;

  observedAt: Timestamp;
}

/** The data of `telegram.resubscribed` */
model TelegramResubscribedWebhookData {
  topicId: EntityId | null;
  contactId: EntityId;
  email: string | null;
  integrationId: EntityId | null;
  automationId: EntityId | null;

  /** The Sending source the person returned to */
  source: SendingSourceKind;

  /** How it returned, when the Event records the origin */
  via?: ConsentReturnVia;

  observedAt: Timestamp;
}

/** What a superseded consent observation saw */
enum ConsentObservation {
  stop,
  start,
  tracking_denied,
  tracking_granted,
}

/** The data of `contact.consent_superseded` */
model ConsentSupersededWebhookData {
  contactId: EntityId;
  email: string | null;
  phone: string | null;
  channel: EngagementTrackingChannel;
  observation: ConsentObservation;

  /** How the person stopped, on a stop */
  via: string | null;

  /** Who recorded it, on a tracking observation */
  provenance: string | null;

  integrationId: EntityId | null;
  observedAt: Timestamp;
}

/** A Sending source whose Unsubscribe was carried */
model CarriedSourceWebhookData {
  kind: SendingSourceKind;

  /** The Automation of an `automation` source; null on every other kind */
  automationId: EntityId | null;

  /** The Topic of a `topic` source; null on every other kind */
  topicId: EntityId | null;
}

/** The data of `contact.opt_outs_carried` */
model OptOutsCarriedWebhookData {
  contactId: EntityId;
  channel: EngagementTrackingChannel;

  /** The Contact's new address, on email */
  email: string | null;

  /** The Contact's new number, on sms and whatsapp */
  phone: string | null;

  /** The Sending sources whose Unsubscribes were carried to the new destination */
  sources: CarriedSourceWebhookData[];

  /** How they came: `address_change` */
  via: string;

  observedAt: Timestamp;
}

/** The data of `email.engagement_tracking_granted`, `email.engagement_tracking_denied` and their `sms.`, `telegram.` and `whatsapp.` siblings */
model EngagementTrackingWebhookData {
  contactId: EntityId | null;
  channel: EngagementTrackingChannel;

  /** The address, the number in E.164 or the Telegram user id */
  destination: string;

  provenance: EngagementTrackingProvenance;
  occurredAt: Timestamp;
}

/** The data of `audit.entry`: the entry as the Audit log shows it */
model AuditEntryWebhookData {
  actor: AuditActor;

  /** What the actor acted with; null for the system and a staff member */
  credential: AuditCredential | null;

  action: AuditAction;
  target: AuditTarget;

  /** Before/after of the changed fields; secrets appear as changed only */
  diff: JsonObject | null;

  requestId: string | null;
  ip: string | null;
  userAgent: string | null;
}

/** A customer's own Event: its `type` is the action the customer sent, never one of a System event's namespaces */
model CustomerWebhookEvent is WebhookEventOf<string, CustomerEventWebhookData>;

model OnsiteFormShownWebhookEvent is WebhookEventOf<
  "onsite_form.shown",
  CustomerEventWebhookData
>;
model OnsiteFormClosedWebhookEvent is WebhookEventOf<
  "onsite_form.closed",
  CustomerEventWebhookData
>;

model OnsiteFormClickedWebhookEvent is WebhookEventOf<
  "onsite_form.clicked",
  CustomerEventWebhookData
>;

model OnsiteFormSubmittedWebhookEvent is WebhookEventOf<
  "onsite_form.submitted",
  CustomerEventWebhookData
>;

model VisitStartedWebhookEvent is WebhookEventOf<
  "visit.started",
  CustomerEventWebhookData
>;

model ContactCreatedWebhookEvent is WebhookEventOf<
  "contact.created",
  ContactCreatedWebhookData
>;
model ContactMergedWebhookData {
  contactId: EntityId;
  mergedContactId: EntityId;
  userId: EntityId;
  droppedKeys: string[];
}

model ContactMergedWebhookEvent is WebhookEventOf<
  "contact.merged",
  ContactMergedWebhookData
>;
model ContactErasedWebhookEvent is WebhookEventOf<
  "contact.erased",
  ContactErasedWebhookData
>;
model EmailOpenedWebhookEvent is WebhookEventOf<
  "email.opened",
  EmailEngagementWebhookData
>;
model EmailUnsubscribedWebhookEvent is WebhookEventOf<
  "email.unsubscribed",
  EmailUnsubscribedWebhookData
>;
model MessageDeliveredWebhookEvent is WebhookEventOf<
  "message.delivered",
  MessageDeliveryWebhookData
>;
model EmailDelayedWebhookEvent is WebhookEventOf<
  "email.delayed",
  EmailDeliveryWebhookData
>;
model EmailDroppedWebhookEvent is WebhookEventOf<
  "email.dropped",
  EmailDeliveryWebhookData
>;
model EmailBouncedWebhookEvent is WebhookEventOf<
  "email.bounced",
  EmailDeliveryWebhookData
>;
model EmailComplainedWebhookEvent is WebhookEventOf<
  "email.complained",
  EmailDeliveryWebhookData
>;
model EmailConfirmedWebhookEvent is WebhookEventOf<
  "email.confirmed",
  EmailConfirmedWebhookData
>;
model EmailVerifiedWebhookEvent is WebhookEventOf<
  "email.verified",
  EmailVerifiedWebhookData
>;
model ContactTaggedWebhookEvent is WebhookEventOf<
  "contact.tagged",
  ContactTagWebhookData
>;
model ContactUntaggedWebhookEvent is WebhookEventOf<
  "contact.untagged",
  ContactTagWebhookData
>;
model ContactFieldChangedWebhookEvent is WebhookEventOf<
  "contact.field_changed",
  ContactFieldChangedWebhookData
>;
model AutomationEnrolledWebhookEvent is WebhookEventOf<
  "automation.enrolled",
  EnrollmentWebhookData
>;
model AutomationCompletedWebhookEvent is WebhookEventOf<
  "automation.completed",
  EnrollmentCompletedWebhookData
>;
model AutomationGoalReachedWebhookEvent is WebhookEventOf<
  "automation.goal_reached",
  EnrollmentGoalWebhookData
>;
model AutomationExitedWebhookEvent is WebhookEventOf<
  "automation.exited",
  EnrollmentExitWebhookData
>;
model AutomationFailedWebhookEvent is WebhookEventOf<
  "automation.failed",
  EnrollmentFailedWebhookData
>;
model TelegramBoundWebhookEvent is WebhookEventOf<
  "telegram.bound",
  TelegramBindingWebhookData
>;
model TelegramUnboundWebhookEvent is WebhookEventOf<
  "telegram.unbound",
  TelegramUnboundWebhookData
>;
model TelegramReceivedWebhookEvent is WebhookEventOf<
  "telegram.received",
  TelegramReceivedWebhookData
>;
model TelegramUnsubscribedWebhookEvent is WebhookEventOf<
  "telegram.unsubscribed",
  TelegramUnsubscribedWebhookData
>;
model TelegramResubscribedWebhookEvent is WebhookEventOf<
  "telegram.resubscribed",
  TelegramResubscribedWebhookData
>;
model SmsReceivedWebhookEvent is WebhookEventOf<
  "sms.received",
  SmsReceivedWebhookData
>;
model MessageUndeliveredWebhookEvent is WebhookEventOf<
  "message.undelivered",
  MessageDeliveryWebhookData
>;
model SmsConfirmedWebhookEvent is WebhookEventOf<
  "sms.confirmed",
  SmsConfirmedWebhookData
>;
model SmsUnsubscribedWebhookEvent is WebhookEventOf<
  "sms.unsubscribed",
  SmsUnsubscribedWebhookData
>;
model EmailEngagementTrackingGrantedWebhookEvent is WebhookEventOf<
  "email.engagement_tracking_granted",
  EngagementTrackingWebhookData
>;
model EmailEngagementTrackingDeniedWebhookEvent is WebhookEventOf<
  "email.engagement_tracking_denied",
  EngagementTrackingWebhookData
>;
model SmsEngagementTrackingGrantedWebhookEvent is WebhookEventOf<
  "sms.engagement_tracking_granted",
  EngagementTrackingWebhookData
>;
model SmsEngagementTrackingDeniedWebhookEvent is WebhookEventOf<
  "sms.engagement_tracking_denied",
  EngagementTrackingWebhookData
>;
model TelegramEngagementTrackingGrantedWebhookEvent is WebhookEventOf<
  "telegram.engagement_tracking_granted",
  EngagementTrackingWebhookData
>;
model TelegramEngagementTrackingDeniedWebhookEvent is WebhookEventOf<
  "telegram.engagement_tracking_denied",
  EngagementTrackingWebhookData
>;
model WhatsappConfirmedWebhookEvent is WebhookEventOf<
  "whatsapp.confirmed",
  WhatsappConfirmedWebhookData
>;
model WhatsappUnsubscribedWebhookEvent is WebhookEventOf<
  "whatsapp.unsubscribed",
  WhatsappUnsubscribedWebhookData
>;
model WhatsappReceivedWebhookEvent is WebhookEventOf<
  "whatsapp.received",
  WhatsappReceivedWebhookData
>;
model WhatsappReadWebhookEvent is WebhookEventOf<
  "whatsapp.read",
  WhatsappReadWebhookData
>;
model WhatsappResubscribedWebhookEvent is WebhookEventOf<
  "whatsapp.resubscribed",
  WhatsappResubscribedWebhookData
>;
model WhatsappNumberChangedWebhookEvent is WebhookEventOf<
  "whatsapp.number_changed",
  WhatsappNumberChangedWebhookData
>;
model WhatsappEngagementTrackingGrantedWebhookEvent is WebhookEventOf<
  "whatsapp.engagement_tracking_granted",
  EngagementTrackingWebhookData
>;
model WhatsappEngagementTrackingDeniedWebhookEvent is WebhookEventOf<
  "whatsapp.engagement_tracking_denied",
  EngagementTrackingWebhookData
>;
model EmailResubscribedWebhookEvent is WebhookEventOf<
  "email.resubscribed",
  EmailResubscribedWebhookData
>;
model ContactConsentSupersededWebhookEvent is WebhookEventOf<
  "contact.consent_superseded",
  ConsentSupersededWebhookData
>;
model ContactOptOutsCarriedWebhookEvent is WebhookEventOf<
  "contact.opt_outs_carried",
  OptOutsCarriedWebhookData
>;
model AuditEntryWebhookEvent is WebhookEventOf<
  "audit.entry",
  AuditEntryWebhookData
>;
/** An effective transition in the Workspace's Suppression registry. */
model SuppressionWebhookData {
  /** Shared by the addition and lift, including when the lift arrives first. */
  suppressionId: EntityId;

  channel: SuppressionChannel;
  reason: SuppressionReason;

  /** Who or what caused this transition. */
  origin: SuppressionOrigin;
}

model SuppressionAddedWebhookEvent is WebhookEventOf<
  "suppression.added",
  SuppressionWebhookData
>;
model SuppressionLiftedWebhookEvent is WebhookEventOf<
  "suppression.lifted",
  SuppressionWebhookData
>;

model AttentionOpenedWebhookEvent is WebhookEventOf<
  "needs_attention.opened",
  AttentionWebhookData
>;
model AttentionResolvedWebhookEvent is WebhookEventOf<
  "needs_attention.resolved",
  AttentionWebhookData
>;

/**
 * Every payload a Webhook endpoint receives, by its `type`. A `type` the mapping does not name is
 * a customer's own action (CustomerWebhookEvent). The set of types is open: a later release may
 * add one, and a receiver ignores a type it does not handle.
 */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "type" })
union WebhookEvent {
  `onsite_form.shown`: OnsiteFormShownWebhookEvent,
  `onsite_form.closed`: OnsiteFormClosedWebhookEvent,
  `onsite_form.clicked`: OnsiteFormClickedWebhookEvent,
  `onsite_form.submitted`: OnsiteFormSubmittedWebhookEvent,
  `visit.started`: VisitStartedWebhookEvent,
  `contact.created`: ContactCreatedWebhookEvent,
  `contact.merged`: ContactMergedWebhookEvent,
  `contact.erased`: ContactErasedWebhookEvent,
  `email.opened`: EmailOpenedWebhookEvent,
  `email.unsubscribed`: EmailUnsubscribedWebhookEvent,
  `message.clicked`: MessageClickedWebhookEvent,
  `message.sent`: MessageSentWebhookEvent,
  `message.skipped`: MessageSkippedWebhookEvent,
  `message.failed`: MessageFailedWebhookEvent,
  `message.unconfirmed`: MessageUnconfirmedWebhookEvent,
  `message.delivered`: MessageDeliveredWebhookEvent,
  `email.delayed`: EmailDelayedWebhookEvent,
  `email.dropped`: EmailDroppedWebhookEvent,
  `email.bounced`: EmailBouncedWebhookEvent,
  `email.complained`: EmailComplainedWebhookEvent,
  `email.confirmed`: EmailConfirmedWebhookEvent,
  `email.verified`: EmailVerifiedWebhookEvent,
  `contact.tagged`: ContactTaggedWebhookEvent,
  `contact.untagged`: ContactUntaggedWebhookEvent,
  `contact.field_changed`: ContactFieldChangedWebhookEvent,
  `automation.enrolled`: AutomationEnrolledWebhookEvent,
  `automation.completed`: AutomationCompletedWebhookEvent,
  `automation.goal_reached`: AutomationGoalReachedWebhookEvent,
  `automation.exited`: AutomationExitedWebhookEvent,
  `automation.failed`: AutomationFailedWebhookEvent,
  `telegram.bound`: TelegramBoundWebhookEvent,
  `telegram.unbound`: TelegramUnboundWebhookEvent,
  `telegram.received`: TelegramReceivedWebhookEvent,
  `telegram.unsubscribed`: TelegramUnsubscribedWebhookEvent,
  `telegram.resubscribed`: TelegramResubscribedWebhookEvent,
  `sms.received`: SmsReceivedWebhookEvent,
  `message.undelivered`: MessageUndeliveredWebhookEvent,
  `sms.confirmed`: SmsConfirmedWebhookEvent,
  `sms.unsubscribed`: SmsUnsubscribedWebhookEvent,
  `email.engagement_tracking_granted`: EmailEngagementTrackingGrantedWebhookEvent,
  `email.engagement_tracking_denied`: EmailEngagementTrackingDeniedWebhookEvent,
  `sms.engagement_tracking_granted`: SmsEngagementTrackingGrantedWebhookEvent,
  `sms.engagement_tracking_denied`: SmsEngagementTrackingDeniedWebhookEvent,
  `telegram.engagement_tracking_granted`: TelegramEngagementTrackingGrantedWebhookEvent,
  `telegram.engagement_tracking_denied`: TelegramEngagementTrackingDeniedWebhookEvent,
  `whatsapp.confirmed`: WhatsappConfirmedWebhookEvent,
  `whatsapp.unsubscribed`: WhatsappUnsubscribedWebhookEvent,
  `whatsapp.received`: WhatsappReceivedWebhookEvent,
  `whatsapp.read`: WhatsappReadWebhookEvent,
  `whatsapp.resubscribed`: WhatsappResubscribedWebhookEvent,
  `whatsapp.number_changed`: WhatsappNumberChangedWebhookEvent,
  `whatsapp.engagement_tracking_granted`: WhatsappEngagementTrackingGrantedWebhookEvent,
  `whatsapp.engagement_tracking_denied`: WhatsappEngagementTrackingDeniedWebhookEvent,
  `email.resubscribed`: EmailResubscribedWebhookEvent,
  `contact.consent_superseded`: ContactConsentSupersededWebhookEvent,
  `contact.opt_outs_carried`: ContactOptOutsCarriedWebhookEvent,
  `audit.entry`: AuditEntryWebhookEvent,
  `needs_attention.opened`: AttentionOpenedWebhookEvent,
  `needs_attention.resolved`: AttentionResolvedWebhookEvent,
  `suppression.added`: SuppressionAddedWebhookEvent,
  `suppression.lifted`: SuppressionLiftedWebhookEvent,
  CustomerWebhookEvent,
}

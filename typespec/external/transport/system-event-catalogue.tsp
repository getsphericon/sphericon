import "../../lib/system-event-policies.tsp";

namespace Sphericon;

/** A System action whose occurrences can be counted by a Condition. */
@systemEventSelection("count")
enum CountSystemEventAction {
  ...SystemEventAction,
}

/** The public details of a System event. The containing history row supplies identity and time. */
model SystemEventOf<Action extends SystemEventAction, Channel, Properties> {
  action: Action;
  channel: Channel;
  properties: Properties;

  /** True when Erasure has removed the identity and personal properties. */
  redacted?: boolean;
}

model ContactTagEventProperties {
  tag: string;
}

model ContactCreatedEventProperties {
  /** How the Contact first came to exist. */
  createdVia: ContactCreatedVia;
}

enum ContactCoreField {
  firstName,
  lastName,
  timeZone,
  country,
  locale,
  birthday,
  city,
  avatar,
}

enum ContactEventFieldKind {
  core,
  custom,
}

enum ContactFieldOperation {
  set,
  cleared,
}

/** The field reference is tagged by fieldKind. A change names exactly one core field or Custom field key. */
model ContactFieldEventProperties {
  fieldKind: ContactEventFieldKind;
  coreField?: ContactCoreField;
  customFieldKey?: string;
  operation: ContactFieldOperation;

  /** The new typed value of a set operation. Omitted for a clear. */
  newValue?: string | float64 | boolean;
}

/** What an Erasure request named the person by; `user_id` is the Instance erasing the Internal Contact of a deleted User */
enum ErasureIdentifierKind {
  email,
  visitor_id,
  contact_id,
  user_id,
  phone,
}

/** Who requested an Erasure */
enum ErasureRequesterKind {
  user,
  api_token,
}

model ContactErasedEventProperties {
  identifierKind: ErasureIdentifierKind;
  requesterKind: ErasureRequesterKind;
  requesterId: int64;
}

model ConfirmationEventProperties {
  provenance?: ConfirmationProvenance;
  wording?: string;
  source?: string;
  brand?: string;
}

model SmsConfirmationEventProperties {
  ...ConfirmationEventProperties;

  /** Whether the START that established consent also lifted an SMS opt-out */
  liftedRefusal?: boolean;
}

model WhatsappOptOutEventProperties {
  ...SmsOptOutEventProperties;
  scope: string;
}

model WhatsappReturnEventProperties {
  automationId?: int64;
  topicId?: int64;
  source: SendingSourceKind;
  via: string;
}

model WhatsappNumberChangeEventProperties {
  /** The number the person had before, in E.164 */
  @contactAddress
  oldPhone: string;

  /** The number the person has now, absent when WhatsApp did not tell it */
  @contactAddress
  newPhone?: string;
}

model WhatsappConfirmationEventProperties {
  ...ConfirmationEventProperties;

  /** Whether the START that established consent also lifted a WhatsApp opt-out */
  liftedRefusal?: boolean;
}

model EmailConfirmationEventProperties {
  ...ConfirmationEventProperties;
  ip?: string;
  via?: string;

  /** Present and true when recorded through a link of a Captured message: it counts only for sends that a Test inbox captures */
  captured?: boolean;
}

model EmailVerificationEventProperties {
  /** How the address was verified */
  via: EmailVerifiedVia;
}

model EnrollmentIdentityProperties {
  /** Matches the Enrollment across its beginning and terminal outcome. */
  enrollmentId: EntityId;

  /** The Automation version on which the Enrollment began. */
  automationVersion: int32;
}

model EnrollmentEventProperties {
  automationId: int64;
  ...EnrollmentIdentityProperties;
}

model EnrollmentTerminalProperties {
  /** The last Step reached, when applicable. */
  stepId?: StepId;
}

model EnrollmentDecisionProperties {
  /** The Event action that decided the exit or goal, when one did. */
  @untrusted
  decidingAction?: string;
}

model EnrollmentExitProperties {
  ...EnrollmentDecisionProperties;
  reason: EnrollmentExitReason;
}

model EnrollmentFailedProperties {
  failureKind: EnrollmentFailureKind;
}

model EnrollmentCompletedEventProperties {
  ...EnrollmentEventProperties;
  ...EnrollmentTerminalProperties;
}

model EnrollmentGoalEventProperties {
  ...EnrollmentCompletedEventProperties;
  ...EnrollmentDecisionProperties;
}

model EnrollmentExitEventProperties {
  ...EnrollmentCompletedEventProperties;
  ...EnrollmentExitProperties;
}

model EnrollmentFailedEventProperties {
  ...EnrollmentCompletedEventProperties;
  ...EnrollmentFailedProperties;
}

model BindingEventProperties {
  integrationId: int64;
}

/** Why a Contact lost a Telegram chat: the chat proved to be another Contact's by a start link (`moved`), or Telegram no longer reaches it, a deactivated user or a chat that does not exist (`gone`) */
enum TelegramUnboundVia {
  moved,
  gone,
}

model TelegramUnboundEventProperties {
  ...BindingEventProperties;
  via: TelegramUnboundVia;

  /** Set on `gone`, a machine observation (ADR 0301) */
  machine: boolean;
}

model InboundEventProperties {
  integrationId: int64;
  text: string;
}

model MessageReferenceEventProperties {
  broadcastId?: int64;
  automationId?: int64;
  outboundMessageId?: int64;
}

model AutomationMessageEventProperties {
  automationVersion?: int32;
  automationStepId?: string;
}

model EmailEngagementEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  url?: string;
  surface?: string;
  sendingSource?: string;
  sendingDomain?: string;
  providerMessageId?: string;
  captured?: boolean;
  machine?: boolean;
  via?: string;
}

/** The kind of a bounce: `sender` is a Sender rejection, the receiving side refusing the sender or the message rather than the address */
enum BounceKind {
  hard,
  soft,
  sender,
}

model DeliveryNoticeEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  enrollmentId?: int64;
  bounceKind?: BounceKind;
  statusCode?: string;
  provider?: string;
  sendingDomain?: string;
  providerMessageId?: string;
  surface?: string;
  sendingSource?: string;
  captured?: boolean;
}

model EmailDeliveryEventProperties {
  ...DeliveryNoticeEventProperties;

  /** What the provider or the receiving server answered, in its own words */
  @contactAddress
  reason?: string;
}

model EmailOptOutEventProperties {
  ...MessageReferenceEventProperties;
  scope?: string;
  sendingSource?: string;
  topicId?: int64;
  via?: string;
}

model ChannelSentEventProperties {
  ...MessageReferenceEventProperties;

  @contactAddress
  destination: string;

  integrationId?: int64;
  surface?: string;
  sendingSource?: string;
}

/** Channels whose providers report final delivery. */
enum MessageDeliveryChannel {
  email,
  sms,
  whatsapp,
}

model ChannelDeliveryEventProperties {
  channel: MessageDeliveryChannel;

  @contactAddress
  destination?: string;

  integrationId?: int64;
  errorCode?: string;
}

model MessageDeliveryEventProperties {
  ...EmailDeliveryEventProperties;
  ...ChannelDeliveryEventProperties;
}

model MessageUndeliveredEventProperties {
  ...DeliveryNoticeEventProperties;
  ...ChannelDeliveryEventProperties;

  /** What the provider's code says of the refusal, as one of a few words of ours */
  reason?: string;
}

@systemEvent(messageDeliveredPolicy)
model MessageDeliveredHistoryEvent is SystemEventOf<
  SystemEventAction.messageDelivered,
  MessageDeliveryChannel,
  MessageDeliveryEventProperties
>;

@systemEvent(messageUndeliveredPolicy)
model MessageUndeliveredHistoryEvent is SystemEventOf<
  SystemEventAction.messageUndelivered,
  "sms" | "whatsapp",
  MessageUndeliveredEventProperties
>;

model MessageClickEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  channel: ChannelStateChannel;
  url?: string;

  @contactAddress
  destination?: string;

  integrationId?: int64;
  enrollmentId?: int64;
  surface?: string;
  sendingSource?: string;
  sendingDomain?: string;
  providerMessageId?: string;
  machine: boolean;
}

@systemEvent(messageClickedPolicy)
model MessageClickedHistoryEvent is SystemEventOf<
  SystemEventAction.messageClicked,
  ChannelStateChannel,
  MessageClickEventProperties
>;

model SmsOptOutEventProperties {
  broadcastId?: int64;
  automationId?: int64;
  via: string;
}

model TelegramOptOutEventProperties {
  ...SmsOptOutEventProperties;

  @contactAddress
  destination: string;

  integrationId?: int64;
  scope?: string;
}

model EmailReturnEventProperties {
  source: SendingSourceKind;
  via: ConsentReturnVia;
  topicId?: int64;
  automationId?: int64;

  /** Present and true when recorded through a link of a Captured message: it counts only for sends that a Test inbox captures */
  captured?: boolean;
}

model TelegramReturnEventProperties {
  source: SendingSourceKind;
  via?: ConsentReturnVia;
  integrationId?: int64;

  @contactAddress
  destination: string;

  topicId?: int64;
  automationId?: int64;
}

model TrackingDecisionEventProperties {
  provenance: string;

  /** Present and true when recorded through a link of a Captured message: it counts only for sends that a Test inbox captures */
  captured?: boolean;
}

model SupersededConsentEventProperties {
  channel: ChannelStateChannel;
  observation: string;
  via?: string;
  provenance?: string;
  integrationId?: int64;
  scope?: string;
}

model CarriedOptOutSource {
  kind: string;
  automationId?: int64;
  topicId?: int64;
}

model CarriedOptOutsEventProperties {
  channel: ChannelStateChannel;
  via: string;
  sources: CarriedOptOutSource[];
}

model OnsiteFormEventProperties {
  formName?: string;
  version?: int32;
  step?: string;
  device?: string;
  formId: EntityId;
  versionId: EntityId;
}

/** Where a visit started and where it came from. An address is kept without its query, its fragment
 * and its credentials; of the query only the `utm_*` parameters and the click IDs below are kept,
 * each under its own name. A `utm_*` parameter not named here is in the row's `properties` alone. */
model VisitStartedEventProperties {
  /** The entry page: its scheme, host and path */
  url: string;

  /** The page the person came from: its scheme, host and path */
  referrer?: string;

  utm_source?: string;
  utm_medium?: string;
  utm_campaign?: string;
  utm_term?: string;
  utm_content?: string;
  utm_id?: string;
  gclid?: string;
  gbraid?: string;
  wbraid?: string;
  msclkid?: string;
  fbclid?: string;
  ttclid?: string;
}

enum MessageOutcomeReason {
  ...SkippedReason,
  invalid_content,
  provider_refused,
  settings_unusable,
  retries_exhausted,
  recipient_failed,
  provider_answer_unknown,
  lease_expired,
}

model MessageOutcomeEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  enrollmentId?: int64;
  channel?: ChannelStateChannel;

  @contactAddress
  destination?: string;

  integrationId?: int64;
  surface?: string;
  sendingSource?: string;
  sendingDomain?: string;
  providerMessageId?: string;
  captured?: boolean;
  reason?: MessageOutcomeReason;
}

@systemEvent(messageSentPolicy)
model MessageSentHistoryEvent is SystemEventOf<
  SystemEventAction.messageSent,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(messageSkippedPolicy)
model MessageSkippedHistoryEvent is SystemEventOf<
  SystemEventAction.messageSkipped,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(messageFailedPolicy)
model MessageFailedHistoryEvent is SystemEventOf<
  SystemEventAction.messageFailed,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(messageUnconfirmedPolicy)
model MessageUnconfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.messageUnconfirmed,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(onsiteFormShownPolicy)
model OnsiteFormShownHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormShown,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(onsiteFormClosedPolicy)
model OnsiteFormClosedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormClosed,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(onsiteFormClickedPolicy)
model OnsiteFormClickedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormClicked,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(onsiteFormSubmittedPolicy)
model OnsiteFormSubmittedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormSubmitted,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(visitStartedPolicy)
model VisitStartedHistoryEvent is SystemEventOf<
  SystemEventAction.visitStarted,
  null,
  VisitStartedEventProperties | null
>;

@systemEvent(contactCreatedPolicy)
model ContactCreatedHistoryEvent is SystemEventOf<
  SystemEventAction.contactCreated,
  null,
  ContactCreatedEventProperties | null
>;

model ContactMergedEventProperties {
  mergedContactId: string;
  userId: string;
  droppedKeys: string;
}

@systemEvent(contactMergedPolicy)
model ContactMergedHistoryEvent is SystemEventOf<
  SystemEventAction.contactMerged,
  null,
  ContactMergedEventProperties | null
>;

@systemEvent(contactErasedPolicy)
model ContactErasedHistoryEvent is SystemEventOf<
  SystemEventAction.contactErased,
  null,
  ContactErasedEventProperties | null
>;

@systemEvent(emailDelayedPolicy)
model EmailDelayedHistoryEvent is SystemEventOf<
  SystemEventAction.emailDelayed,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(emailDroppedPolicy)
model EmailDroppedHistoryEvent is SystemEventOf<
  SystemEventAction.emailDropped,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(emailOpenedPolicy)
model EmailOpenedHistoryEvent is SystemEventOf<
  SystemEventAction.emailOpened,
  "email",
  EmailEngagementEventProperties | null
>;

@systemEvent(emailUnsubscribedPolicy)
model EmailUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.emailUnsubscribed,
  "email",
  EmailOptOutEventProperties | null
>;

@systemEvent(emailBouncedPolicy)
model EmailBouncedHistoryEvent is SystemEventOf<
  SystemEventAction.emailBounced,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(emailComplainedPolicy)
model EmailComplainedHistoryEvent is SystemEventOf<
  SystemEventAction.emailComplained,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(emailConfirmedPolicy)
model EmailConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.emailConfirmed,
  "email",
  EmailConfirmationEventProperties | null
>;

@systemEvent(emailVerifiedPolicy)
model EmailVerifiedHistoryEvent is SystemEventOf<
  SystemEventAction.emailVerified,
  "email",
  EmailVerificationEventProperties | null
>;

@systemEvent(contactTaggedPolicy)
model ContactTaggedHistoryEvent is SystemEventOf<
  SystemEventAction.contactTagged,
  null,
  ContactTagEventProperties | null
>;

@systemEvent(contactUntaggedPolicy)
model ContactUntaggedHistoryEvent is SystemEventOf<
  SystemEventAction.contactUntagged,
  null,
  ContactTagEventProperties | null
>;

@systemEvent(contactFieldChangedPolicy)
model ContactFieldChangedHistoryEvent is SystemEventOf<
  SystemEventAction.contactFieldChanged,
  null,
  ContactFieldEventProperties | null
>;

@systemEvent(automationEnrolledPolicy)
model AutomationEnrolledHistoryEvent is SystemEventOf<
  SystemEventAction.automationEnrolled,
  null,
  EnrollmentEventProperties | null
>;

@systemEvent(automationCompletedPolicy)
model AutomationCompletedHistoryEvent is SystemEventOf<
  SystemEventAction.automationCompleted,
  null,
  EnrollmentCompletedEventProperties | null
>;

@systemEvent(automationGoalReachedPolicy)
model AutomationGoalReachedHistoryEvent is SystemEventOf<
  SystemEventAction.automationGoalReached,
  null,
  EnrollmentGoalEventProperties | null
>;

@systemEvent(automationExitedPolicy)
model AutomationExitedHistoryEvent is SystemEventOf<
  SystemEventAction.automationExited,
  null,
  EnrollmentExitEventProperties | null
>;

@systemEvent(automationFailedPolicy)
model AutomationFailedHistoryEvent is SystemEventOf<
  SystemEventAction.automationFailed,
  null,
  EnrollmentFailedEventProperties | null
>;

@systemEvent(telegramBoundPolicy)
model TelegramBoundHistoryEvent is SystemEventOf<
  SystemEventAction.telegramBound,
  "telegram",
  BindingEventProperties | null
>;

@systemEvent(telegramUnboundPolicy)
model TelegramUnboundHistoryEvent is SystemEventOf<
  SystemEventAction.telegramUnbound,
  "telegram",
  TelegramUnboundEventProperties | null
>;

@systemEvent(telegramReceivedPolicy)
model TelegramReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramReceived,
  "telegram",
  InboundEventProperties | null
>;

@systemEvent(telegramUnsubscribedPolicy)
model TelegramUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramUnsubscribed,
  "telegram",
  TelegramOptOutEventProperties | null
>;

@systemEvent(telegramResubscribedPolicy)
model TelegramResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramResubscribed,
  "telegram",
  TelegramReturnEventProperties | null
>;

@systemEvent(smsReceivedPolicy)
model SmsReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.smsReceived,
  "sms",
  InboundEventProperties | null
>;

@systemEvent(smsConfirmedPolicy)
model SmsConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.smsConfirmed,
  "sms",
  SmsConfirmationEventProperties | null
>;

@systemEvent(smsUnsubscribedPolicy)
model SmsUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.smsUnsubscribed,
  "sms",
  SmsOptOutEventProperties | null
>;

@systemEvent(whatsappReceivedPolicy)
model WhatsappReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappReceived,
  "whatsapp",
  InboundEventProperties | null
>;

model MessageReadEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  enrollmentId?: int64;

  @contactAddress
  destination?: string;

  integrationId?: int64;
  providerMessageId?: string;
  surface?: string;
  sendingSource?: string;
}

@systemEvent(whatsappReadPolicy)
model WhatsappReadHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappRead,
  "whatsapp",
  MessageReadEventProperties | null
>;

@systemEvent(whatsappConfirmedPolicy)
model WhatsappConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappConfirmed,
  "whatsapp",
  WhatsappConfirmationEventProperties | null
>;

@systemEvent(whatsappUnsubscribedPolicy)
model WhatsappUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappUnsubscribed,
  "whatsapp",
  WhatsappOptOutEventProperties | null
>;

@systemEvent(whatsappResubscribedPolicy)
model WhatsappResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappResubscribed,
  "whatsapp",
  WhatsappReturnEventProperties | null
>;

@systemEvent(whatsappNumberChangedPolicy)
model WhatsappNumberChangedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappNumberChanged,
  "whatsapp",
  WhatsappNumberChangeEventProperties | null
>;

@systemEvent(whatsappEngagementTrackingGrantedPolicy)
model WhatsappEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappEngagementTrackingGranted,
  "whatsapp",
  TrackingDecisionEventProperties | null
>;

@systemEvent(whatsappEngagementTrackingDeniedPolicy)
model WhatsappEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappEngagementTrackingDenied,
  "whatsapp",
  TrackingDecisionEventProperties | null
>;

@systemEvent(emailEngagementTrackingGrantedPolicy)
model EmailEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.emailEngagementTrackingGranted,
  "email",
  TrackingDecisionEventProperties | null
>;

@systemEvent(emailEngagementTrackingDeniedPolicy)
model EmailEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.emailEngagementTrackingDenied,
  "email",
  TrackingDecisionEventProperties | null
>;

@systemEvent(smsEngagementTrackingGrantedPolicy)
model SmsEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.smsEngagementTrackingGranted,
  "sms",
  TrackingDecisionEventProperties | null
>;

@systemEvent(smsEngagementTrackingDeniedPolicy)
model SmsEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.smsEngagementTrackingDenied,
  "sms",
  TrackingDecisionEventProperties | null
>;

@systemEvent(telegramEngagementTrackingGrantedPolicy)
model TelegramEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramEngagementTrackingGranted,
  "telegram",
  TrackingDecisionEventProperties | null
>;

@systemEvent(telegramEngagementTrackingDeniedPolicy)
model TelegramEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramEngagementTrackingDenied,
  "telegram",
  TrackingDecisionEventProperties | null
>;

@systemEvent(emailResubscribedPolicy)
model EmailResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.emailResubscribed,
  "email",
  EmailReturnEventProperties | null
>;

@systemEvent(contactConsentSupersededPolicy)
model ContactConsentSupersededHistoryEvent is SystemEventOf<
  SystemEventAction.contactConsentSuperseded,
  ChannelStateChannel | null,
  SupersededConsentEventProperties | null
>;

@systemEvent(contactOptOutsCarriedPolicy)
model ContactOptOutsCarriedHistoryEvent is SystemEventOf<
  SystemEventAction.contactOptOutsCarried,
  "email" | "sms" | "whatsapp",
  CarriedOptOutsEventProperties | null
>;

/** System events projected by an available producer. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "action" })
union SystemHistoryEvent {
  `onsite_form.shown`: OnsiteFormShownHistoryEvent,
  `onsite_form.closed`: OnsiteFormClosedHistoryEvent,
  `onsite_form.clicked`: OnsiteFormClickedHistoryEvent,
  `onsite_form.submitted`: OnsiteFormSubmittedHistoryEvent,
  `visit.started`: VisitStartedHistoryEvent,
  `contact.created`: ContactCreatedHistoryEvent,
  `contact.merged`: ContactMergedHistoryEvent,
  `contact.erased`: ContactErasedHistoryEvent,
  `message.clicked`: MessageClickedHistoryEvent,
  `message.sent`: MessageSentHistoryEvent,
  `message.skipped`: MessageSkippedHistoryEvent,
  `message.failed`: MessageFailedHistoryEvent,
  `message.unconfirmed`: MessageUnconfirmedHistoryEvent,
  `message.delivered`: MessageDeliveredHistoryEvent,
  `email.delayed`: EmailDelayedHistoryEvent,
  `email.dropped`: EmailDroppedHistoryEvent,
  `email.opened`: EmailOpenedHistoryEvent,
  `email.unsubscribed`: EmailUnsubscribedHistoryEvent,
  `email.bounced`: EmailBouncedHistoryEvent,
  `email.complained`: EmailComplainedHistoryEvent,
  `email.confirmed`: EmailConfirmedHistoryEvent,
  `email.verified`: EmailVerifiedHistoryEvent,
  `contact.tagged`: ContactTaggedHistoryEvent,
  `contact.untagged`: ContactUntaggedHistoryEvent,
  `contact.field_changed`: ContactFieldChangedHistoryEvent,
  `automation.enrolled`: AutomationEnrolledHistoryEvent,
  `automation.completed`: AutomationCompletedHistoryEvent,
  `automation.goal_reached`: AutomationGoalReachedHistoryEvent,
  `automation.exited`: AutomationExitedHistoryEvent,
  `automation.failed`: AutomationFailedHistoryEvent,
  `telegram.bound`: TelegramBoundHistoryEvent,
  `telegram.unbound`: TelegramUnboundHistoryEvent,
  `telegram.received`: TelegramReceivedHistoryEvent,
  `telegram.unsubscribed`: TelegramUnsubscribedHistoryEvent,
  `telegram.resubscribed`: TelegramResubscribedHistoryEvent,
  `sms.received`: SmsReceivedHistoryEvent,
  `message.undelivered`: MessageUndeliveredHistoryEvent,
  `sms.confirmed`: SmsConfirmedHistoryEvent,
  `sms.unsubscribed`: SmsUnsubscribedHistoryEvent,
  `email.engagement_tracking_granted`: EmailEngagementTrackingGrantedHistoryEvent,
  `email.engagement_tracking_denied`: EmailEngagementTrackingDeniedHistoryEvent,
  `sms.engagement_tracking_granted`: SmsEngagementTrackingGrantedHistoryEvent,
  `sms.engagement_tracking_denied`: SmsEngagementTrackingDeniedHistoryEvent,
  `telegram.engagement_tracking_granted`: TelegramEngagementTrackingGrantedHistoryEvent,
  `telegram.engagement_tracking_denied`: TelegramEngagementTrackingDeniedHistoryEvent,
  `whatsapp.received`: WhatsappReceivedHistoryEvent,
  `whatsapp.read`: WhatsappReadHistoryEvent,
  `whatsapp.confirmed`: WhatsappConfirmedHistoryEvent,
  `whatsapp.unsubscribed`: WhatsappUnsubscribedHistoryEvent,
  `whatsapp.resubscribed`: WhatsappResubscribedHistoryEvent,
  `whatsapp.number_changed`: WhatsappNumberChangedHistoryEvent,
  `whatsapp.engagement_tracking_granted`: WhatsappEngagementTrackingGrantedHistoryEvent,
  `whatsapp.engagement_tracking_denied`: WhatsappEngagementTrackingDeniedHistoryEvent,
  `email.resubscribed`: EmailResubscribedHistoryEvent,
  `contact.consent_superseded`: ContactConsentSupersededHistoryEvent,
  `contact.opt_outs_carried`: ContactOptOutsCarriedHistoryEvent,
}

/** A System action, optionally narrowed to specific Channels. */
model SystemEventSelection {
  kind: "system";
  action: SystemEventAction;
  channels?: ChannelStateChannel[];
}

/** A customer action in a customer-owned namespace. */
model CustomerEventSelection {
  kind: "customer";
  action: string;
}

/** A trusted activity Event written by the Instance. */
model InstanceActivityEventSelection {
  kind: "instanceActivity";
  action: InstanceActivityAction;
}

model CustomerEventSelectionInput is CustomerEventSelection;
model InstanceActivityEventSelectionInput is InstanceActivityEventSelection;

/** A deliberate choice of Event action. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventActionSelection {
  system: SystemEventSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

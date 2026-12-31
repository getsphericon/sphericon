// System actions and reserved namespaces of the Event bus.

namespace Sphericon;

/**
 * The namespaces of an Event's action that belong to Sphericon, each with its dot: /collect and
 * /api refuse a customer's action that starts with one, however it is cased or padded. It reserves
 * the whole namespace, not only the actions declared today, so a customer cannot impersonate a
 * System event added later; it is therefore declared here, not derived from `SystemEventAction`.
 */
enum ReservedActionPrefix {
  email: "email.",
  marketing: "marketing.",
  contact: "contact.",
  automation: "automation.",
  telegram: "telegram.",
  sms: "sms.",
  whatsapp: "whatsapp.",
  message: "message.",
  onsiteForm: "onsite_form.",
  visit: "visit.",
  audit: "audit.",
  needsAttention: "needs_attention.",
  suppression: "suppression.",
  instanceActivity: "instance_activity.",
}

/** The action of an Event that Sphericon records. */
enum SystemEventAction {
  /** An On-site form showed to a visitor. */
  onsiteFormShown: "onsite_form.shown",

  onsiteFormClosed: "onsite_form.closed",
  onsiteFormClicked: "onsite_form.clicked",
  onsiteFormSubmitted: "onsite_form.submitted",

  /** A visit to the website started: the person came to it, or came back. */
  visitStarted: "visit.started",

  /** A Contact was created */
  contactCreated: "contact.created",

  /** The Contact clicked a link in a message. */
  messageClicked: "message.clicked",

  /** A provider accepted the Outbound message. */
  messageSent: "message.sent",

  /** The Outbound message was finally skipped. */
  messageSkipped: "message.skipped",

  /** The Outbound message permanently failed. */
  messageFailed: "message.failed",

  /** The provider may have accepted the Outbound message. */
  messageUnconfirmed: "message.unconfirmed",

  /** The Channel reported delivery of the message. */
  messageDelivered: "message.delivered",

  /** The Channel reported that the message did not reach the recipient. */
  messageUndelivered: "message.undelivered",

  /** The recipient's server delayed an email */
  emailDelayed: "email.delayed",

  /** The provider dropped an email without sending it */
  emailDropped: "email.dropped",

  /** An email open is a weak signal. A machine open is flagged and kept, and contributes only to the machine open count. */
  emailOpened: "email.opened",

  /** The Contact unsubscribed from email */
  emailUnsubscribed: "email.unsubscribed",

  /** An email bounced: hard, soft, or a Sender rejection */
  emailBounced: "email.bounced",

  /** The Contact marked an email as spam */
  emailComplained: "email.complained",

  /** The Contact confirmed its email address for marketing */
  emailConfirmed: "email.confirmed",

  /** The Contact's email address became a Verified address */
  emailVerified: "email.verified",

  /** A Tag was applied to the Contact */
  contactTagged: "contact.tagged",

  /** A Tag was removed from the Contact */
  contactUntagged: "contact.untagged",

  /** A Custom field of the Contact changed */
  contactFieldChanged: "contact.field_changed",

  /** The Contact was enrolled in an Automation */
  automationEnrolled: "automation.enrolled",

  /** The Contact completed an Automation */
  automationCompleted: "automation.completed",

  /** The Contact reached an Automation's goal */
  automationGoalReached: "automation.goal_reached",

  /** The Contact left an Automation on an exit event */
  automationExited: "automation.exited",

  /** An Enrollment ended because its execution failed. */
  automationFailed: "automation.failed",

  /** A Telegram chat was bound to the Contact */
  telegramBound: "telegram.bound",

  /** A Telegram chat's binding moved away from the Contact */
  telegramUnbound: "telegram.unbound",

  /** A message from the person to the Workspace: the Contact wrote to a Telegram bot */
  telegramReceived: "telegram.received",

  /** The Contact stopped the Workspace's Telegram marketing */
  telegramUnsubscribed: "telegram.unsubscribed",

  /** The Contact returned to a Telegram source from the Preference page, or to the Channel by starting or unblocking a bot */
  telegramResubscribed: "telegram.resubscribed",

  /** A message from the person to the Workspace: the Contact texted an SMS Integration's sender */
  smsReceived: "sms.received",

  /** The Contact confirmed its phone number for SMS marketing */
  smsConfirmed: "sms.confirmed",

  /** The Contact's number opted out of the Workspace's SMS marketing */
  smsUnsubscribed: "sms.unsubscribed",

  /** The Contact sent a message to a WhatsApp Integration's number */
  whatsappReceived: "whatsapp.received",

  /** The person read a WhatsApp message; it is no open (ADR 0079) */
  whatsappRead: "whatsapp.read",

  /** The Contact's phone number holds a WhatsApp Confirmation (ADR 0077) */
  whatsappConfirmed: "whatsapp.confirmed",

  /** The Contact's number opted out of the Workspace's WhatsApp marketing */
  whatsappUnsubscribed: "whatsapp.unsubscribed",

  /** The Contact's number returned to the Workspace's WhatsApp marketing after an opt-out */
  whatsappResubscribed: "whatsapp.resubscribed",

  /** The person behind the Contact's WhatsApp number has another number or user id (ADR 0155) */
  whatsappNumberChanged: "whatsapp.number_changed",

  /** The Contact's WhatsApp number agreed to have its link clicks tracked */
  whatsappEngagementTrackingGranted: "whatsapp.engagement_tracking_granted",

  /** The Contact's WhatsApp number refused to have its link clicks tracked */
  whatsappEngagementTrackingDenied: "whatsapp.engagement_tracking_denied",

  /** The Contact's email address agreed to have its opens and clicks tracked */
  emailEngagementTrackingGranted: "email.engagement_tracking_granted",

  /** The Contact's email address refused to have its opens and clicks tracked */
  emailEngagementTrackingDenied: "email.engagement_tracking_denied",

  /** The Contact's phone number agreed to have its link clicks tracked */
  smsEngagementTrackingGranted: "sms.engagement_tracking_granted",

  /** The Contact's phone number refused to have its link clicks tracked */
  smsEngagementTrackingDenied: "sms.engagement_tracking_denied",

  /** The Contact's Telegram chat agreed to have its link clicks tracked */
  telegramEngagementTrackingGranted: "telegram.engagement_tracking_granted",

  /** The Contact's Telegram chat refused to have its link clicks tracked */
  telegramEngagementTrackingDenied: "telegram.engagement_tracking_denied",

  /** The Contact's email address returned to a Sending source it had left: to everything, by confirming a fresh confirmation link (ADR 0013), or to one source, from the Preference page (ADR 0121) or by the customer's server lifting an opt-out an API token recorded (ADR 0270). The Event's `source` and `via` say which */
  emailResubscribed: "email.resubscribed",

  /** A Member merged two Contacts */
  contactMerged: "contact.merged",

  /** A Contact was erased */
  contactErased: "contact.erased",

  /** A consent observation of the Contact occurred before the consent standing, and changed nothing */
  contactConsentSuperseded: "contact.consent_superseded",

  /** The Unsubscribes of the Contact's previous email or phone were recorded for the one that replaced it. It is not an unsubscribe: the person stopped nothing */
  contactOptOutsCarried: "contact.opt_outs_carried",
}

// Only the facts the core needs for matching and Erasure. Each API owns its history payload.
enum ChannelStateChannel {
  email,
  sms,
  telegram,
  whatsapp,
}
enum MessageDeliveryChannel {
  email,
  sms,
  whatsapp,
}

model SystemEventOf<Action extends SystemEventAction, Channel, Properties> {
  action: Action;
  channel: Channel;
  properties: Properties;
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
  MessageDeliveryEventProperties
>;

@systemEvent(messageClickedPolicy)
model MessageClickedHistoryEvent is SystemEventOf<
  SystemEventAction.messageClicked,
  ChannelStateChannel,
  MessageClickEventProperties
>;

@systemEvent(messageSentPolicy)
model MessageSentHistoryEvent is SystemEventOf<
  SystemEventAction.messageSent,
  ChannelStateChannel,
  MessageOutcomeEventProperties
>;

@systemEvent(messageSkippedPolicy)
model MessageSkippedHistoryEvent is SystemEventOf<
  SystemEventAction.messageSkipped,
  ChannelStateChannel,
  MessageOutcomeEventProperties
>;

@systemEvent(messageFailedPolicy)
model MessageFailedHistoryEvent is SystemEventOf<
  SystemEventAction.messageFailed,
  ChannelStateChannel,
  MessageOutcomeEventProperties
>;

@systemEvent(messageUnconfirmedPolicy)
model MessageUnconfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.messageUnconfirmed,
  ChannelStateChannel,
  MessageOutcomeEventProperties
>;

@systemEvent(onsiteFormShownPolicy)
model OnsiteFormShownHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormShown,
  null,
  OnsiteFormEventProperties
>;

@systemEvent(onsiteFormClosedPolicy)
model OnsiteFormClosedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormClosed,
  null,
  OnsiteFormEventProperties
>;

@systemEvent(onsiteFormClickedPolicy)
model OnsiteFormClickedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormClicked,
  null,
  OnsiteFormEventProperties
>;

@systemEvent(onsiteFormSubmittedPolicy)
model OnsiteFormSubmittedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormSubmitted,
  null,
  OnsiteFormEventProperties
>;

@systemEvent(visitStartedPolicy)
model VisitStartedHistoryEvent is SystemEventOf<
  SystemEventAction.visitStarted,
  null,
  VisitStartedEventProperties
>;

@systemEvent(contactCreatedPolicy)
model ContactCreatedHistoryEvent is SystemEventOf<
  SystemEventAction.contactCreated,
  null,
  ContactCreatedEventProperties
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
  ContactMergedEventProperties
>;

@systemEvent(contactErasedPolicy)
model ContactErasedHistoryEvent is SystemEventOf<
  SystemEventAction.contactErased,
  null,
  null
>;

@systemEvent(emailDelayedPolicy)
model EmailDelayedHistoryEvent is SystemEventOf<
  SystemEventAction.emailDelayed,
  "email",
  EmailDeliveryEventProperties
>;

@systemEvent(emailDroppedPolicy)
model EmailDroppedHistoryEvent is SystemEventOf<
  SystemEventAction.emailDropped,
  "email",
  EmailDeliveryEventProperties
>;

@systemEvent(emailOpenedPolicy)
model EmailOpenedHistoryEvent is SystemEventOf<
  SystemEventAction.emailOpened,
  "email",
  EmailEngagementEventProperties
>;

@systemEvent(emailUnsubscribedPolicy)
model EmailUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.emailUnsubscribed,
  "email",
  EmailOptOutEventProperties
>;

@systemEvent(emailBouncedPolicy)
model EmailBouncedHistoryEvent is SystemEventOf<
  SystemEventAction.emailBounced,
  "email",
  EmailDeliveryEventProperties
>;

@systemEvent(emailComplainedPolicy)
model EmailComplainedHistoryEvent is SystemEventOf<
  SystemEventAction.emailComplained,
  "email",
  EmailDeliveryEventProperties
>;

@systemEvent(emailConfirmedPolicy)
model EmailConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.emailConfirmed,
  "email",
  EmailConfirmationEventProperties
>;

@systemEvent(emailVerifiedPolicy)
model EmailVerifiedHistoryEvent is SystemEventOf<
  SystemEventAction.emailVerified,
  "email",
  EmailVerificationEventProperties
>;

@systemEvent(contactTaggedPolicy)
model ContactTaggedHistoryEvent is SystemEventOf<
  SystemEventAction.contactTagged,
  null,
  ContactTagEventProperties
>;

@systemEvent(contactUntaggedPolicy)
model ContactUntaggedHistoryEvent is SystemEventOf<
  SystemEventAction.contactUntagged,
  null,
  ContactTagEventProperties
>;

@systemEvent(contactFieldChangedPolicy)
model ContactFieldChangedHistoryEvent is SystemEventOf<
  SystemEventAction.contactFieldChanged,
  null,
  ContactFieldEventProperties
>;

@systemEvent(automationEnrolledPolicy)
model AutomationEnrolledHistoryEvent is SystemEventOf<
  SystemEventAction.automationEnrolled,
  null,
  EnrollmentEventProperties
>;

@systemEvent(automationCompletedPolicy)
model AutomationCompletedHistoryEvent is SystemEventOf<
  SystemEventAction.automationCompleted,
  null,
  EnrollmentCompletedEventProperties
>;

@systemEvent(automationGoalReachedPolicy)
model AutomationGoalReachedHistoryEvent is SystemEventOf<
  SystemEventAction.automationGoalReached,
  null,
  EnrollmentGoalEventProperties
>;

@systemEvent(automationExitedPolicy)
model AutomationExitedHistoryEvent is SystemEventOf<
  SystemEventAction.automationExited,
  null,
  EnrollmentExitEventProperties
>;

@systemEvent(automationFailedPolicy)
model AutomationFailedHistoryEvent is SystemEventOf<
  SystemEventAction.automationFailed,
  null,
  EnrollmentFailedEventProperties
>;

@systemEvent(telegramBoundPolicy)
model TelegramBoundHistoryEvent is SystemEventOf<
  SystemEventAction.telegramBound,
  "telegram",
  BindingEventProperties
>;

@systemEvent(telegramUnboundPolicy)
model TelegramUnboundHistoryEvent is SystemEventOf<
  SystemEventAction.telegramUnbound,
  "telegram",
  TelegramUnboundEventProperties
>;

@systemEvent(telegramReceivedPolicy)
model TelegramReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramReceived,
  "telegram",
  InboundEventProperties
>;

@systemEvent(telegramUnsubscribedPolicy)
model TelegramUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramUnsubscribed,
  "telegram",
  TelegramOptOutEventProperties
>;

@systemEvent(telegramResubscribedPolicy)
model TelegramResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramResubscribed,
  "telegram",
  TelegramReturnEventProperties
>;

@systemEvent(smsReceivedPolicy)
model SmsReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.smsReceived,
  "sms",
  InboundEventProperties
>;

@systemEvent(smsConfirmedPolicy)
model SmsConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.smsConfirmed,
  "sms",
  SmsConfirmationEventProperties
>;

@systemEvent(smsUnsubscribedPolicy)
model SmsUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.smsUnsubscribed,
  "sms",
  SmsOptOutEventProperties
>;

@systemEvent(whatsappReceivedPolicy)
model WhatsappReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappReceived,
  "whatsapp",
  InboundEventProperties
>;

@systemEvent(whatsappReadPolicy)
model WhatsappReadHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappRead,
  "whatsapp",
  MessageReadEventProperties
>;

@systemEvent(whatsappConfirmedPolicy)
model WhatsappConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappConfirmed,
  "whatsapp",
  WhatsappConfirmationEventProperties
>;

@systemEvent(whatsappUnsubscribedPolicy)
model WhatsappUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappUnsubscribed,
  "whatsapp",
  WhatsappOptOutEventProperties
>;

@systemEvent(whatsappResubscribedPolicy)
model WhatsappResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappResubscribed,
  "whatsapp",
  WhatsappReturnEventProperties
>;

@systemEvent(whatsappNumberChangedPolicy)
model WhatsappNumberChangedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappNumberChanged,
  "whatsapp",
  WhatsappNumberChangeEventProperties
>;

@systemEvent(whatsappEngagementTrackingGrantedPolicy)
model WhatsappEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappEngagementTrackingGranted,
  "whatsapp",
  TrackingDecisionEventProperties
>;

@systemEvent(whatsappEngagementTrackingDeniedPolicy)
model WhatsappEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.whatsappEngagementTrackingDenied,
  "whatsapp",
  TrackingDecisionEventProperties
>;

@systemEvent(emailEngagementTrackingGrantedPolicy)
model EmailEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.emailEngagementTrackingGranted,
  "email",
  TrackingDecisionEventProperties
>;

@systemEvent(emailEngagementTrackingDeniedPolicy)
model EmailEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.emailEngagementTrackingDenied,
  "email",
  TrackingDecisionEventProperties
>;

@systemEvent(smsEngagementTrackingGrantedPolicy)
model SmsEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.smsEngagementTrackingGranted,
  "sms",
  TrackingDecisionEventProperties
>;

@systemEvent(smsEngagementTrackingDeniedPolicy)
model SmsEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.smsEngagementTrackingDenied,
  "sms",
  TrackingDecisionEventProperties
>;

@systemEvent(telegramEngagementTrackingGrantedPolicy)
model TelegramEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramEngagementTrackingGranted,
  "telegram",
  TrackingDecisionEventProperties
>;

@systemEvent(telegramEngagementTrackingDeniedPolicy)
model TelegramEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramEngagementTrackingDenied,
  "telegram",
  TrackingDecisionEventProperties
>;

@systemEvent(emailResubscribedPolicy)
model EmailResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.emailResubscribed,
  "email",
  EmailReturnEventProperties
>;

@systemEvent(contactConsentSupersededPolicy)
model ContactConsentSupersededHistoryEvent is SystemEventOf<
  SystemEventAction.contactConsentSuperseded,
  ChannelStateChannel | null,
  null
>;

@systemEvent(contactOptOutsCarriedPolicy)
model ContactOptOutsCarriedHistoryEvent is SystemEventOf<
  SystemEventAction.contactOptOutsCarried,
  "email" | "sms" | "whatsapp",
  null
>;

model MessageDeliveryEventProperties {
  integrationId: int64;
  channel: unknown;
  sendingDomain: unknown;
  surface: unknown;
  errorCode: string;
  reason: string;
}

model MessageReadEventProperties {
  integrationId: int64;
  surface: unknown;
}

model MessageClickEventProperties {
  url: string;
  automationStepId: string;
  surface: string;
  integrationId: int64;
  channel: unknown;
  machine: unknown;
  sendingDomain: unknown;
}

model MessageOutcomeEventProperties {
  surface: string;
  channel: unknown;
  reason: unknown;
  sendingDomain: unknown;
  captured: unknown;
}

model OnsiteFormEventProperties {
  formId: string;
  versionId: string;
}

model VisitStartedEventProperties {
  url: string;
  referrer: string;
  utm_source: string;
  utm_medium: string;
  utm_campaign: string;
  utm_term: string;
  utm_content: string;
  utm_id: string;
}

model ContactCreatedEventProperties {
  createdVia: string;
}

model EmailDeliveryEventProperties {
  sendingDomain: unknown;
  bounceKind: unknown;
}

model EmailEngagementEventProperties {
  url: string;
  via: string;
  automationStepId: string;
  sendingDomain: unknown;
}

model EmailOptOutEventProperties {
  scope: string;
  topicId: int64;
  via: string;
}

model EmailConfirmationEventProperties {
  provenance: string;
  via: string;
  captured: boolean;
}

model EmailVerificationEventProperties {
  via: string;
}

model ContactTagEventProperties {
  tag: string;
}

model ContactFieldEventProperties {
  fieldKind: string;
  coreField: string;
  customFieldKey: string;
  operation: string;
  newValue: string | float64 | boolean;
}

model EnrollmentEventProperties {
  automationId: int64;
}

model EnrollmentCompletedEventProperties {
  automationId: int64;
}

model EnrollmentGoalEventProperties {
  automationId: int64;
}

model EnrollmentExitEventProperties {
  automationId: int64;
}

model EnrollmentFailedEventProperties {
  automationId: int64;
}

model BindingEventProperties {
  integrationId: int64;
}

model TelegramUnboundEventProperties {
  integrationId: int64;
  via: string;
}

model InboundEventProperties {
  integrationId: int64;
  text: string;
}

model TelegramOptOutEventProperties {
  via: string;
  scope: string;
  integrationId: int64;
}

model TelegramReturnEventProperties {
  source: string;
  via: string;
  integrationId: int64;
  topicId: int64;
  automationId: int64;
}

model SmsConfirmationEventProperties {
  provenance: string;
  liftedRefusal: boolean;
}

model WhatsappOptOutEventProperties {
  via: string;
  scope: string;
}

model WhatsappReturnEventProperties {
  automationId: int64;
  topicId: int64;
  source: string;
  via: string;
}

model WhatsappNumberChangeEventProperties {
  /** The number the person had before, in E.164 */
  oldPhone: string;

  /** The number the person has now, absent when WhatsApp did not tell it */
  newPhone?: string;
}

model WhatsappConfirmationEventProperties {
  provenance: string;
  liftedRefusal: boolean;
}

model SmsOptOutEventProperties {
  via: string;
}

model TrackingDecisionEventProperties {
  provenance: string;
  captured: boolean;
}

model EmailReturnEventProperties {
  source: string;
  via: string;
  topicId: int64;
  automationId: int64;
  captured: boolean;
}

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

@systemEventSelection("rule")
enum RuleTriggerAction {
  ...SystemEventAction,
}

@systemEventSelection("count")
enum CountSystemEventAction {
  ...SystemEventAction,
}

@systemEventSelection("start")
enum AutomationStartAction {
  ...SystemEventAction,
}

@systemEventSelection("exit")
enum AutomationExitAction {
  ...SystemEventAction,
}

@systemEventSelection("goal")
enum AutomationGoalAction {
  ...SystemEventAction,
}

@systemEventSelection("wait")
enum AutomationWaitAction {
  ...SystemEventAction,
}

@systemEventSelection("result")
enum WorkspaceResultAction {
  ...SystemEventAction,
}

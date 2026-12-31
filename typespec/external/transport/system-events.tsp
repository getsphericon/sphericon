// The actions of the System events: /ui and /api show and filter by them next to a customer's own
// actions, and /collect refuses a customer's action in their namespaces.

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

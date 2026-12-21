namespace Sphericon;

/** What makes a public Event eligible for a particular consumer. */
alias SystemEventUses = {
  history: boolean;
  count: boolean;
  rule: boolean;
  start: boolean;
  exit: boolean;
  goal: boolean;
  wait: boolean;
  webhook: boolean;
};

const reactionUses: SystemEventUses = #{
  history: true,
  count: true,
  rule: true,
  start: true,
  exit: true,
  goal: true,
  wait: true,
  webhook: true,
};
const ruleUses: SystemEventUses = #{
  history: true,
  count: true,
  rule: true,
  start: false,
  exit: false,
  goal: false,
  wait: false,
  webhook: true,
};
const countUses: SystemEventUses = #{
  history: true,
  count: true,
  rule: false,
  start: false,
  exit: false,
  goal: false,
  wait: false,
  webhook: true,
};
const historyOnlyUses: SystemEventUses = #{
  history: true,
  count: false,
  rule: false,
  start: false,
  exit: false,
  goal: false,
  wait: false,
  webhook: true,
};

/** How readers and consumers may use an Event projected by the system. */
extern dec systemEvent(
  target: Reflection.Model,
  policy: valueof {
    group:
      | "automation"
      | "contact"
      | "email"
      | "message"
      | "sms"
      | "telegram"
      | "website",
    identity: "linked" | "optional" | "anonymous",
    erasure: "delete" | "anonymize" | "accountability",
    anonymousProperties: string[],
    filterKeys: string[],
    filterChannels?: {
      key: string,
      channels: ChannelStateChannel[],
    }[],
    uses?: SystemEventUses,
    channelUses?: {
      channel: ChannelStateChannel,
      uses: SystemEventUses,
    }[],
  }
);

/** Derive the available actions from the declarations of one consumer use. */
extern dec systemEventSelection(
  target: Reflection.Enum,
  use: valueof "count" | "rule" | "start" | "exit" | "goal" | "wait"
);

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
  source: ContactExportSource;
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

model EmailConfirmationEventProperties {
  ...ConfirmationEventProperties;
  ip?: string;
  via?: string;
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

model EmailDeliveryEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  enrollmentId?: int64;
  bounceKind?: BounceKind;
  statusCode?: string;
  provider?: string;
  sendingDomain?: string;
  reason?: string;
  providerMessageId?: string;
  surface?: string;
  sendingSource?: string;
  captured?: boolean;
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
  destination: string;
  integrationId?: int64;
  surface?: string;
  sendingSource?: string;
}

/** Channels whose providers report final delivery. */
enum MessageDeliveryChannel {
  email,
  sms,
}

model MessageDeliveryEventProperties {
  ...EmailDeliveryEventProperties;
  channel: MessageDeliveryChannel;
  destination?: string;
  integrationId?: int64;
  errorCode?: string;
}

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["channel", "sendingDomain", "surface"],
  filterKeys: #["integrationId"],
  filterChannels: #[
    #{ key: "integrationId", channels: #[ChannelStateChannel.sms] }
  ],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: countUses },
    #{ channel: ChannelStateChannel.sms, uses: reactionUses }
  ],
})
model MessageDeliveredHistoryEvent is SystemEventOf<
  SystemEventAction.messageDelivered,
  MessageDeliveryChannel,
  MessageDeliveryEventProperties
>;

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["channel", "surface", "reason"],
  filterKeys: #["integrationId", "errorCode", "reason"],
  channelUses: #[#{ channel: ChannelStateChannel.sms, uses: reactionUses }],
})
model MessageUndeliveredHistoryEvent is SystemEventOf<
  SystemEventAction.messageUndelivered,
  "sms",
  MessageDeliveryEventProperties
>;

model MessageClickEventProperties {
  ...MessageReferenceEventProperties;
  ...AutomationMessageEventProperties;
  channel: ChannelStateChannel;
  url?: string;
  destination?: string;
  integrationId?: int64;
  enrollmentId?: int64;
  surface?: string;
  sendingSource?: string;
  sendingDomain?: string;
  providerMessageId?: string;
  machine: boolean;
}

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["channel", "machine", "sendingDomain", "surface"],
  filterKeys: #["url", "automationStepId", "surface", "integrationId"],
  filterChannels: #[
    #{
      key: "integrationId",
      channels: #[ChannelStateChannel.sms, ChannelStateChannel.telegram],
    }
  ],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: reactionUses },
    #{ channel: ChannelStateChannel.sms, uses: reactionUses },
    #{ channel: ChannelStateChannel.telegram, uses: reactionUses }
  ],
})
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
  destination: string;
  integrationId?: int64;
  scope?: string;
}

model EmailReturnEventProperties {
  source: SendingSourceKind;
  via: ConsentReturnVia;
  topicId?: int64;
  automationId?: int64;
}

model TelegramReturnEventProperties {
  source: SendingSourceKind;
  via?: ConsentReturnVia;
  integrationId?: int64;
  destination: string;
  topicId?: int64;
  automationId?: int64;
}

model TrackingDecisionEventProperties {
  provenance: string;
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

enum MessageOutcomeReason {
  ...SkippedReason,
  invalid_content,
  provider_refused,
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
  destination?: string;
  integrationId?: int64;
  surface?: string;
  sendingSource?: string;
  sendingDomain?: string;
  providerMessageId?: string;
  captured?: boolean;
  reason?: MessageOutcomeReason;
}

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[
    "channel",
    "surface",
    "reason",
    "sendingDomain",
    "captured"
  ],
  filterKeys: #["surface"],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: countUses },
    #{ channel: ChannelStateChannel.sms, uses: countUses },
    #{ channel: ChannelStateChannel.telegram, uses: countUses }
  ],
})
model MessageSentHistoryEvent is SystemEventOf<
  SystemEventAction.messageSent,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[
    "channel",
    "surface",
    "reason",
    "sendingDomain",
    "captured"
  ],
  filterKeys: #["surface"],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: countUses },
    #{ channel: ChannelStateChannel.sms, uses: countUses },
    #{ channel: ChannelStateChannel.telegram, uses: countUses }
  ],
})
model MessageSkippedHistoryEvent is SystemEventOf<
  SystemEventAction.messageSkipped,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[
    "channel",
    "surface",
    "reason",
    "sendingDomain",
    "captured"
  ],
  filterKeys: #["surface"],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: countUses },
    #{ channel: ChannelStateChannel.sms, uses: countUses },
    #{ channel: ChannelStateChannel.telegram, uses: countUses }
  ],
})
model MessageFailedHistoryEvent is SystemEventOf<
  SystemEventAction.messageFailed,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(#{
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[
    "channel",
    "surface",
    "reason",
    "sendingDomain",
    "captured"
  ],
  filterKeys: #["surface"],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: countUses },
    #{ channel: ChannelStateChannel.sms, uses: countUses },
    #{ channel: ChannelStateChannel.telegram, uses: countUses }
  ],
})
model MessageUnconfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.messageUnconfirmed,
  ChannelStateChannel,
  MessageOutcomeEventProperties | null
>;

@systemEvent(#{
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: countUses,
})
model OnsiteFormShownHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormShown,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(#{
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: countUses,
})
model OnsiteFormClosedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormClosed,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(#{
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: reactionUses,
})
model OnsiteFormClickedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormClicked,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(#{
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: reactionUses,
})
model OnsiteFormSubmittedHistoryEvent is SystemEventOf<
  SystemEventAction.onsiteFormSubmitted,
  null,
  OnsiteFormEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["source"],
  uses: reactionUses,
})
model ContactCreatedHistoryEvent is SystemEventOf<
  SystemEventAction.contactCreated,
  null,
  ContactCreatedEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "anonymous",
  erasure: "accountability",
  anonymousProperties: #[],
  filterKeys: #[],
  uses: historyOnlyUses,
})
model ContactErasedHistoryEvent is SystemEventOf<
  SystemEventAction.contactErased,
  null,
  ContactErasedEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: countUses }],
})
model EmailDelayedHistoryEvent is SystemEventOf<
  SystemEventAction.emailDelayed,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: countUses }],
})
model EmailDroppedHistoryEvent is SystemEventOf<
  SystemEventAction.emailDropped,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain"],
  filterKeys: #["url", "via", "automationStepId"],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: reactionUses }],
})
model EmailOpenedHistoryEvent is SystemEventOf<
  SystemEventAction.emailOpened,
  "email",
  EmailEngagementEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["scope", "topicId", "via"],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: reactionUses }],
})
model EmailUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.emailUnsubscribed,
  "email",
  EmailOptOutEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: countUses }],
})
model EmailBouncedHistoryEvent is SystemEventOf<
  SystemEventAction.emailBounced,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: countUses }],
})
model EmailComplainedHistoryEvent is SystemEventOf<
  SystemEventAction.emailComplained,
  "email",
  EmailDeliveryEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance", "via"],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: reactionUses }],
})
model EmailConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.emailConfirmed,
  "email",
  EmailConfirmationEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["tag"],
  uses: reactionUses,
})
model ContactTaggedHistoryEvent is SystemEventOf<
  SystemEventAction.contactTagged,
  null,
  ContactTagEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["tag"],
  uses: reactionUses,
})
model ContactUntaggedHistoryEvent is SystemEventOf<
  SystemEventAction.contactUntagged,
  null,
  ContactTagEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #[
    "fieldKind",
    "coreField",
    "customFieldKey",
    "operation",
    "newValue"
  ],
  uses: reactionUses,
})
model ContactFieldChangedHistoryEvent is SystemEventOf<
  SystemEventAction.contactFieldChanged,
  null,
  ContactFieldEventProperties | null
>;

@systemEvent(#{
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: reactionUses,
})
model AutomationEnrolledHistoryEvent is SystemEventOf<
  SystemEventAction.automationEnrolled,
  null,
  EnrollmentEventProperties | null
>;

@systemEvent(#{
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: reactionUses,
})
model AutomationCompletedHistoryEvent is SystemEventOf<
  SystemEventAction.automationCompleted,
  null,
  EnrollmentCompletedEventProperties | null
>;

@systemEvent(#{
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: reactionUses,
})
model AutomationGoalReachedHistoryEvent is SystemEventOf<
  SystemEventAction.automationGoalReached,
  null,
  EnrollmentGoalEventProperties | null
>;

@systemEvent(#{
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: reactionUses,
})
model AutomationExitedHistoryEvent is SystemEventOf<
  SystemEventAction.automationExited,
  null,
  EnrollmentExitEventProperties | null
>;

@systemEvent(#{
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: countUses,
})
model AutomationFailedHistoryEvent is SystemEventOf<
  SystemEventAction.automationFailed,
  null,
  EnrollmentFailedEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["integrationId"],
  channelUses: #[
    #{ channel: ChannelStateChannel.telegram, uses: reactionUses }
  ],
})
model TelegramBoundHistoryEvent is SystemEventOf<
  SystemEventAction.telegramBound,
  "telegram",
  BindingEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "via"],
  channelUses: #[#{ channel: ChannelStateChannel.telegram, uses: countUses }],
})
model TelegramUnboundHistoryEvent is SystemEventOf<
  SystemEventAction.telegramUnbound,
  "telegram",
  TelegramUnboundEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "text"],
  channelUses: #[
    #{ channel: ChannelStateChannel.telegram, uses: reactionUses }
  ],
})
model TelegramReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramReceived,
  "telegram",
  InboundEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["via", "scope", "integrationId"],
  channelUses: #[
    #{ channel: ChannelStateChannel.telegram, uses: reactionUses }
  ],
})
model TelegramUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramUnsubscribed,
  "telegram",
  TelegramOptOutEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["source", "via", "integrationId", "topicId", "automationId"],
  channelUses: #[#{ channel: ChannelStateChannel.telegram, uses: ruleUses }],
})
model TelegramResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramResubscribed,
  "telegram",
  TelegramReturnEventProperties | null
>;

@systemEvent(#{
  group: "sms",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "text"],
  channelUses: #[#{ channel: ChannelStateChannel.sms, uses: reactionUses }],
})
model SmsReceivedHistoryEvent is SystemEventOf<
  SystemEventAction.smsReceived,
  "sms",
  InboundEventProperties | null
>;

@systemEvent(#{
  group: "sms",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance", "liftedRefusal"],
  channelUses: #[#{ channel: ChannelStateChannel.sms, uses: reactionUses }],
})
model SmsConfirmedHistoryEvent is SystemEventOf<
  SystemEventAction.smsConfirmed,
  "sms",
  SmsConfirmationEventProperties | null
>;

@systemEvent(#{
  group: "sms",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["via"],
  channelUses: #[#{ channel: ChannelStateChannel.sms, uses: reactionUses }],
})
model SmsUnsubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.smsUnsubscribed,
  "sms",
  SmsOptOutEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: reactionUses }],
})
model EmailEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.emailEngagementTrackingGranted,
  "email",
  TrackingDecisionEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: reactionUses }],
})
model EmailEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.emailEngagementTrackingDenied,
  "email",
  TrackingDecisionEventProperties | null
>;

@systemEvent(#{
  group: "sms",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[#{ channel: ChannelStateChannel.sms, uses: reactionUses }],
})
model SmsEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.smsEngagementTrackingGranted,
  "sms",
  TrackingDecisionEventProperties | null
>;

@systemEvent(#{
  group: "sms",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[#{ channel: ChannelStateChannel.sms, uses: reactionUses }],
})
model SmsEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.smsEngagementTrackingDenied,
  "sms",
  TrackingDecisionEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: ChannelStateChannel.telegram, uses: reactionUses }
  ],
})
model TelegramEngagementTrackingGrantedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramEngagementTrackingGranted,
  "telegram",
  TrackingDecisionEventProperties | null
>;

@systemEvent(#{
  group: "telegram",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: ChannelStateChannel.telegram, uses: reactionUses }
  ],
})
model TelegramEngagementTrackingDeniedHistoryEvent is SystemEventOf<
  SystemEventAction.telegramEngagementTrackingDenied,
  "telegram",
  TrackingDecisionEventProperties | null
>;

@systemEvent(#{
  group: "email",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["source", "via", "topicId", "automationId"],
  channelUses: #[#{ channel: ChannelStateChannel.email, uses: ruleUses }],
})
model EmailResubscribedHistoryEvent is SystemEventOf<
  SystemEventAction.emailResubscribed,
  "email",
  EmailReturnEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #[],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: historyOnlyUses },
    #{ channel: ChannelStateChannel.sms, uses: historyOnlyUses },
    #{ channel: ChannelStateChannel.telegram, uses: historyOnlyUses }
  ],
})
model ContactConsentSupersededHistoryEvent is SystemEventOf<
  SystemEventAction.contactConsentSuperseded,
  ChannelStateChannel | null,
  SupersededConsentEventProperties | null
>;

@systemEvent(#{
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #[],
  channelUses: #[
    #{ channel: ChannelStateChannel.email, uses: historyOnlyUses },
    #{ channel: ChannelStateChannel.sms, uses: historyOnlyUses }
  ],
})
model ContactOptOutsCarriedHistoryEvent is SystemEventOf<
  SystemEventAction.contactOptOutsCarried,
  "email" | "sms",
  CarriedOptOutsEventProperties | null
>;

/** System events projected by an available producer. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "action" })
union SystemHistoryEvent {
  `onsite_form.shown`: OnsiteFormShownHistoryEvent,
  `onsite_form.closed`: OnsiteFormClosedHistoryEvent,
  `onsite_form.clicked`: OnsiteFormClickedHistoryEvent,
  `onsite_form.submitted`: OnsiteFormSubmittedHistoryEvent,
  `contact.created`: ContactCreatedHistoryEvent,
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

model InstanceActivityEventSelectionInput is InstanceActivityEventSelection;

/** A deliberate choice of Event action. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventActionSelection {
  system: SystemEventSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

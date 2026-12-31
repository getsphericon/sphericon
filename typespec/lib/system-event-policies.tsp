// Domain values only. A history model opts into the policy for its own action.
namespace Sphericon;

// Every use needs a yes or no. scopegen checks the exact keys of each decision
// against the core consumers, including each applicable Channel. The shared sets
// leave `result` out, so each action decides it for itself: what `goal` allows,
// less every Event about a message, a reply included (ADR 0404).
const reactionUses = #{
  history: true,
  count: true,
  rule: true,
  start: true,
  exit: true,
  goal: true,
  wait: true,
  webhook: true,
};
const ruleUses = #{
  history: true,
  count: true,
  rule: true,
  start: false,
  exit: false,
  goal: false,
  wait: false,
  webhook: true,
};
const countUses = #{
  history: true,
  count: true,
  rule: false,
  start: false,
  exit: false,
  goal: false,
  wait: false,
  webhook: true,
};
const historyOnlyUses = #{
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
    action: string,
    group:
      | "automation"
      | "contact"
      | "email"
      | "message"
      | "sms"
      | "telegram"
      | "website"
      | "whatsapp",
    identity: "linked" | "optional" | "anonymous",
    erasure: "delete" | "anonymize" | "accountability",
    anonymousProperties: string[],
    filterKeys: string[],
    filterChannels?: {
      key: string,
      channels: ("email" | "sms" | "telegram" | "whatsapp")[],
    }[],
    uses?: Record<boolean>,
    channelUses?: {
      channel: "email" | "sms" | "telegram" | "whatsapp",
      uses: Record<boolean>,
    }[],
  }
);

/** Derive the available actions from the declarations of one consumer use. */
extern dec systemEventSelection(
  target: Reflection.Enum,
  use: valueof "count" | "rule" | "start" | "exit" | "goal" | "wait" | "result"
);

const messageDeliveredPolicy = #{
  action: "message.delivered",
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["channel", "sendingDomain", "surface"],
  filterKeys: #["integrationId"],
  filterChannels: #[#{ key: "integrationId", channels: #["sms", "whatsapp"] }],
  channelUses: #[
    #{ channel: "email", uses: #{ ...countUses, result: false } },
    #{ channel: "sms", uses: #{ ...reactionUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: false } }
  ],
};

const messageUndeliveredPolicy = #{
  action: "message.undelivered",
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["channel", "surface", "reason"],
  filterKeys: #["integrationId", "errorCode", "reason"],
  channelUses: #[
    #{ channel: "sms", uses: #{ ...reactionUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: false } }
  ],
};

const messageClickedPolicy = #{
  action: "message.clicked",
  group: "message",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["channel", "machine", "sendingDomain", "surface"],
  filterKeys: #["url", "automationStepId", "surface", "integrationId"],
  filterChannels: #[
    #{ key: "integrationId", channels: #["sms", "telegram", "whatsapp"] }
  ],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: false } },
    #{ channel: "sms", uses: #{ ...reactionUses, result: false } },
    #{ channel: "telegram", uses: #{ ...reactionUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: false } }
  ],
};

const messageSentPolicy = #{
  action: "message.sent",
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
    #{ channel: "email", uses: #{ ...countUses, result: false } },
    #{ channel: "sms", uses: #{ ...countUses, result: false } },
    #{ channel: "telegram", uses: #{ ...countUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...countUses, result: false } }
  ],
};

const messageSkippedPolicy = #{
  action: "message.skipped",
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
    #{ channel: "email", uses: #{ ...countUses, result: false } },
    #{ channel: "sms", uses: #{ ...countUses, result: false } },
    #{ channel: "telegram", uses: #{ ...countUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...countUses, result: false } }
  ],
};

const messageFailedPolicy = #{
  action: "message.failed",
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
    #{ channel: "email", uses: #{ ...countUses, result: false } },
    #{ channel: "sms", uses: #{ ...countUses, result: false } },
    #{ channel: "telegram", uses: #{ ...countUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...countUses, result: false } }
  ],
};

const messageUnconfirmedPolicy = #{
  action: "message.unconfirmed",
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
    #{ channel: "email", uses: #{ ...countUses, result: false } },
    #{ channel: "sms", uses: #{ ...countUses, result: false } },
    #{ channel: "telegram", uses: #{ ...countUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...countUses, result: false } }
  ],
};

const onsiteFormShownPolicy = #{
  action: "onsite_form.shown",
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: #{ ...countUses, result: false },
};

const onsiteFormClosedPolicy = #{
  action: "onsite_form.closed",
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: #{ ...countUses, result: false },
};

const onsiteFormClickedPolicy = #{
  action: "onsite_form.clicked",
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: #{ ...reactionUses, result: true },
};

const onsiteFormSubmittedPolicy = #{
  action: "onsite_form.submitted",
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["formId", "versionId"],
  uses: #{ ...reactionUses, result: true },
};

const visitStartedPolicy = #{
  action: "visit.started",
  group: "website",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #[
    "url",
    "referrer",
    "utm_source",
    "utm_medium",
    "utm_campaign",
    "utm_term",
    "utm_content",
    "utm_id"
  ],
  uses: #{ ...countUses, result: false },
};

const contactCreatedPolicy = #{
  action: "contact.created",
  group: "contact",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["createdVia"],
  uses: #{ ...reactionUses, result: true },
};

const contactMergedPolicy = #{
  ...contactCreatedPolicy,
  action: "contact.merged",
  filterKeys: #[],
  uses: #{ ...historyOnlyUses, result: false },
};

const contactErasedPolicy = #{
  action: "contact.erased",
  group: "contact",
  identity: "anonymous",
  erasure: "accountability",
  anonymousProperties: #[],
  filterKeys: #[],
  uses: #{ ...historyOnlyUses, result: false },
};

const emailDelayedPolicy = #{
  action: "email.delayed",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: "email", uses: #{ ...countUses, result: false } }],
};

const emailDroppedPolicy = #{
  action: "email.dropped",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: "email", uses: #{ ...countUses, result: false } }],
};

const emailOpenedPolicy = #{
  action: "email.opened",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain"],
  filterKeys: #["url", "via", "automationStepId"],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: false } }
  ],
};

const emailUnsubscribedPolicy = #{
  action: "email.unsubscribed",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["scope", "topicId", "via"],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: false } }
  ],
};

const emailBouncedPolicy = #{
  action: "email.bounced",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: "email", uses: #{ ...countUses, result: false } }],
};

const emailComplainedPolicy = #{
  action: "email.complained",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["sendingDomain", "bounceKind"],
  filterKeys: #[],
  channelUses: #[#{ channel: "email", uses: #{ ...countUses, result: false } }],
};

const emailConfirmedPolicy = #{
  action: "email.confirmed",
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance", "via"],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: true } }
  ],
};

const emailVerifiedPolicy = #{
  action: "email.verified",
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["via"],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: true } }
  ],
};

const contactTaggedPolicy = #{
  action: "contact.tagged",
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["tag"],
  uses: #{ ...reactionUses, result: true },
};

const contactUntaggedPolicy = #{
  action: "contact.untagged",
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["tag"],
  uses: #{ ...reactionUses, result: true },
};

const contactFieldChangedPolicy = #{
  action: "contact.field_changed",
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
  uses: #{ ...reactionUses, result: true },
};

const automationEnrolledPolicy = #{
  action: "automation.enrolled",
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: #{ ...reactionUses, result: true },
};

const automationCompletedPolicy = #{
  action: "automation.completed",
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: #{ ...reactionUses, result: true },
};

const automationGoalReachedPolicy = #{
  action: "automation.goal_reached",
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: #{ ...reactionUses, result: true },
};

const automationExitedPolicy = #{
  action: "automation.exited",
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: #{ ...reactionUses, result: true },
};

const automationFailedPolicy = #{
  action: "automation.failed",
  group: "automation",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["automationId"],
  uses: #{ ...countUses, result: false },
};

const telegramBoundPolicy = #{
  action: "telegram.bound",
  group: "telegram",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["integrationId"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...reactionUses, result: true } }
  ],
};

const telegramUnboundPolicy = #{
  action: "telegram.unbound",
  group: "telegram",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "via"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...countUses, result: false } }
  ],
};

const telegramReceivedPolicy = #{
  action: "telegram.received",
  group: "telegram",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "text"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...reactionUses, result: false } }
  ],
};

const telegramUnsubscribedPolicy = #{
  action: "telegram.unsubscribed",
  group: "telegram",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["via", "scope", "integrationId"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...reactionUses, result: false } }
  ],
};

const telegramResubscribedPolicy = #{
  action: "telegram.resubscribed",
  group: "telegram",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["source", "via", "integrationId", "topicId", "automationId"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...ruleUses, result: false } }
  ],
};

const smsReceivedPolicy = #{
  action: "sms.received",
  group: "sms",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "text"],
  channelUses: #[
    #{ channel: "sms", uses: #{ ...reactionUses, result: false } }
  ],
};

const smsConfirmedPolicy = #{
  action: "sms.confirmed",
  group: "sms",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance", "liftedRefusal"],
  channelUses: #[#{ channel: "sms", uses: #{ ...reactionUses, result: true } }],
};

const smsUnsubscribedPolicy = #{
  action: "sms.unsubscribed",
  group: "sms",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["via"],
  channelUses: #[
    #{ channel: "sms", uses: #{ ...reactionUses, result: false } }
  ],
};

const whatsappReceivedPolicy = #{
  action: "whatsapp.received",
  group: "whatsapp",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["integrationId", "text"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: false } }
  ],
};

const whatsappReadPolicy = #{
  action: "whatsapp.read",
  group: "whatsapp",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #["surface"],
  filterKeys: #["integrationId"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...ruleUses, result: false } }
  ],
};

const whatsappConfirmedPolicy = #{
  action: "whatsapp.confirmed",
  group: "whatsapp",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance", "liftedRefusal"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: true } }
  ],
};

const whatsappUnsubscribedPolicy = #{
  action: "whatsapp.unsubscribed",
  group: "whatsapp",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["via", "scope"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: false } }
  ],
};

const whatsappResubscribedPolicy = #{
  action: "whatsapp.resubscribed",
  group: "whatsapp",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["source", "via", "topicId", "automationId"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...ruleUses, result: false } }
  ],
};

const whatsappNumberChangedPolicy = #{
  action: "whatsapp.number_changed",
  group: "whatsapp",
  identity: "linked",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #[],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: true } }
  ],
};

const whatsappEngagementTrackingGrantedPolicy = #{
  action: "whatsapp.engagement_tracking_granted",
  group: "whatsapp",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: true } }
  ],
};

const whatsappEngagementTrackingDeniedPolicy = #{
  action: "whatsapp.engagement_tracking_denied",
  group: "whatsapp",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: "whatsapp", uses: #{ ...reactionUses, result: true } }
  ],
};

const emailEngagementTrackingGrantedPolicy = #{
  action: "email.engagement_tracking_granted",
  group: "email",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: true } }
  ],
};

const emailEngagementTrackingDeniedPolicy = #{
  action: "email.engagement_tracking_denied",
  group: "email",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: "email", uses: #{ ...reactionUses, result: true } }
  ],
};

const smsEngagementTrackingGrantedPolicy = #{
  action: "sms.engagement_tracking_granted",
  group: "sms",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[#{ channel: "sms", uses: #{ ...reactionUses, result: true } }],
};

const smsEngagementTrackingDeniedPolicy = #{
  action: "sms.engagement_tracking_denied",
  group: "sms",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[#{ channel: "sms", uses: #{ ...reactionUses, result: true } }],
};

const telegramEngagementTrackingGrantedPolicy = #{
  action: "telegram.engagement_tracking_granted",
  group: "telegram",
  identity: "optional",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...reactionUses, result: true } }
  ],
};

const telegramEngagementTrackingDeniedPolicy = #{
  action: "telegram.engagement_tracking_denied",
  group: "telegram",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #["provenance"],
  channelUses: #[
    #{ channel: "telegram", uses: #{ ...reactionUses, result: true } }
  ],
};

const emailResubscribedPolicy = #{
  action: "email.resubscribed",
  group: "email",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #["source", "via", "topicId", "automationId"],
  channelUses: #[#{ channel: "email", uses: #{ ...ruleUses, result: false } }],
};

const contactConsentSupersededPolicy = #{
  action: "contact.consent_superseded",
  group: "contact",
  identity: "optional",
  erasure: "anonymize",
  anonymousProperties: #[],
  filterKeys: #[],
  channelUses: #[
    #{ channel: "email", uses: #{ ...historyOnlyUses, result: false } },
    #{ channel: "sms", uses: #{ ...historyOnlyUses, result: false } },
    #{ channel: "telegram", uses: #{ ...historyOnlyUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...historyOnlyUses, result: false } }
  ],
};

const contactOptOutsCarriedPolicy = #{
  action: "contact.opt_outs_carried",
  group: "contact",
  identity: "linked",
  erasure: "delete",
  anonymousProperties: #[],
  filterKeys: #[],
  channelUses: #[
    #{ channel: "email", uses: #{ ...historyOnlyUses, result: false } },
    #{ channel: "sms", uses: #{ ...historyOnlyUses, result: false } },
    #{ channel: "whatsapp", uses: #{ ...historyOnlyUses, result: false } }
  ],
};

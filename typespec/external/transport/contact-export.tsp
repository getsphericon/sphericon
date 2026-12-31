// The Contact export document and its downloads: /ui and /api answer with the same.

using TypeSpec.Http;

namespace Sphericon;

/** How the contact first came to exist */
enum ContactCreatedVia {
  manual,
  api,
  tracker,
  `import`,
  instance,
  event_source,
  onsite_form,
  data_source,
}

/**
 * How an email address was verified (ADR 0428). `person`: the person confirmed it from an email sent
 * to it. `server`: the customer's server said so. `import`: an import said so. `connection`:
 * somebody vouched for the subscribers of a connected service.
 */
enum EmailVerifiedVia {
  person,
  server,
  `import`,
  connection,
}

/** The contact itself */
model ContactExportContact {
  /** Unique identifier */
  id: EntityId;

  /** Canonical subject identifier */
  @untrusted
  subjectId: string | null;

  /** Email address */
  email: string | null;

  /** When the email address was verified; null while it is not */
  emailVerifiedAt: Timestamp | null;

  /** How the email address was verified; null while it is not */
  emailVerifiedVia: EmailVerifiedVia | null;

  /** Whether the person confirmed it through a link of a Captured message: it then counts only for sends that a Test inbox captures */
  emailVerifiedCaptured: boolean;

  /** Phone number */
  phone: string | null;

  /** Given name */
  @untrusted
  firstName: string | null;

  /** Family name */
  @untrusted
  lastName: string | null;

  /** IANA time zone identifier */
  @untrusted
  timeZone: string | null;

  /** ISO 3166-1 alpha-2 country code */
  @untrusted
  country: string | null;

  /** BCP 47 language tag */
  @untrusted
  locale: string | null;

  /** Date of birth */
  @untrusted
  birthday: plainDate | null;

  /** City */
  @untrusted
  city: string | null;

  /** https URL of the contact's photo */
  @untrusted
  avatar: string | null;

  /** Typed custom field values keyed by the field's machine key */
  @untrusted
  customFields: JsonObject | null;

  /** The door the contact came through */
  createdVia: ContactCreatedVia;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A tag the contact carries */
model ContactExportTag {
  /** Unique identifier */
  id: EntityId;

  /** The label */
  @untrusted
  name: string;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** An anonymous device (visitor) bound to the contact */
model ContactExportVisitor {
  /** Unique identifier */
  id: EntityId;

  /** The visitor id the tracker or the platform assigned */
  visitorId: string;

  /** Whose id it is: the tracker's or a customer data platform's */
  `namespace`: VisitorNamespace;

  /** When the visitor was last seen */
  lastSeenAt: Timestamp;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** An event tracked for the contact or its visitors */
model ContactExportEvent {
  /** Unique identifier */
  id: EntityId;

  /** Source identifier */
  sourceId: string | null;

  /** Visitor id the event was tracked under */
  visitorId: string | null;

  /** The namespace of that visitor id; null when the event has no visitor */
  visitorNamespace: VisitorNamespace | null;

  /** Canonical subject identifier */
  @untrusted
  subjectId: string;

  /** Email address associated with the event */
  email: string | null;

  /** Phone number associated with the event */
  @untrusted
  phone: string | null;

  /** Event action */
  @untrusted
  action: string;

  /** Event properties */
  @untrusted
  properties: JsonObject | null;

  /** When the event happened: the time the source gave, or when it was published if it gave none */
  occurredAt: Timestamp;

  /** Whether the event was loaded as history rather than tracked live */
  backfill: boolean;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** An opt-out of a channel destination */
model ContactExportUnsubscribe {
  /** Unique identifier */
  id: EntityId;

  /** Channel the opt-out applies to */
  channel: string;

  /** Address the opt-out applies to */
  destination: string;

  /** The sending source (kind of mail) opted out of */
  sendingSource: SendingSource;

  /** How the person stopped; null on an opt-out recorded before every opt-out said how */
  via: OptOutVia | null;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other */
  returnedByCapture: boolean;
}

/** A suppression of a channel destination */
model ContactExportSuppression {
  /** Unique identifier */
  id: EntityId;

  /** Channel the suppression applies to */
  channel: string;

  /** Address the suppression applies to */
  destination: string;

  /** Why the destination is suppressed */
  reason: string;

  /** When the suppression was lifted; null while it is active */
  liftedAt: Timestamp | null;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** A recorded confirmation of a channel destination */
model ContactExportConfirmation {
  /** Unique identifier */
  id: EntityId;

  /** Channel the confirmation applies to */
  channel: string;

  /** Address the confirmation applies to */
  destination: string;

  /** How the confirmation was obtained */
  provenance: string;

  /** The consent wording the person was shown, on a confirmation recorded with its evidence */
  wording: string | null;

  /** Where the consent was collected, on a confirmation recorded with its evidence */
  source: string | null;

  /** The brand the person agreed to hear from, on a confirmation recorded with its evidence */
  brand: string | null;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures */
  captured: boolean;
}

/** A WhatsApp user id keyed to the contact's number (ADR 0155) */
model ContactExportWhatsappUserId {
  /** Unique identifier */
  id: EntityId;

  /** The person's id in one WhatsApp business portfolio */
  whatsappUserId: string;

  /** The number the id stands for, or its hash once its contact was erased */
  destination: string | null;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** Delivery metadata of one outbound message; the rendered message is not included */
model ContactExportOutboundMessage {
  /** Unique identifier */
  id: EntityId;

  /** What kind of send produced the message */
  kind: string;

  /** Channel the message was sent over */
  channel: string;

  /** Address the message was sent to */
  destination: string;

  /** Every address a message rendered once for several went to (a Telegram message to the
   * contact's chats), `destination` among them; null for a message to one */
  destinations: string[] | null;

  /** The unsubscribe Sending source; null for a transactional or confirmation message */
  sendingSource: SendingSource | null;

  /** Sending domain */
  sendingDomain: string | null;

  /** The provider's message id */
  providerMessageId: string | null;

  /** Where the message is in its delivery */
  deliveryState: string;

  /** Why a skipped message was skipped */
  skippedReason: SkippedReason | null;

  /** What a failed message failed with */
  failure: string | null;

  /** When the send was claimed */
  claimedAt: Timestamp;

  /** When the message was sent */
  sentAt: Timestamp | null;

  /** When the provider first reported the message delivered */
  deliveredAt: Timestamp | null;

  /** When the provider first reported the message bounced */
  bouncedAt: Timestamp | null;

  /** When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after */
  undeliveredAt: Timestamp | null;

  /** When the person read the message (WhatsApp) */
  readAt: Timestamp | null;

  /** The provider's error code of the undelivered report (Twilio's ErrorCode) */
  undeliveredCode: string | null;

  /** When the SMS provider refused the message for its content, at send time or in a final delivery report */
  contentRefusedAt: Timestamp | null;

  /** When the provider first reported a spam complaint about the message */
  complainedAt: Timestamp | null;

  /** When the contact first opened the message (a person, not a mail client) */
  openedAt: Timestamp | null;

  /** When the contact first clicked a link of the message (a person, not a mail client) */
  clickedAt: Timestamp | null;

  /** When the contact first opted out by a link in the message, null when they did not */
  unsubscribedAt: Timestamp | null;

  /** True when the message went through a Test inbox: captured, not delivered */
  captured: boolean;

  /** Whether the message went out tracked: with an open pixel and its links rewritten, or its
   * links made Short tracked links (ADR 0120). False for a message no render decided (skipped
   * before its render, or not rendered yet) */
  tracked: boolean;

  /** When a render decided whether the message goes out tracked; null for a message no render
   * decided, and for one sent before the moment was recorded, which went out tracked */
  trackingDecidedAt: Timestamp | null;

  /** When the message's tracking was withdrawn (a refusal of the contact's, or the Workspace's
   * default turned to `dont_track`); null while it was not */
  trackingWithdrawnAt: Timestamp | null;

  /** Broadcast that produced the message */
  broadcastId: EntityId | null;

  /** Automation that produced the message */
  automationId: EntityId | null;

  /** Id of the automation Step that produced the message, the same in every version */
  automationStepId: StepId | null;

  /** Template the message was rendered from */
  templateId: EntityId | null;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** The contact's place in one broadcast's audience (how its send ended, and whether it was opened or clicked, is in `outboundMessages`) */
model ContactExportBroadcastRecipient {
  /** Unique identifier */
  id: EntityId;

  /** The broadcast */
  broadcastId: EntityId;

  /** When the contact unsubscribed from it */
  unsubscribedAt: Timestamp | null;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/**
 * Everything held about one contact (subject access, GDPR Art. 15/20). The
 * download is this document streamed member by member; rendered message bodies
 * are never part of it.
 */
@example(#{
  contact: #{
    id: "1042",
    subjectId: "user_8841",
    email: "ann@example.com",
    emailVerifiedAt: "2026-03-02T08:15:00Z",
    emailVerifiedVia: EmailVerifiedVia.server,
    emailVerifiedCaptured: false,
    phone: "+14155550100",
    firstName: "Ann",
    lastName: "Lee",
    timeZone: "America/New_York",
    country: "US",
    locale: "en-US",
    birthday: plainDate.fromISO("1990-05-17"),
    city: "New York",
    avatar: null,
    customFields: #{ plan: "pro" },
    createdVia: ContactCreatedVia.api,
    createdAt: "2026-03-01T10:00:00Z",
    updatedAt: "2026-03-14T09:30:00Z",
  },
  tags: #[],
  firstSource: null,
  lastSource: null,
  visitors: #[],
  unsubscribes: #[],
  suppressions: #[],
  confirmations: #[],
  whatsappUserIds: #[],
  events: #[],
  outboundMessages: #[],
  broadcastRecipients: #[],
})
model ContactExportDocument {
  /** The contact */
  contact: ContactExportContact;

  /** Tags the contact carries */
  tags: ContactExportTag[];

  /** What brought the person first; `null` when it is unknown */
  firstSource: ContactSource | null;

  /** What brought the person last, a direct visit only when there is nothing else; `null` when it is unknown */
  lastSource: ContactSource | null;

  /** Visitors bound to the contact */
  visitors: ContactExportVisitor[];

  /** Opt-outs for the contact's addresses */
  unsubscribes: ContactExportUnsubscribe[];

  /** Suppressions for the contact's addresses */
  suppressions: ContactExportSuppression[];

  /** Confirmations for the contact's addresses */
  confirmations: ContactExportConfirmation[];

  /** WhatsApp user ids of the contact's number */
  whatsappUserIds: ContactExportWhatsappUserId[];

  /** All events of the contact and its visitors */
  events: ContactExportEvent[];

  /** Delivery metadata of messages sent to the contact's addresses */
  outboundMessages: ContactExportOutboundMessage[];

  /** The contact's recipient rows in broadcasts */
  broadcastRecipients: ContactExportBroadcastRecipient[];
}

/** Attachment download of everything held about one contact (subject access, GDPR Art. 15/20): the ContactExportDocument JSON. The server streams it, writing each member as it reads it, so a Contact with a long history is never held whole (ADR 0021). */
model ContactExportDownload {
  @header contentType: "application/json";
  @header("Content-Disposition") contentDisposition: string;
  @body body: ContactExportDocument;
}

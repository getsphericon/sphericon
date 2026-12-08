using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;

namespace Sphericon;

/** A Channel a destination can opt out on or confirm on */
enum ConsentChannel {
  email,
  telegram,
  sms,
}

/** A suppressed destination: no send surface delivers to it */
model SuppressionResource {
  /** Unique identifier */
  id: EntityId;

  /** The Channel the suppression is on */
  channel: SuppressionChannel;

  /** Normalized destination: the lower-cased email address, the Telegram user id, or the phone number in E.164 */
  destination: string;

  /** Why the destination is suppressed */
  reason: SuppressionReason;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** Request body for suppressing a destination */
model CreateSuppressionInput {
  /** The Channel to stop sending on; `email` when omitted */
  channel?: SuppressionChannel;

  /** What to stop sending to: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164) */
  @maxLength(320)
  destination: string;
}

/** A per-sending-source opt-out of marketing */
model UnsubscribeResource {
  /** Unique identifier */
  id: EntityId;

  /** The Channel the opt-out is on */
  channel: ConsentChannel;

  /** Normalized destination: the lower-cased email address, the Telegram user id, or the phone number in E.164 */
  destination: string;

  /** The sending source opted out of */
  sendingSource: SendingSource;

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** Request body for recording an unsubscribe */
model CreateUnsubscribeInput {
  /** The Channel the destination opted out on; `email` when omitted */
  channel?: ConsentChannel;

  /** What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace */
  @maxLength(320)
  destination: string;

  /** The sending source to opt out of: `broadcasts` (default), an Automation of the Workspace, archived or not, or `everything` (leave entirely). On `telegram` and `sms` only `everything` (the default) is accepted: a person stops all of the Workspace's messages on the Channel */
  sendingSource?: SendingSourceInput;
}

/** A recorded consent of a destination on a Channel (ADR 0077): on `sms` a text goes only to a number that has one */
model ConfirmationResource {
  /** Unique identifier */
  id: EntityId;

  /** The Channel the confirmation is on */
  channel: ConsentChannel;

  /** Normalized destination: the phone number in E.164 on `sms` */
  destination: string;

  /** How the consent was obtained */
  provenance: ConfirmationProvenance;

  /** The consent wording the person was shown; null when the confirmation carries no evidence */
  wording: string | null;

  /** Where the consent was collected; null when the confirmation carries no evidence */
  source: string | null;

  /** The brand the person agreed to hear from; null when the confirmation carries no evidence */
  brand: string | null;

  /** When the consent was recorded */
  createdAt: Timestamp;
}

/** The evidence of consent collected outside sphericon (ADR 0077), with when the person gave it (ADR 0154) */
model ImportedConsentEvidence {
  ...ConsentEvidence;

  /** When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing */
  occurredAt?: Timestamp | null;
}

/** Request body for recording consent collected outside sphericon */
model CreateConfirmationInput {
  /** The Channel the consent is for: `email` or `sms`. A Telegram chat is its own opt-in and takes none */
  channel: ConsentChannel;

  /** What consented: an email address on `email`, a phone number with its country code on `sms` (stored in E.164) */
  @maxLength(320)
  destination: string;

  ...ImportedConsentEvidence;
}

// Consent narrows through /api and MCP, and widens only by the evidence of consent the customer
// collected (ADR 0016, 0077): there is deliberately no operation to resubscribe, to lift an opt-out
// or to lift a suppression. Do not add one.
@route("/suppressions")
@tag("Consent")
namespace Suppressions {
  /**
   * Suppress a destination so no surface sends to it (a manual Suppression).
   * Idempotent: an already-suppressed destination keeps its existing entry and
   * reason. Lifting a suppression is not available through the API.
   */
  // The suppressions:write scope needs suppressions:manage to be granted, and an
  // Agent connection's User holds it on every request, as on /site (ADR 0061).
  @post
  @requiresScopes(#[ApiTokenScope.suppressionsWrite])
  @effect(Effect.create)
  op create(@body body: CreateSuppressionInput):
    | {
        @statusCode statusCode: 201;
        @body body: SuppressionResource;
      }
    | Problem;
}

@route("/unsubscribes")
@tag("Consent")
namespace Unsubscribes {
  /**
   * Record that a destination unsubscribed from a sending source (default
   * `broadcasts`), for an opt-out that reached you by any route. Idempotent. Resubscribing is not
   * available through the API.
   */
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  op create(@body body: CreateUnsubscribeInput):
    | {
        @statusCode statusCode: 201;
        @body body: UnsubscribeResource;
      }
    | Problem;
}

@route("/confirmations")
@tag("Consent")
namespace Confirmations {
  /**
   * Record consent an email address or a phone number gave outside sphericon (a form of your own,
   * a verification service), as an `imported` confirmation with its evidence: the wording shown,
   * where it was collected and the brand. The evidence is kept in the immutable
   * `marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps its
   * confirmation unless the new one is stronger, so the answer is the confirmation that stands.
   * It does not lift an opt-out: only the person can, by a confirmation link or by texting START.
   * Consent given before the destination last withdrew it changes nothing and is refused with a
   * conflict.
   */
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  op create(@body body: CreateConfirmationInput):
    | {
        @statusCode statusCode: 201;
        @body body: ConfirmationResource;
      }
    | Problem;
}

@route("/contacts/{contactId}/confirmation-requests")
@tag("Consent")
namespace ConfirmationRequests {
  /**
   * Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it is
   * sent by a job through the Workspace's confirmation email, whose link records a Confirmation with
   * provenance `double_opt_in` when the person presses Confirm. An address that already holds a
   * Confirmation gets no mail and the answer is `confirmed` (200). 409 `confirmation_email_required`
   * while the Workspace has no confirmation email set up; 409 when the address opted out of
   * everything or is suppressed, naming which: soliciting a person who left is itself a violation,
   * and only the person returns, through a form or the Preference page. 422 when the contact has no
   * email address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: a
   * fourth is a 429 with `Retry-After`. It works whether or not the Workspace requires confirmed
   * opt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
   */
  @post
  @requiresScopes(#[ApiTokenScope.confirmationsSend])
  @effect(Effect.send)
  op create(@path contactId: EntityId):
    | {
        @statusCode statusCode: 202;
        @body body: ConfirmationRequestResult;
      }
    | {
        @statusCode statusCode: 200;
        @body body: ConfirmationRequestResult;
      }
    | Problem;
}

@route("/contacts/{contactId}/consent")
@tag("Consent")
namespace ContactConsents {
  /**
   * Read a contact's consent on every Channel it has a Destination on: its email address, its
   * phone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcast
   * meets it, the Confirmation (when and how the Destination consented, with the wording, source
   * and brand an import or the API brought), the Suppression that stands, every opt-out that
   * stands (the Sending source, when, how the person stopped, and the Broadcast or Automation of
   * the message whose link or button they used), and the Engagement tracking consent of each
   * Destination. An opt-out of one Automation is listed though the state reads `may_receive`. Each
   * Channel also gives the Consent history of every Destination whose consent facts are kept, the
   * ones the contact no longer holds (an email address an update replaced) included, in time order;
   * a Channel the contact has no Destination on now but had one reads `none` with its history alone.
   * Read this before recording an opt-out, so as not to record one that already stands.
   */
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op get(@path contactId: EntityId): ContactConsent | Problem;
}

/** An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported` */
model RecordEngagementTrackingInput {
  /** The Channel the consent is for */
  channel: EngagementTrackingChannel;

  /** The Destination that consented or refused: an email address on `email`, a phone number with its country code on `sms`, the Telegram user id a chat's Binding names on `telegram` */
  @maxLength(320)
  destination: string;

  ...EngagementTrackingObservationInput;
}

// A refusal of tracking applies from anyone; a grant applies only where no refusal stands, since
// only the person lifts a refusal (ADR 0121). There is deliberately no operation that lifts a
// `denied`: do not add one.
@tag("Consent")
namespace EngagementTracking {
  /**
   * Record whether a destination agreed to have its opens and clicks tracked, as an `imported`
   * consent collected outside sphericon (a consent banner, an account setting). A `denied` always
   * applies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`
   * is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing
   * `denied`: only the person can lift a refusal. An observation that occurred before the consent
   * standing changes nothing and is answered as `superseded`; of two of the same moment the
   * refusal wins.
   */
  @route("/engagement-tracking-consents")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.change)
  op create(@body body: RecordEngagementTrackingInput):
    | EngagementTrackingObservationResult
    | Problem;
}

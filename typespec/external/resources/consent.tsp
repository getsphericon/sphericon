using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Channel a destination can opt out on or confirm on */
enum ConsentChannel {
  email,
  telegram,
  sms,
  whatsapp,
}

/** A suppressed destination: no send surface delivers to it */
@example(EXAMPLE_SUPPRESSION)
@resource("suppressions")
@segment("suppressions")
model SuppressionResource {
  /** Unique identifier */
  @key("suppressionId")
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

/** A page of the Suppressions that stand, newest first by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[EXAMPLE_SUPPRESSION], totalItems: 1, totalPages: 1 })
model SuppressionPage is NumberedPage<SuppressionResource>;

/** Request body for suppressing a destination */
@example(#{ channel: SuppressionChannel.email, destination: "ann@example.com" })
model CreateSuppressionInput {
  /** The Channel to stop sending on; `email` when omitted */
  channel?: SuppressionChannel = SuppressionChannel.email;

  /** What to stop sending to: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164) */
  @maxLength(320)
  destination: string;
}

/** A per-sending-source opt-out of marketing */
@example(EXAMPLE_UNSUBSCRIBE)
@resource("unsubscribes")
@segment("unsubscribes")
model UnsubscribeResource {
  /** Unique identifier */
  @key("unsubscribeId")
  id: EntityId;

  /** The Channel the opt-out is on */
  channel: ConsentChannel;

  /** Normalized destination: the lower-cased email address, the Telegram user id, or the phone number in E.164 */
  destination: string;

  /** The sending source opted out of */
  sendingSource: SendingSource;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other */
  returnedByCapture: boolean;
}

/** A page of Unsubscribes, newest first by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[EXAMPLE_UNSUBSCRIBE], totalItems: 1, totalPages: 1 })
model UnsubscribePage is NumberedPage<UnsubscribeResource>;

/** Request body for recording an unsubscribe */
@example(#{
  channel: ConsentChannel.email,
  destination: "ann@example.com",
  sendingSource: #{ kind: SendingSourceKind.broadcasts },
})
model CreateUnsubscribeInput {
  /** The Channel the destination opted out on; `email` when omitted */
  channel?: ConsentChannel = ConsentChannel.email;

  /** What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace */
  @maxLength(320)
  destination: string;

  /** The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ "kind": "topic", "topicId": "…" }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace's messages on the Channel */
  sendingSource?: SendingSourceInput;
}

/** The answer of a lift of an opt-out (ADR 0270) */
@example(#{ lifted: true })
model LiftUnsubscribeResult {
  /** Whether an opt-out was lifted: false when none of that Sending source stood */
  lifted: boolean;
}

/** A recorded consent of a destination on a Channel (ADR 0077): on `sms` a text goes only to a number that has one */
@example(EXAMPLE_CONFIRMATION)
@resource("confirmations")
@segment("confirmations")
model ConfirmationResource {
  /** Unique identifier */
  @key("confirmationId")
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

  /** Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures */
  captured: boolean;
}

/** A page of Confirmations, newest first by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[EXAMPLE_CONFIRMATION], totalItems: 1, totalPages: 1 })
model ConfirmationPage is NumberedPage<ConfirmationResource>;

/** The evidence of consent collected outside sphericon (ADR 0077), with when the person gave it (ADR 0154) */
model ImportedConsentEvidence {
  ...ConsentEvidence;

  /** When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing */
  occurredAt?: Timestamp | null;
}

/** Request body for recording consent collected outside sphericon */
@example(#{
  channel: ConsentChannel.sms,
  destination: "+14155550100",
  wording: "I agree to receive text messages from Acme.",
  source: "Checkout page",
  brand: "Acme",
})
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
// or to lift a suppression. Do not add one. The one exception is `UnsubscribeLifts.create` (ADR 0270): it
// lifts an email opt-out an API token recorded, and it is no MCP tool.
@tag("Consent")
namespace Suppressions {
  /**
   * Suppress a destination so no surface sends to it (a manual Suppression).
   * Idempotent: an already-suppressed destination keeps its existing entry and
   * reason. Lifting a suppression is not available through the API.
   */
  @summary("Suppress a Destination")
  // The suppressions:write scope needs suppressions:manage to be granted, and an
  // Agent connection's User holds it on every request, as on /ui (ADR 0061).
  @post
  @requiresScopes(#[ApiTokenScope.suppressionsWrite])
  @effect(Effect.create)
  @createsResource(SuppressionResource)
  @autoRoute
  op create(
    ...ResourceCollectionParameters<SuppressionResource>,
    ...IdempotencyKeyHeader,
    @body body: CreateSuppressionInput,
  ): Created<SuppressionResource> | ApiProblem;

  /** List the Suppressions that stand, a page at a time. A lifted one is not listed. The list has no address filter: an address is looked up with `POST /destination-lookups`. */
  @summary("List Suppressions")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  @listsResource(SuppressionResource)
  @autoRoute
  op list(
    ...ResourceCollectionParameters<SuppressionResource>,
    ...NumberedQuery,
  ): RateLimited<SuppressionPage> | ApiProblem;

  /** Read a Suppression that stands by its id, the one a create answered */
  @summary("Read a Suppression")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op get(...ResourceParameters<SuppressionResource>):
    | RateLimited<SuppressionResource>
    | ApiProblem;
}

// A calculation or a request on a noun with no id: there is nothing to `@key`. The routes of its operations extend it.
@route("/unsubscribe-lifts")
@tag("Consent")
namespace UnsubscribeLifts {
  /**
   * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your own
   * account page. The body names the Channel (`email` only), the address and the Sending source
   * (`broadcasts` if omitted). The lift only applies to that source. For example, lifting
   * `broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409
   * `unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a success
   * that lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records no
   * Confirmation: a Workspace that requires confirmed opt-in still needs one for an address that left
   * everything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves a
   * Broadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order of
   * consent observations (ADR 0154) at the time of the call. It is not an MCP tool.
   */
  @summary("Lift an Unsubscribe")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.change)
  op create(...IdempotencyKeyHeader, @body body: CreateUnsubscribeInput):
    | RateLimited<LiftUnsubscribeResult>
    | ApiProblem;
}

@tag("Consent")
namespace Unsubscribes {
  /**
   * Record that a destination unsubscribed from a sending source, for an opt-out that reached you
   * by any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,
   * an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`
   * and may be left out. Idempotent. An opt-out recorded by an
   * API token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connection
   * records is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`
   * one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
   */
  @summary("Record an Unsubscribe")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  @createsResource(UnsubscribeResource)
  @autoRoute
  op create(
    ...ResourceCollectionParameters<UnsubscribeResource>,
    ...IdempotencyKeyHeader,
    @body body: CreateUnsubscribeInput,
  ): Created<UnsubscribeResource> | ApiProblem;

  /** List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`. */
  @summary("List Unsubscribes")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  @listsResource(UnsubscribeResource)
  @autoRoute
  op list(
    ...ResourceCollectionParameters<UnsubscribeResource>,
    ...NumberedQuery,
  ): RateLimited<UnsubscribePage> | ApiProblem;

  /** Read an Unsubscribe by its id, the one a create answered */
  @summary("Read an Unsubscribe")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op get(...ResourceParameters<UnsubscribeResource>):
    | RateLimited<UnsubscribeResource>
    | ApiProblem;
}

/** Request body for a link to a person's Preference page: the address travels in the body, never in a URL */
@example(#{ email: "ann@example.com" })
model CreatePreferenceLinkInput {
  /** The person's email address, which the person signed in to your product with */
  @maxLength(320)
  email: string;
}

/** A link to one email address's Preference page, for a button in your own product */
@example(#{
  url: "https://acme.example.com/e/u/Zk3p9QxL2mTtEXAMPLETOKEN",
  expiresAt: "2026-04-13T09:30:00Z",
})
model PreferenceLinkResource {
  /** The link to put behind your button. The token is shown only here: treat the link as a secret until it lapses. */
  url: string;

  /** When the link stops opening the page, 24 hours after it is made */
  expiresAt: Timestamp;
}

// A link to the Preference page that only narrows (ADR 0278). It is no MCP tool: an agent has no
// person to hand it to.
@route("/preference-links")
@tag("Consent")
namespace PreferenceLinks {
  /**
   * Make a link to the Preference page of an email address, for the "Email settings" button of your
   * own product (ADR 0278). It is valid for 24 hours. The page it opens lists what the address
   * receives and lets the person leave a Sending source at once, with the `via` `link` and no
   * message credited. It never widens: a return to a source, or from everything, sends the fresh
   * link to the address first, as from a message older than 7 days, and the person finishes there.
   * After 24 hours the link opens the page for an invalid link, which says to ask for a new one
   * where the person came from. The answer is the same whether or not a Contact holds the address,
   * and nothing is recorded. The address is never in the URL, and the link carries it sealed. It is
   * not an MCP tool.
   */
  @summary("Create a Preference page link")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  op create(...IdempotencyKeyHeader, @body body: CreatePreferenceLinkInput):
    | RateLimited<PreferenceLinkResource>
    | ApiProblem;
}

@tag("Consent")
namespace Confirmations {
  /**
   * Record consent an email address or a phone number gave outside sphericon (a form of your own,
   * a verification service), as an `imported` confirmation with its evidence: the wording shown,
   * where it was collected and the brand. The evidence is kept in the immutable
   * `email.confirmed` or `sms.confirmed` event. A destination already confirmed keeps its
   * confirmation unless the new one is stronger, so the answer is the confirmation that stands.
   * It does not lift an opt-out: only the person can, by a confirmation link or by texting START.
   * Consent given before the destination last withdrew it changes nothing and is refused with a
   * conflict.
   */
  @summary("Record a Confirmation")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.create)
  @createsResource(ConfirmationResource)
  @autoRoute
  op create(
    ...ResourceCollectionParameters<ConfirmationResource>,
    ...IdempotencyKeyHeader,
    @body body: CreateConfirmationInput,
  ): Created<ConfirmationResource> | ApiProblem;

  /** List the Confirmations, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`. */
  @summary("List Confirmations")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  @listsResource(ConfirmationResource)
  @autoRoute
  op list(
    ...ResourceCollectionParameters<ConfirmationResource>,
    ...NumberedQuery,
  ): RateLimited<ConfirmationPage> | ApiProblem;

  /** Read a Confirmation by its id, the one a create answered */
  @summary("Read a Confirmation")
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op get(...ResourceParameters<ConfirmationResource>):
    | RateLimited<ConfirmationResource>
    | ApiProblem;
}

@tag("Consent")
namespace ConfirmationRequests {
  /**
   * Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it is
   * sent by a job through the Workspace's confirmation email, whose link records a Confirmation with
   * provenance `double_opt_in` when the person presses Confirm. An address that already holds a
   * Confirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`
   * while the Workspace has no confirmation email set up; 409 when the address opted out of
   * everything or is suppressed, naming which: soliciting a person who left is itself a violation,
   * and only the person returns, through a form or the Preference page. 400 when the contact has no
   * email address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: a
   * fourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for an
   * address across all its Workspaces. It works whether or not the Workspace requires confirmed
   * opt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
   */
  @summary("Send a Confirmation request")
  @post
  @requiresScopes(#[ApiTokenScope.confirmationsSend])
  @effect(Effect.send)
  @action("confirmation-requests")
  @autoRoute
  op create(...ResourceParameters<ContactResource>, ...IdempotencyKeyHeader):
    | {
        ...ApiResponseHeaders;
        ...IdempotentReplayHeader;
        @statusCode statusCode: 200;
        @body body: ConfirmationRequestResult;
      }
    | ApiProblem;
}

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
  @summary("Read a Contact's consent")
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  @action("consent")
  @autoRoute
  op get(...ResourceParameters<ContactResource>):
    | RateLimited<ContactConsent>
    | ApiProblem;
}

/** An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`: a grant or a refusal, by the operation it is sent to */
@example(#{
  channel: EngagementTrackingChannel.email,
  destination: "ann@example.com",
})
model RecordEngagementTrackingInput {
  /** The Channel the consent is for */
  channel: EngagementTrackingChannel;

  /** The Destination that consented or refused: an email address on `email`, a phone number with its country code on `sms`, the Telegram user id a chat's Binding names on `telegram` */
  @maxLength(320)
  destination: string;

  /** When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now */
  occurredAt?: Timestamp | null;
}

/** An Engagement tracking consent as it is recorded (ADR 0120): the row the lookup and the Workspace's default read */
@example(EXAMPLE_TRACKING_RESOURCE)
model EngagementTrackingConsentResource {
  /** Unique identifier */
  id: EntityId;

  /** The Channel the consent is on */
  channel: EngagementTrackingChannel;

  /** Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram` */
  destination: string;

  /** Whether the Destination agreed to be tracked */
  state: EngagementTrackingState;

  /** Who recorded the consent */
  provenance: EngagementTrackingProvenance;

  /** When the consent was first recorded */
  createdAt: Timestamp;

  /** When the consent last changed */
  updatedAt: Timestamp;

  /** Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures */
  capturedGrant: boolean;
}

/** A page of Engagement tracking consents, newest first by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[EXAMPLE_TRACKING_RESOURCE], totalItems: 1, totalPages: 1 })
model EngagementTrackingConsentPage
  is NumberedPage<EngagementTrackingConsentResource>;

/** The answer to recording an Engagement tracking consent: what became of the observation and the consent that stands after it, with the id the consent is read by */
@example(#{
  id: "et_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  outcome: EngagementTrackingOutcome.applied,
  consent: EXAMPLE_TRACKING_CONSENT,
})
model RecordedEngagementTrackingConsent {
  /** The id of the consent that stands, read at the `Location` of the answer */
  id: EntityId;

  ...EngagementTrackingObservationResult;
}

// A refusal of tracking applies from anyone; a grant applies only where no refusal stands, since
// only the person lifts a refusal (ADR 0121). There is deliberately no operation that lifts a
// `denied`: do not add one.
@route("/engagement-tracking-grants")
@tag("Consent")
namespace EngagementTrackingGrants {
  /**
   * Record that a destination agreed to have its opens and clicks tracked, as an `imported`
   * consent collected outside sphericon (a consent banner, an account setting). It is kept in
   * `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing
   * refusal: only the person can lift one. An observation that occurred before the consent
   * standing changes nothing and is answered as `superseded`.
   */
  @summary("Record consent to Engagement tracking")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.change)
  op create(
    ...IdempotencyKeyHeader,
    @body body: RecordEngagementTrackingInput,
  ): Created<RecordedEngagementTrackingConsent> | ApiProblem;
}

// The consent is a stored row addressed by its own id, with no resource model carrying a `@key`. The routes of its operations extend it.
@route("/engagement-tracking-refusals")
@tag("Consent")
namespace EngagementTrackingRefusals {
  /**
   * Record that a destination refused to have its opens and clicks tracked, as an `imported`
   * consent collected outside sphericon. A refusal always applies, and is kept in the immutable
   * `<channel>.engagement_tracking_denied` event. An observation that occurred before the consent
   * standing changes nothing and is answered as `superseded`; of two of the same moment the
   * refusal wins.
   */
  @summary("Record a refusal of Engagement tracking")
  @post
  @requiresScopes(#[ApiTokenScope.contactsWrite])
  @effect(Effect.change)
  op create(
    ...IdempotencyKeyHeader,
    @body body: RecordEngagementTrackingInput,
  ): Created<RecordedEngagementTrackingConsent> | ApiProblem;
}

@tag("Consent")
namespace EngagementTracking {
  /** List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`. */
  @summary("List Engagement tracking consents")
  // The consent is a stored row addressed by its own id, with no resource model carrying a `@key`.
  @route("/engagement-tracking-consents")
  @list
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op list(...NumberedQuery):
    | RateLimited<EngagementTrackingConsentPage>
    | ApiProblem;

  /** Read an Engagement tracking consent by its id, the one a create answered */
  @summary("Read an Engagement tracking consent")
  // The consent is a stored row addressed by its own id, with no resource model carrying a `@key`.
  @route("/engagement-tracking-consents/{engagementTrackingConsentId}")
  @get
  @requiresScopes(#[ApiTokenScope.contactsRead])
  op get(
    /** The id of the engagement tracking consent */
    @path engagementTrackingConsentId: EntityId,
  ): RateLimited<EngagementTrackingConsentResource> | ApiProblem;
}

/** Request body for looking up a Destination: the address travels in the body, never in a URL */
@example(#{ channel: ConsentChannel.email, destination: "ann@example.com" })
model LookupDestinationInput {
  /** The Channel of the Destination; `email` when omitted */
  channel?: ConsentChannel = ConsentChannel.email;

  /** The Destination: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (matched in E.164) */
  @maxLength(320)
  destination: string;
}

/** Everything the app holds about one Destination, whether or not a Contact holds it: the state the send path acts on */
@example(#{
  channel: ConsentChannel.email,
  destination: "ann@example.com",
  suppression: EXAMPLE_SUPPRESSION,
  confirmation: null,
  unsubscribes: #[EXAMPLE_UNSUBSCRIBE],
  engagementTracking: EXAMPLE_TRACKING_CONSENT,
})
model DestinationState {
  /** The Channel of the Destination */
  channel: ConsentChannel;

  /** The Destination as it is stored: the lower-cased email address, the Telegram user id, or the phone number in E.164 */
  destination: string;

  /** The Suppression that stands; null when none does. A suppressed Destination receives nothing from any surface */
  suppression: SuppressionResource | null;

  /** The Confirmation the Destination holds; null when it has none */
  confirmation: ConfirmationResource | null;

  /** Every opt-out that stands, by Sending source; empty when there is none */
  unsubscribes: UnsubscribeResource[];

  /** The Engagement tracking consent, `default` where none is recorded */
  engagementTracking: EngagementTrackingConsent;
}

// A calculation or a request on a noun with no id: there is nothing to `@key`. The routes of its operations extend it.
@route("/destination-lookups")
@tag("Consent")
namespace DestinationLookups {
  /**
   * Look up the state of a Destination by its address, which travels in the body so that no
   * personal data is in a URL: its Suppression, its Confirmation, its Unsubscribes and its
   * Engagement tracking consent in one answer. It works for an address no Contact holds, such as
   * one suppressed before the person signed up, and it answers the rows the send path reads. It
   * only reads and takes no `Idempotency-Key`.
   */
  @summary("Look up a Destination")
  @post
  @requiresScopes(#[ApiTokenScope.contactsRead])
  @effect(Effect.read)
  op create(@body body: LookupDestinationInput):
    | RateLimited<DestinationState>
    | ApiProblem;
}

/** An example Suppression */
const EXAMPLE_SUPPRESSION: SuppressionResource = #{
  id: "sp_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  channel: SuppressionChannel.email,
  destination: "ann@example.com",
  reason: SuppressionReason.manual,
  createdAt: "2026-03-14T09:30:00Z",
};

/** An example Unsubscribe */
const EXAMPLE_UNSUBSCRIBE: UnsubscribeResource = #{
  id: "un_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  channel: ConsentChannel.email,
  destination: "ann@example.com",
  sendingSource: #{ kind: SendingSourceKind.broadcasts },
  returnedByCapture: false,
  createdAt: "2026-03-14T09:30:00Z",
};

/** An example Confirmation */
const EXAMPLE_CONFIRMATION: ConfirmationResource = #{
  id: "cf_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  channel: ConsentChannel.sms,
  destination: "+14155550100",
  provenance: ConfirmationProvenance.imported,
  wording: "I agree to receive text messages from Acme.",
  source: "Checkout page",
  brand: "Acme",
  captured: false,
  createdAt: "2026-03-14T09:30:00Z",
};

/** An example Engagement tracking consent of one Destination */
const EXAMPLE_TRACKING_CONSENT: EngagementTrackingConsent = #{
  channel: EngagementTrackingChannel.email,
  destination: "ann@example.com",
  state: EngagementTrackingReading.granted,
  provenance: EngagementTrackingProvenance.imported,
  effective: EngagementTrackingDecision.track,
  capturedGrant: false,
  updatedAt: "2026-03-14T09:30:00Z",
};

/** An example recorded Engagement tracking consent */
const EXAMPLE_TRACKING_RESOURCE: EngagementTrackingConsentResource = #{
  id: "et_01HZX3K8M2Q7V4N9P5R6T1WYAB",
  channel: EngagementTrackingChannel.email,
  destination: "ann@example.com",
  state: EngagementTrackingState.granted,
  provenance: EngagementTrackingProvenance.imported,
  capturedGrant: false,
  createdAt: "2026-03-14T09:30:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

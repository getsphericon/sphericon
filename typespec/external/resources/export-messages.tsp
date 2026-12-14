using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * One row of the Outbound messages stream: the delivery record of one send, whichever
 * surface asked for it, once it has an Outcome. It carries provenance and outcome only, never a subject or a body.
 * A row is delivered again whenever it changes (a change of its delivery state, an Erasure clearing the
 * destination and the Contact, a withdrawal of its tracking).
 */
model ExportMessageRow {
  /** Unique identifier */
  id: EntityId;

  /** Which surface asked for the send: `broadcast`, `automation`, `transactional` or `confirmation` (a double opt-in confirmation email) */
  kind: string;

  /** Delivery channel */
  channel: string;

  /** Lower-cased destination address; absent once an Erasure anonymized the row */
  destination: string | null;

  /** The message's Outcome, never `pending`: a claim the provider has not answered is not in the stream until it has one (`sent`, `delivered`, `bounced`, `skipped`, `failed` or `unconfirmed`) */
  deliveryState: string;

  /** Why a `skipped` message was skipped; absent on every other delivery state */
  skippedReason: SkippedReason | null;

  /** What a `failed` message failed with, in the provider's or the renderer's words; absent on every other delivery state */
  failure: string | null;

  /** The Contact the destination resolved to; absent for a stranger or after an Erasure */
  contactId: EntityId | null;

  /** The Broadcast the message belongs to */
  broadcastId: EntityId | null;

  /** The Automation the message belongs to */
  automationId: EntityId | null;

  /** The Automation run that sent the message */
  automationRunId: EntityId | null;

  /** The number of the Automation version that sent the message */
  automationVersion: int32 | null;

  /** The id of the Automation Step that sent the message, the same in every version */
  automationStepId: StepId | null;

  /** The Integration the message went out through */
  integrationId: EntityId | null;

  /** The Template a transactional send referenced */
  templateId: EntityId | null;

  /** The kind of the unsubscribe Sending source, whose Automation is `automationId`; absent for a transactional or confirmation send */
  sendingSource: SendingSourceKind | null;

  /** Domain of the effective From address */
  sendingDomain: string | null;

  /** The provider's id for the accepted message */
  providerMessageId: string | null;

  /** When the send was claimed, before the provider was called */
  claimedAt: Timestamp;

  /** When the provider accepted the message */
  sentAt: Timestamp | null;

  /** When the provider first reported the message delivered */
  deliveredAt: Timestamp | null;

  /** When the provider first reported the message bounced */
  bouncedAt: Timestamp | null;

  /** When the provider reported the message undelivered (SMS); a message delivered first is never undelivered after */
  undeliveredAt: Timestamp | null;

  /** The provider's error code of the undelivered report (Twilio's ErrorCode) */
  undeliveredCode: string | null;

  /** When the provider first reported a spam complaint about the message */
  complainedAt: Timestamp | null;

  /** When the recipient first opened the message (a person, not a mail client) */
  openedAt: Timestamp | null;

  /** When the recipient first clicked a link of the message (a person, not a mail client) */
  clickedAt: Timestamp | null;

  /** True when the message went through a Test inbox: captured, not delivered */
  captured: boolean;

  /** Whether the message went out tracked (ADR 0120): an open pixel and tracked links; false for a message no render decided (skipped before its render, or not rendered yet). A message is tracked while this holds and no withdrawal is recorded. */
  tracked: boolean;

  /** When a render decided whether the message goes out tracked; null for a message no render decided, and for one sent before the moment was recorded, which went out tracked. */
  trackingDecidedAt?: Timestamp | null;

  /** When the message's tracking was withdrawn (a refusal of its Destination, or the Workspace's default turned to `dont_track`); absent while it was not. Once set it never clears. */
  trackingWithdrawnAt: Timestamp | null;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last change timestamp: the cursor column and the version of the row */
  updatedAt: Timestamp;
}

namespace Export {
  /**
   * Read the Workspace's Outbound messages, oldest change first (Enterprise; needs the
   * `export:read` scope). Each line of the body is an `ExportMessageRow`; every key is
   * always present.
   */
  @get
  @route("/messages")
  @requiresScopes(#[ApiTokenScope.exportRead])
  op messages(...ExportPageQuery): ExportPage | ApiProblem;
}

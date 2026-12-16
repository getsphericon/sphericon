using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** The SMS Confirmation of a contact's phone: when and how the number consented, with the evidence it carries */
model SmsConfirmation {
  /** How the consent was obtained */
  provenance: ConfirmationProvenance;

  /** The consent wording the person was shown; null when the confirmation carries no evidence */
  wording: string | null;

  /** Where the consent was collected; null when the confirmation carries no evidence */
  source: string | null;

  /** The brand the person agreed to hear from; null when the confirmation carries no evidence */
  brand: string | null;

  /** When the consent was recorded */
  confirmedAt: Timestamp;
}

/** The opt-out of a contact's phone from every SMS of the Workspace: when, and how the person stopped */
model SmsOptOut {
  /** How the person stopped: a STOP texted to the Workspace (keyword), a text's unsubscribe link (link), a send Twilio refused because the number had texted STOP to the sender there (refused_send), recorded by hand (manual), brought by an import (imported), or carried over when the Contact's phone changed (address_change) */
  via: OptOutVia;

  /** When the phone opted out */
  optedOutAt: Timestamp;
}

/** Whether a contact's phone may be texted (ADR 0077): its SMS Confirmation and its SMS opt-out, both keyed by the number */
model SmsConsent {
  /** The contact's phone in E.164; null when it has none, and then nothing else is */
  phone: string | null;

  /** The phone's SMS Confirmation; null when the number never consented, and a text does not go to it */
  confirmation: SmsConfirmation | null;

  /** The phone's opt-out of every SMS of the Workspace; null while it has none */
  optOut: SmsOptOut | null;
}

@route("/workspaces/{workspaceId}/contacts/{contactId}")
@tag("Site SMS consent")
namespace SiteSmsConsents {
  /**
   * Record consent the contact's phone gave outside sphericon, as an `imported` SMS Confirmation
   * with its evidence (the same as `POST /api/confirmations`). A stronger Confirmation already on
   * the number stays. It does not lift an opt-out. 400 when the contact has no phone.
   */
  @route("/sms-confirmations")
  @post
  @requiresPermissions(#[])
  op confirm(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @body body: ConsentEvidence,
  ): SmsConsent | Problem;
}

@route("/workspaces/{workspaceId}/contacts/{contactId}/consent")
@tag("Site Consent")
namespace SiteContactConsents {
  /**
   * Read the contact's consent on every Channel it has a Destination on: the Channel state, the
   * Confirmation with its evidence, the Suppression, every standing opt-out with its Sending
   * source, when, how and the message it answered, the Engagement tracking consent, and the
   * Consent history of each Destination, past ones included, as the API's consent read of a
   * contact gives them
   */
  @get
  @requiresPermissions(#[])
  op get(@path workspaceId: EntityId, @path contactId: EntityId):
    | ContactConsent
    | Problem;
}

/** An opt-out a contact made by another route (a call, a reply), as a member records it from the contact's page */
model ContactOptOutInput {
  /** The Channel of the contact's Destination that opted out */
  channel: ChannelStateChannel;

  /** The Sending source the person left: on `email` `broadcasts`, `everything` or an unarchived Automation of the Workspace whose live version has an email step; on `sms` and `telegram` `everything` only */
  sendingSource: SendingSourceInput;
}

// Consent narrows from the contact's page and widens only by the evidence of consent (ADR 0077):
// there is deliberately no operation that lifts an opt-out, which only the person does (ADR 0121).
@route("/workspaces/{workspaceId}/contacts/{contactId}/opt-outs")
@tag("Site Consent")
namespace SiteContactOptOuts {
  /**
   * Record an opt-out the contact made by another route (a call, a reply) of its Destination on a
   * Channel, by hand (`manual`), as the API's unsubscribe does: on `email` its address, on `sms` its
   * phone, and on `telegram` the Telegram user of each of its chats. An email opt-out blocks the
   * covered email sends and can end an Enrollment when it matches a configured exit event.
   * Idempotent. Only the person can undo it. 400 when the contact
   * has no Destination on the Channel, for a source the Channel does not take, and for an Automation
   * that is archived, sends no email or is not the Workspace's. Answers no body: the contact's
   * consent is read after it.
   */
  @post
  @requiresPermissions(#[])
  op create(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @body body: ContactOptOutInput,
  ): NoContentResponse | Problem;
}

@route("/workspaces/{workspaceId}/contacts/{contactId}/confirmation-requests")
@tag("Site Consent")
namespace SiteConfirmationRequests {
  /**
   * Send the contact a double opt-in confirmation email (ADR 0013), as the API's confirmation
   * request of a contact does: `confirmed` (200) when the address already
   * holds a Confirmation, 409 `confirmation_email_required` while the confirmation email is not set
   * up, 409 naming an opt-out of everything or a Suppression, 429 past 3 emails to the address in 24
   * hours.
   */
  @post
  @requiresPermissions(#[])
  op create(@path workspaceId: EntityId, @path contactId: EntityId):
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

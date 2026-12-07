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
  /** How the person stopped: a STOP texted to the Workspace (keyword), a text's unsubscribe link (link), a send Twilio refused because the number had texted STOP to the sender there (refused_send), recorded by hand (manual), or brought by an import (imported) */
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
   * the number stays. It does not lift an opt-out. 422 when the contact has no phone.
   */
  @route("/sms-confirmations")
  @post
  @requiresPermissions(#[])
  op confirm(
    @path workspaceId: EntityId,
    @path contactId: EntityId,
    @body body: ConsentEvidence,
  ): SmsConsent | Problem;

  /**
   * Record an SMS opt-out that reached you by another route (an email, a call): the contact's
   * number gets no more texts from the Workspace. Idempotent. 422 when the contact has no phone.
   */
  @route("/sms-opt-outs")
  @post
  @requiresPermissions(#[])
  op optOut(@path workspaceId: EntityId, @path contactId: EntityId):
    | SmsConsent
    | Problem;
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

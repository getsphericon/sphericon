namespace Sphericon;

/** How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on). A Confirmation is replaced only by a stronger one. */
enum ConfirmationProvenance {
  double_opt_in,
  keyword,
  imported,
  grandfathered,
}

/** The evidence of consent collected outside sphericon (ADR 0077), kept in the immutable `sms.confirmed` Event to answer a proof request */
model ConsentEvidence {
  /** The consent wording the person was shown and agreed to */
  @minLength(1)
  @maxLength(2000)
  wording: string;

  /** Where the consent was collected: a form, a page, a checkout, a verification service */
  @minLength(1)
  @maxLength(500)
  source: string;

  /** The brand the person agreed to hear from */
  @minLength(1)
  @maxLength(255)
  brand: string;
}

/** How a person stopped on a Channel other than email (ADR 0077): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link (link), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or through the API, which reached the Workspace by another route (manual), or one brought by an import from another platform (imported) */
enum OptOutVia {
  keyword,
  button,
  block,
  link,
  refused_send,
  manual,
  imported,
}

/** What a Sending source is: every message of the Workspace on the Channel, the scope of a person who leaves entirely (everything); all Broadcasts, which share one scope (broadcasts); or one Automation (automation) */
enum SendingSourceKind {
  everything,
  broadcasts,
  automation,
}

/** A Sending source, the unit a Destination opts out of: a kind and, for `automation`, the Automation's id */
model SendingSource {
  kind: SendingSourceKind;

  /** The Automation of an `automation` source; absent on every other kind */
  automationId?: EntityId;
}

/** A Sending source a request names (ADR 0148) */
model SendingSourceInput is SendingSource;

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

/** What became of a Confirmation request (ADR 0013): its email is on its way (`accepted`), or the address already holds a Confirmation and gets none (`confirmed`) */
enum ConfirmationRequestStatus {
  accepted,
  confirmed,
}

/** The answer to a Confirmation request */
model ConfirmationRequestResult {
  /** Whether a confirmation email is on its way or the address is confirmed already */
  status: ConfirmationRequestStatus;
}

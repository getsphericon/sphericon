namespace Sphericon;

/** How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact's previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one. */
enum ConfirmationProvenance {
  double_opt_in,
  keyword,
  imported,
  grandfathered,
  carried,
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

/** How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277) */
enum OptOutVia {
  keyword,
  button,
  block,
  link,
  one_click,
  refused_send,
  manual,
  api,
  imported,
  address_change,
  merge,
  action,
}

/** How a person returned to a Sending source */
enum ConsentReturnVia {
  confirmation,
  page,
  api,
  start,
  unblock,
}

/** What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276) */
enum SendingSourceKind {
  everything,
  broadcasts,
  automation,
  topic,
}

/** A Sending source, the unit a Destination opts out of: a kind and, for `automation`, the Automation's id, for `topic`, the Topic's id */
model SendingSource {
  kind: SendingSourceKind;

  /** The Automation of an `automation` source; absent on every other kind */
  automationId?: EntityId;

  /** The Topic of a `topic` source; absent on every other kind */
  topicId?: EntityId;
}

/** A Sending source a request names (ADR 0148) */
model SendingSourceInput is SendingSource;

/** What became of a Confirmation request (ADR 0013): its email is on its way (`sent`), or the address already holds a Confirmation and is verified, and gets none (`alreadyConfirmed`) */
enum ConfirmationRequestOutcome {
  sent,
  alreadyConfirmed,
}

/** The answer to a Confirmation request */
@example(#{ outcome: ConfirmationRequestOutcome.sent })
model ConfirmationRequestResult {
  /** Whether a confirmation email is on its way or the address is confirmed already */
  outcome: ConfirmationRequestOutcome;
}

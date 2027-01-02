using TypeSpec.Http;

namespace Sphericon;

// Public, session-less actions behind the signed tokens in marketing emails. The
// token is the credential, so these are NoAuth and not workspace-scoped. The email
// links themselves (GET /e/u/{token}, GET /e/confirm/{token}) stay outside this
// contract: they only redirect to the SPA pages that call these operations.

// Links a browser follows from a mail, each carrying its token, which keep their paths (ADR 0036, ADR 0330); the routes of its operations extend it.
@route("/confirmations")
@tag("Site Consent")
namespace SitePublicConfirmations {
  /** Perform a double opt-in confirmation (ADR 0013), which verifies the address too while the
   * contact has it (ADR 0428). The deliberate human act behind the confirmation page's button. Repeating it is a no-op. 410 means the
   * link has expired, so the page offers to sign up again; 400 is an invalid token. */
  @useAuth(NoAuth)
  @post
  @route("/{token}")
  @rateLimited("human")
  op perform(@path @secret token: string):
    | NoContentResponse
    | SiteErrorResponse;

  /** Read what the confirmation page shows for a link (ADR 0013): whether it has expired, the
   * Workspace's name and its Brand kit as it stands. A link past its 7 days still names its
   * Workspace, so the page of an expired link is in its brand and offers a new one; 400 is an
   * invalid token. */
  @useAuth(NoAuth)
  @get
  @route("/{token}")
  @rateLimited("human")
  op read(@path @secret token: string):
    | SiteConfirmationPage
    | SiteErrorResponse;

  /** Send a new confirmation link, from the page of an expired one (ADR 0013): a request the person
   * makes, which only a Suppression of the address stops. The answer is the same whether or not a
   * mail goes out (an address over its limit, suppressed, or no longer the contact's), so the page
   * says nothing about an address; `alreadyConfirmed` when it holds a Confirmation and has nothing left to verify. 409
   * `confirmation_email_required` while the Workspace has no confirmation email set up. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/renewals")
  @rateLimited("human")
  op createRenewal(@path @secret token: string):
    | {
        @statusCode statusCode: 202;
        @body body: ConfirmationRequestResult;
      }
    | SiteErrorResponse;
}

/** The Brand kit of a public page, as it stands */
model SitePublicBrand {
  /** The brand color: buttons and links, #rrggbb */
  accentColor: string;

  /** The color of text, #rrggbb */
  textColor: string;

  /** The page's background color, #rrggbb */
  backgroundColor: string;

  /** The CSS font-family list of body text */
  bodyFont: string;

  /** The text color of a button, #rrggbb */
  buttonTextColor: string;

  /** The corner radius of a button, in pixels */
  buttonRadius: int32;

  /** The absolute URL of the logo; empty for none */
  logoUrl: string;
}

/** What the confirmation page of a link shows */
model SiteConfirmationPage {
  /** The link is past its 7 days: it confirms nothing, and the page offers a new one */
  expired: boolean;

  /** The name of the Workspace that sent the link */
  workspaceName: string;

  /** The Workspace's Brand kit, read now */
  brand: SitePublicBrand;
}

/** The label for a single Destination, safe to show to a holder of a forwarded link. */
model SiteMaskedDestination {
  /** Email with most of the local part hidden, the Telegram bot's username, or the last two SMS digits. */
  label: string;
}

enum SitePreferenceSourceState {
  receiving,
  opted_out,
}

model SitePreferenceSource {
  source: SendingSource;

  /** A recipient-facing Public name, present for an Automation with a Public name. */
  publicName?: string;

  state: SitePreferenceSourceState;

  /** How the email everything choice returns, when its opt-out stands. */
  widening?: SitePreferenceWidening;

  /** True for an Automation under a Topic that stands opted out: the Topic already stops it, so it offers no return of its own. */
  covered: boolean;
}

/** A Topic that is not archived (ADR 0276), whether or not the Destination received from it, with the Automations under it that the page lists. */
model SitePreferenceTopic {
  /** The Topic as a source; its publicName is the Topic's name. */
  source: SitePreferenceSource;

  automations: SitePreferenceSource[];
}

enum SitePreferenceChannel {
  ...SiteAnalyticsChannel,
}

enum SitePreferenceChannelStop {
  start_keyword,
  bot_start,
}

/** How the email everything choice returns its opt-out: on the spot, through a Confirmation request, or not at all. */
enum SitePreferenceWidening {
  direct,
  confirmation_request,
  unavailable,
}

enum SitePreferenceWideningReason {
  cannot_deliver,
  no_sender,
}

/** How the page returns an opt-out or grants Engagement tracking: on the spot, through a fresh link sent to the Destination, or not at all. */
enum SitePreferenceGrant {
  direct,
  fresh_link,
  unavailable,
}

/** Engagement tracking consent for the masked Destination and how the recipient can grant it. */
model SitePreferenceTracking {
  state: EngagementTrackingReading;
  effective: EngagementTrackingDecision;
  grant: SitePreferenceGrant;
  grantReason?: SitePreferenceWideningReason;
}

model SitePreferencePage {
  /** A Test send or Preview link. Test links have no Destination and cannot change anyone's consent. */
  test: boolean;

  workspaceName: string;
  brand: SitePublicBrand;
  channel?: SitePreferenceChannel;
  destination?: SiteMaskedDestination;
  firstAction?: SendingSource;

  /** Everything, all Broadcasts and the Automations in no Topic. */
  sources: SitePreferenceSource[];

  /** The Topics, empty on SMS and for a Workspace with none. */
  topics: SitePreferenceTopic[];

  channelStop?: SitePreferenceChannelStop;
  hasContact: boolean;
  widening: SitePreferenceGrant;
  wideningReason?: SitePreferenceWideningReason;
  tracking?: SitePreferenceTracking;
}

model SitePreferenceOptOutInput {
  /** The source to opt out of. Omit to use the link's first action. */
  source?: SendingSourceInput;
}

model SitePreferenceReturnInput {
  source: SendingSourceInput;
}

model SitePreferenceResult {
  /** A test link records nothing. */
  test: boolean;
}

// Links a browser follows from a mail, each carrying its token, which keep their paths (ADR 0036, ADR 0330); the routes of its operations extend it.
@route("/preferences")
@tag("Site Consent")
namespace SitePublicPreferences {
  /** Read the recipient's preferences (ADR 0121). Reading never changes consent. */
  @useAuth(NoAuth)
  @get
  @route("/{token}")
  @rateLimited("human")
  op read(@path @secret token: string): SitePreferencePage | SiteErrorResponse;

  /** Opt out of one listed source. An SMS opt-out stops the entire Channel. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/opt-outs")
  @rateLimited("human")
  op createOptOut(
    @path @secret token: string,
    @body input: SitePreferenceOptOutInput,
  ): SitePreferenceResult | SiteErrorResponse;

  /** Return to a source on email or Telegram, or from everything on email, using fresh proof. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/returns")
  @rateLimited("human")
  op createReturn(
    @path @secret token: string,
    @body input: SitePreferenceReturnInput,
  ): SitePreferenceResult | SiteErrorResponse;
  /** Request a confirmation email to return from everything using an older link. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/confirmation-requests")
  @rateLimited("human")
  op createConfirmationRequest(@path @secret token: string):
    | {
        @statusCode statusCode: 202;
        @body body: SitePreferenceResult;
      }
    | SiteErrorResponse;

  /** Request a fresh Preference page link. The response is the same whether a message is sent. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/fresh-links")
  @rateLimited("human")
  op createFreshLink(@path @secret token: string):
    | {
        @statusCode statusCode: 202;
        @body body: SitePreferenceResult;
      }
    | SiteErrorResponse;

  /** Refuse Engagement tracking for the Destination from a link of any age. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/engagement-tracking-refusals")
  @rateLimited("human")
  op createEngagementTrackingRefusal(@path @secret token: string):
    | SitePreferenceResult
    | SiteErrorResponse;

  /** Grant Engagement tracking for the Destination with fresh proof. */
  @useAuth(NoAuth)
  @post
  @route("/{token}/engagement-tracking-grants")
  @rateLimited("human")
  op createEngagementTrackingGrant(@path @secret token: string):
    | SitePreferenceResult
    | SiteErrorResponse;
}

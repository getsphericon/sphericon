using TypeSpec.Http;

namespace Sphericon;

/** Sign up with a name, an email and a password. The User stays Unverified until the
 * address is proven (ADR 0030); the password is trusted only when the verification link
 * is opened in the Sign-up browser. */
model SiteSignUpInput {
  name: UserName;
  email: EmailAddress;

  /** Required whenever sign-up is open. Stored hashed on the Unverified User; an accepted repeated
   * Sign-up of the address replaces it. */
  @secret
  password?: string;

  /** The answers to the Sign-up items in effect (ADR 0062). Every required acceptance must be
   * answered ticked at its current version: one answered unticked is refused on its box
   * (`signupItems[0].accepted`, the index of its answer), one not answered on `signupItems`; an
   * optional consent left out is not recorded. Each answered item is recorded as accepted or
   * declined, and each notice in effect as shown. Absent or empty with no items in effect. */
  signupItems?: SiteSignupItemAnswer[];

  /** The token of the Turnstile widget (ADR 0237), which the page renders when the Instance has a
   * site key (`SiteSigninProviders.turnstileSiteKey`). Required while the operator's Turnstile keys
   * are set: a missing or refused token answers 400 `bot_check_failed`, Cloudflare not answering
   * 503 `bot_check_unavailable`. Ignored when no keys are set. A token is good for one request. */
  turnstileToken?: string;

  /** The token of the Join link the form was opened from (ADR 0317). The Sign-up then opens even
   * on a closed Instance, behind the same bot check, and the person joins the link's Workspace as
   * a member once the address is verified (at once with verification off), making no Workspace of
   * their own. A link that admits nobody answers 404. */
  joinLink?: string;
}

/** Sign in with an email and password. The email is a plain string: a malformed
 * address must answer like an unknown one. A blank email or password is refused (400) before
 * the account's login throttle is consulted: it is never an account's, so it costs no attempt. */
model SiteLoginInput {
  @minLength(1)
  email: string;

  @minLength(1)
  @secret
  password: string;
}

/** What a login granted (ADR 0020). `session`: the session cookie is set.
 * `challenge`: the password was right but the User has a Second factor; no session
 * exists yet, and the `challenge` goes with a code to `/session/second-factor`.
 * `unverified`: the password was right but the address is not verified (ADR 0030); no session
 * exists, and the verification link opened in this browser keeps the password (ADR 0358). */
enum SiteLoginOutcome {
  session,
  challenge,
  unverified,
}

model SiteLoginResult {
  outcome: SiteLoginOutcome;

  /** The signed challenge, present when the outcome is `challenge`. It is bound to
   * the User, valid for 5 minutes and works for one successful second step. */
  @secret
  challenge?: string;
}

/** The second login step: the challenge from the password step and a code */
model SiteLoginSecondFactorInput {
  @secret
  challenge: string;

  /** A current TOTP code from the authenticator app, or an unused Recovery code */
  @minLength(1)
  @secret
  code: string;
}

/** Request a password-reset link (every well-formed address is accepted; no account enumeration) */
model SiteForgotPasswordInput {
  email: EmailAddress;

  /** The token of the Turnstile widget (ADR 0237), as on Sign-up with the action `password_recovery`. Required
   * while the operator's Turnstile keys are set: a missing or refused token answers 400
   * `bot_check_failed`, Cloudflare not answering 503 `bot_check_unavailable`; ignored when no keys
   * are set. A token made for another action is refused. */
  turnstileToken?: string;
}

/** Ask for the verification link again (same address wait whatever the account state) */
model SiteResendVerificationInput {
  email: EmailAddress;

  /** The token of the Turnstile widget (ADR 0237), as on Sign-up with the action `verification_resend`. Required
   * while the operator's Turnstile keys are set: a missing or refused token answers 400
   * `bot_check_failed`, Cloudflare not answering 503 `bot_check_unavailable`; ignored when no keys
   * are set. A token made for another action is refused. */
  turnstileToken?: string;
}

/** Set a new password using a reset token */
model SiteResetPasswordInput {
  @secret
  token: string;

  @secret
  password: string;

  /** The answers to the Sign-up items in effect (ADR 0062), needed only when the reset completes a
   * Sign-up outside the Sign-up browser. Ignored otherwise. */
  signupItems?: SiteSignupItemAnswer[];
}

/** Prove an email address with the token sent to it */
model SiteVerifyEmailInput {
  @secret
  token: string;

  /** Needed only when the link is not opened in the Sign-up browser: it replaces
   * the password given at Sign-up. Ignored in the Sign-up browser. */
  @secret
  password?: string;

  /** The answers to the Sign-up items in effect (ADR 0062), sent with the password outside the
   * Sign-up browser: they replace the ones given at Sign-up, and an optional consent left out is
   * declined. Ignored in the Sign-up browser. */
  signupItems?: SiteSignupItemAnswer[];
}

/** Where a User who proved their address goes next */
model SiteVerifyEmailResult {
  /** The Workspace to open: the one the User joined by its Join link or Join domain (ADR
   * 0051), null when they joined none: the app then decides where they go, as at any sign-in
   * (ADR 0411) */
  landingWorkspaceId: EntityId | null;
}

/** Restore the login address using the recovery link mailed to the former address. */
model SiteUndoEmailChangeInput {
  @secret
  token: string;
}

/** Confirm a requested email change using the token sent to the new address */
model SiteConfirmEmailChangeInput {
  @secret
  token: string;
}

/** The "this was not me" link of the notice mailed when a Sign-in provider was linked to an account */
model SiteSigninNotMeInput {
  @secret
  token: string;
}

/** A Sign-in provider's sign-up held for the Sign-up items (ADR 0062): who the provider proved,
 * for the screen that asks the items. No User exists yet. */
model SitePendingSignup {
  /** The provider's display name (`Google`) */
  provider: string;

  /** The address the User will get */
  email: EmailAddress;

  /** The provider's name of the person; empty when it gave none */
  name: string;
}

/** The answers that complete a pending sign-up */
model SiteSigninPendingSubmitInput {
  /** The signed reference from the screen's URL */
  @secret
  token: string;

  /** The answers to the Sign-up items in effect, by the rules of the sign-up form's
   * `signupItems` */
  signupItems?: SiteSignupItemAnswer[];
}

/** Decline a pending sign-up */
model SiteSigninPendingDeclineInput {
  /** The signed reference from the screen's URL */
  @secret
  token: string;
}

/** The link mailed to confirm a provider sign-in, followed (ADR 0048) */
model SiteSigninConfirmationInput {
  /** The signed token of the link */
  @secret
  token: string;
}

/** Where the browser goes once it followed the link of a provider sign-in */
model SiteSigninConfirmationResult {
  /** The relative in-app path to go on to: where a callback would have redirected */
  @secret
  location: string;
}

/** One Sign-in provider an Instance offers (ADR 0048) */
model SiteSigninProvider {
  /** The registry name, the path segment of its `start` and `callback` operations */
  name: string;

  /** What the button says: the provider's own name (`Google`) */
  displayName: string;
}

/** What the login and sign-up pages fetch before they draw: the Sign-in providers this Instance
 * has configured (none leaves the pages as they are) and whether sign-up is open. */
model SiteSigninProviders {
  items: SiteSigninProvider[];

  /** Whether a person can sign up with a password now (ADR 0237). Never cached, so a Staff member's
   * closing shows at once; while it is false the sign-up page says sign-up is by invitation. */
  signUpOpen: boolean;

  /** The site key of the Turnstile bot check (ADR 0237); present only when the operator set the keys.
   * The Sign-up, the verification resend and the password recovery page render the widget with it,
   * and load no script of Cloudflare's without it. */
  turnstileSiteKey?: string;
}

/** Why a provider sign-in did not start a session. The callback redirects to `/sign-in` with
 * one of these as the `error` query parameter, and the SPA renders it through i18n. */
enum SiteSigninError {
  /** The person denied consent at the provider */
  denied,

  /** The provider answered with an error, or its answer could not be verified */
  providerError: "provider_error",

  /** The flow's `state` was missing, expired or did not match: a callback this browser did not start */
  invalidState: "invalid_state",

  /** The provider is not configured on this Instance */
  providerUnavailable: "provider_unavailable",

  /** The provider did not vouch for the email address (unverified) */
  emailUnverified: "email_unverified",

  /** The provider's proof of the address is not accepted (a Google address that is neither Gmail nor a hosted domain) */
  emailNotTrusted: "email_not_trusted",

  /** Linking only: the provider account is already linked to another User */
  identityInUse: "identity_in_use",

  /** Accepting an Invitation: the provider's trusted email is not the invited address */
  invitationEmailMismatch: "invitation_email_mismatch",

  /** Accepting an Invitation: the link is not a pending Invitation (unknown, expired or used) */
  invitationInvalid: "invitation_invalid",

  /** The Instance's sign-up is closed and the address is on no Join domain that admits it (ADR 0237) */
  signupClosed: "signup_closed",

  /** Following a Join link: it admits nobody (unknown, revoked, replaced or expired) */
  joinLinkInvalid: "join_link_invalid",

  /** Following a Join link: the person's access to its Workspace was removed */
  accessRemoved: "access_removed",
}

/** The accepted verification mail request (ADR 0223). */
model SiteVerificationRequestAccepted {
  /** When the next verification mail request will be accepted; the minute wait or, once the
   * address budget is spent, the hour wait. Absent when the Instance requires no email
   * verification. */
  nextRequestAt?: Timestamp;
}

// The paths are hand-written: a session and a password are singletons of the caller, and the
// rest are nouns of a flow with no keyed resource to route from.
@tag("Site Auth")
namespace SiteAuth {
  /** Create an Unverified User (ADR 0030): no session, no Workspace. A verification
   * mail request is accepted (202) subject to the same address wait as verification resend
   * (ADR 0223). An address wait refuses the request with 429, Retry-After, and the
   * problem's `nextRequestAt`, the field the accepted response carries too. The answer is the same for taken and untaken addresses (ADR 0031): the
   * owner of a taken address gets a notice by mail instead. Acceptance sets the Sign-up browser cookie (httpOnly, SameSite=Strict,
   * scoped to `/ui`, which holds verify and resend), which binds the link to this browser, so the
   * header does not say whether the address is taken either. The password is required
   * (400 otherwise). On an Instance that does not require email verification (the selfhosted Mode) there is no
   * mail to carry that notice and no link: the request creates a Verified User with its
   * first Workspace at once (202, no session and no cookie: the User signs in next), and
   * a taken address answers 409. While the Instance has no User sign-up is open; after that a
   * Staff member's switch decides, by default open in the saas Mode and closed in the selfhosted
   * Mode (ADR 0237). A closed sign-up answers 403 `signup_closed` for every address alike,
   * before the address is read. With the operator's Turnstile keys set the bot check runs next,
   * before the address check, the budgets and any write (ADR 0237): 400 `bot_check_failed` for a
   * missing or refused token, 503 `bot_check_unavailable` with `Retry-After` when Cloudflare does
   * not answer. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/sign-ups")
  @rateLimited("signup")
  op signUpsCreate(@body body: SiteSignUpInput):
    | {
        @statusCode statusCode: 202;

        /** The Sign-up browser cookie, absent when the install does not require verification */
        @header("Set-Cookie") setCookie?: string;

        @body body: SiteVerificationRequestAccepted;
      }
    | SiteErrorResponse;

  /** Check the password. A User without a Second factor gets a session (outcome
   * `session`, the JWT cookie set here); a User with one gets outcome `challenge`,
   * a short-lived single-use challenge for the second step and no cookie (ADR
   * 0020). Unknown email and wrong password answer the same 401; failures feed the
   * Login throttle, which answers 429 even for a correct password while its delay
   * runs (ADR 0025). Only a started session resets the throttle's counter. A correct
   * password for an Unverified User (ADR 0030) gets outcome `unverified`, with no
   * challenge or session, and makes this browser the Sign-up browser (ADR 0358). */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/session")
  @rateLimited("login")
  op sessionCreate(@body body: SiteLoginInput):
    | {
        @statusCode statusCode: 200;

        /** The session cookie when the outcome is `session`, the Sign-up browser cookie when it is
         * `unverified`, absent when it is `challenge` */
        @header("Set-Cookie") @secret setCookie?: string;

        @body body: SiteLoginResult;
      }
    | SiteErrorResponse;

  /** The second login step of a User with a Second factor: verify the challenge
   * and a TOTP or Recovery code, then start the session. An expired, reused or
   * forged challenge and a wrong code answer the same 401; wrong codes feed the
   * Login throttle of the User's address, which answers 429 even for a correct code
   * while its delay runs (ADR 0020, ADR 0025). */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/session/second-factor")
  @rateLimited("login")
  op sessionSecondFactorCreate(@body body: SiteLoginSecondFactorInput):
    | {
        @statusCode statusCode: 200;

        /** The session cookie (always set here; optional only because the
         * response shares its shape with the login operation's) */
        @header("Set-Cookie") @secret setCookie?: string;

        @body body: SiteLoginResult;
      }
    | SiteErrorResponse;

  /** The Sign-in providers this Instance offers, for the buttons of the login and sign-up
   * pages. Public; empty when none is configured. */
  @useAuth(NoAuth)
  @get
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/sign-in-providers")
  op signInProvidersList():
    | {
        @statusCode statusCode: 200;
        @body body: SiteSigninProviders;
      }
    | SiteErrorResponse;

  /** Start a sign-in with a Sign-in provider: draws the flow's `state`, PKCE verifier and
   * `nonce`, keeps them (with the validated `return_to`) in a short-lived signed cookie
   * (httpOnly, SameSite=Lax, scoped to `/ui/sign-in-providers`) and redirects (302) the browser to
   * the provider. `return_to` is honoured only as a relative in-app path; anything else
   * is dropped. 404 for a provider that is not configured. */
  @useAuth(NoAuth)
  @get
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/sign-in-providers/{provider}/authorization")
  op signInProviderAuthorizationGet(
    @path provider: string,

    /** A relative in-app path to land on after signing in */
    @query(#{ name: "return_to" }) returnTo?: string,

    /** The token of an Invitation link: the sign-in then accepts that Invitation when the
     * provider's trusted email is the invited address, and an Invitation opens a closed
     * Sign-up for that address (ADR 0237). A mismatch creates nothing. A User with a Second factor
     * accepts it on the Invitation page, after the second step. */
    @query @secret invitation?: string,

    /** The token of a Join link (ADR 0317): the sign-in then joins that Workspace as a member, a
     * Join link opens a closed Sign-up, and an unusable link or a Deactivated member refuses the
     * sign-in (`join_link_invalid`, `access_removed`). A User with a Second factor joins on the Join
     * link page, after the second step. */
    @query join?: string,
  ):
    | {
        @statusCode statusCode: 302;

        /** The provider's authorization URL */
        @header("Location") location: string;

        /** The flow cookie, which is signed and not encrypted: it holds the Invitation's token */
        @header("Set-Cookie") @secret setCookie: string;
      }
    | SiteErrorResponse;

  /** Where the provider sends the browser back (the redirect URI derived from the app URL).
   * Always answers 302: to `return_to` (or `/`) with the session cookie when the sign-in
   * succeeds, and to `/sign-in?error=<code>` (see SiteSigninError) when it does not. A known
   * identity signs in; a new, trusted email creates a Verified User with its first Workspace
   * and no mail; while the Instance has Sign-up items in effect it creates no User yet and the
   * redirect is to `/sign-up/pending?token=<reference>` (plus `redirect` when the flow had a
   * `return_to`), the screen that asks the items and completes the sign-up through
   * `/pending-sign-up/accept` (ADR 0062). Where the provider does not run the mailbox (GitHub) and
   * the email is a Verified User's or on a Join domain with Domain join on, nothing is created,
   * linked or joined: the redirect is to `/sign-in/confirm`, a link is mailed to the address and
   * the response sets the cookie that lets this browser follow it
   * (`/sign-in-confirmations`). A User with a Second factor gets no session and no cookie: the redirect is
   * to `/sign-in/second-factor?challenge=<token>`, the challenge of `/session/second-factor` (ADR 0020), which
   * a TOTP or Recovery code finishes under the Login throttle (plus `redirect`: the page of the
   * flow's Invitation or Join link, else its `return_to`). Every parameter is optional so that a denied consent (`error` only) or a
   * stray visit reaches the handler and gets the same redirect as any other refusal. */
  @useAuth(NoAuth)
  @get
  // An OAuth callback a Provider redirects the browser to: a fixed URL, not a resource.
  @route("/sign-in-providers/{provider}/callback")
  op signInProviderCallback(
    @path provider: string,

    /** The authorization code */
    @query @secret code?: string,

    /** The flow's `state`, echoed by the provider */
    @query state?: string,

    /** The provider's error code, present when consent was denied or the request failed */
    @query error?: string,

    /** The flow cookie set by `start` */
    @cookie("SIGNIN") @secret flow?: string,

    /** The session cookie: read only when the flow is a link (it names a User), which
     * must be completed by the browser that is signed in as that User */
    @cookie("JWT") @secret session?: string,
  ):
    | {
        @statusCode statusCode: 302;

        /** Where to go next */
        @header("Location") @secret location: string;

        /** The session cookie on success; the expired flow cookie on a refusal */
        @header("Set-Cookie") @secret setCookie?: string;
      }
    | SiteErrorResponse;

  /** A pending sign-up of a Sign-in provider (ADR 0062), for the screen that asks the Sign-up
   * items. The token is the signed reference of the callback's redirect, valid for ten minutes;
   * an expired, completed, declined or forged one answers 400. */
  @useAuth(NoAuth)
  @get
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/pending-sign-up")
  op pendingSignUpGet(@query @secret reference: string):
    | SitePendingSignup
    | SiteErrorResponse;

  /** Complete a pending sign-up with the answers to the Sign-up items: creates the User with its
   * Verified email, its Linked identity, its first Workspace (and the Membership of the
   * Invitation the flow began from) and the Consent records (source `provider_screen`) in one
   * transaction, and starts the session. A required acceptance not ticked answers 400 under
   * the box of its answer (`signupItems[0].accepted`) and keeps the pending sign-up; an item not in effect or a stale version
   * answers 400 under `signupItems`. An expired, completed, declined or forged token answers 400,
   * and so does one whose address or provider account was taken meanwhile. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/pending-sign-up/accept")
  op pendingSignUpAccept(@body body: SiteSigninPendingSubmitInput):
    | {
        @statusCode statusCode: 204;

        /** The session cookie of the new User */
        @header("Set-Cookie") @secret setCookie: string;
      }
    | SiteErrorResponse;

  /** Decline a pending sign-up: it is deleted and nothing is created. Answers 204 also for a
   * token that names nothing any more. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/pending-sign-up/decline")
  op pendingSignUpDecline(@body body: SiteSigninPendingDeclineInput):
    | NoContentResponse
    | SiteErrorResponse;

  /** Finish a provider sign-in by the link mailed to its address (ADR 0048). Only the browser the
   * sign-in began in does, by the cookie its callback set: in another one it answers 409, changes
   * nothing and leaves the link good. The link works once and expires after an hour; a spent,
   * expired or forged one answers 400. The sign-in is decided anew on what holds now and ends as a
   * callback does: `location` is the page to go on to (the home page or the flow's `return_to` with
   * the session cookie; the second step for a User with a Second factor; the pending sign-up while
   * the Instance asks Sign-up items; `/sign-in?error=<code>` or the flow's Invitation or Join link
   * page when the sign-in is refused now). */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/sign-in-confirmations")
  op signInConfirmationsCreate(
    @body body: SiteSigninConfirmationInput,

    /** The cookie the callback set in the browser the sign-in began in */
    @cookie("SIGNIN_CONFIRM") @secret browser?: string,
  ):
    | {
        @statusCode statusCode: 200;
        @body body: SiteSigninConfirmationResult;

        /** The session cookie, when the link signed the person in */
        @header("Set-Cookie") @secret setCookie?: string;
      }
    | SiteErrorResponse;

  /** End the session on this browser: clears the session cookie. */
  @useAuth(NoAuth)
  @delete
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/session")
  op sessionDelete():
    | {
        @statusCode statusCode: 204;

        /** The expired session cookie */
        @header("Set-Cookie") setCookie: string;
      }
    | SiteErrorResponse;

  /** Request a password-reset link. An address no account can be mailed at answers 400 with
   * the field error. Any other answers 202 regardless of whether the email matches an account
   * and even when the address has used its hourly mail budget, to avoid leaking which addresses
   * exist. Answers 429 over the per-IP limit. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/password-resets")
  @rateLimited("forgot_password")
  op passwordResetsCreate(@body body: SiteForgotPasswordInput):
    | AcceptedResponse
    | SiteErrorResponse;

  /** Set a new password from a reset token. A password outside the length rule answers 400
   * with the field error; an invalid or expired token answers 400.
   *
   * For an Unverified User the reset completes the Sign-up. Outside the Sign-up browser it then
   * needs the answers to the Sign-up items in effect: without any the answer is 428, and a
   * required acceptance not ticked answers 400 under its field, as on Sign-up. Either way nothing
   * changes and the link stays valid. A token that does not stand says nothing of items. */
  @useAuth(NoAuth)
  @put
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/password")
  @rateLimited("human")
  op passwordUpdate(
    /** The Sign-up browser cookie, if any. */
    @cookie("SIGN_UP_BROWSER") signUpBrowser?: string,

    @body body: SiteResetPasswordInput,
  ): OkResponse | SiteErrorResponse;

  /** Complete a Sign-up from the verification link (the token is the
   * credential): stamps the Verified email, ends every earlier session, creates the
   * User's first Workspace, sends the welcome email and starts the session (the cookie
   * is issued after the epoch bump, as login does, ADR 0020). When the request carries
   * the Sign-up browser cookie, set where the stored password was entered (at Sign-up or at a
   * sign-in, ADR 0358), that password stays; otherwise the request must carry a
   * password, which replaces it, and without one the answer is 428 and nothing changes, the link stays valid (a mail scanner
   * consumes nothing); a password outside the length rule answers 400, and the link stays
   * valid too. Without the cookie the request also carries the answers to the Sign-up items in
   * effect (ADR 0062); a required acceptance not ticked answers 400 under its field, and the link
   * stays valid. A link is single use and scoped to the address it was sent to.
   * Rate limited by the human-endpoint limit. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/email-verifications")
  @rateLimited("human")
  op emailVerificationsCreate(
    /** The Sign-up browser cookie, if any. It is SameSite=Strict: not sent on the
     * cross-site click from the mail, but sent on the page's own later request. */
    @cookie("SIGN_UP_BROWSER") signUpBrowser?: string,

    @body body: SiteVerifyEmailInput,
  ):
    | {
        @statusCode statusCode: 200;

        /** The session cookie of the verified User */
        @header("Set-Cookie") @secret setCookie: string;

        @body body: SiteVerifyEmailResult;
      }
    | SiteErrorResponse;

  /** Send the verification link again to an Unverified User. Answers 202 the same
   * way whether the address is unknown, already verified or unverified, so it adds no
   * enumeration; only an Unverified User gets a mail. Uses Sign-up's address wait
   * (ADR 0223) when email verification is required and has its own per-IP limit.
   * When verification is off, the per-address budget is silent and acceptance carries no `nextRequestAt`. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/verification-emails")
  @rateLimited("human")
  op verificationEmailsCreate(@body body: SiteResendVerificationInput):
    | {
        @statusCode statusCode: 202;
        @body body: SiteVerificationRequestAccepted;
      }
    | SiteErrorResponse;

  /** Confirm an email change from the token sent to the new address. Public:
   * the link may be opened from a browser without a session. The change ends
   * every session of the user (ADR 0020); when the request carries a valid
   * session of that same user, it continues under the fresh cookie set in this
   * response. The link alone never starts a session. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/email-change-confirmations")
  op emailChangeConfirmationsCreate(
    /** The confirming browser's session, if any */
    @cookie("JWT") @secret session?: string,

    @body body: SiteConfirmEmailChangeInput,
  ):
    | {
        @statusCode statusCode: 200;

        /** The confirming session reissued, set when the request carried one */
        @header("Set-Cookie") @secret setCookie?: string;
      }
    | SiteErrorResponse;

  /** Restore the former login address, end every session and remove the password. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/email-change-reversals")
  op emailChangeReversalsCreate(@body body: SiteUndoEmailChangeInput):
    | OkResponse
    | SiteErrorResponse;

  /** Undo a link from the notice mailed to the owner (ADR 0048, ADR 0176): the token names
   * one Linked identity of the User, which is unlinked, and every session of the User ends.
   * Public: the link may be opened from a browser without a session. A link works once; one
   * whose identity is gone answers 400. */
  @useAuth(NoAuth)
  @post
  // A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it.
  @route("/linked-identity-revocations")
  op linkedIdentityRevocationsCreate(@body body: SiteSigninNotMeInput):
    | OkResponse
    | SiteErrorResponse;
}

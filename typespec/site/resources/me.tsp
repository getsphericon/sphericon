using TypeSpec.Http;

namespace Sphericon;

/** What a User is called, as a person sets it: at most 100 characters. Surrounding spaces are
 * trimmed; an empty name, or one with a control, line-breaking or invisible character, is refused
 * by the handler (400), which applies the same limit to a Sign-in provider's name. */
@maxLength(100)
scalar UserName extends string;

/** The authenticated dashboard user */
model SiteUserResource {
  /** Unique identifier */
  id: EntityId;

  /** Display name */
  name: string;

  /** Email address (login identity; change it via the email-change flow) */
  email: EmailAddress;

  /** Whether the user has confirmed ownership of their email */
  emailVerified: boolean;

  /** The User time zone (ADR 0068): the IANA zone the app shows times in and the User's mail
   * prints dates in. Null follows the browser in the app and is UTC in mail. Reports count in
   * the Workspace time zone, never this one. */
  timezone: TimeZoneName | null;

  /** The Regional format: the locale, with its region, the app shows this User's dates, times
   * and numbers in (`en-GB`, `de-DE`). Null follows the Instance's language. It never changes
   * the language of the UI. */
  regionalFormat: RegionalFormat | null;

  /** Whether the User owes the Sign-up survey: computed on the server, so the app reads this
   * one field and never the Instance setting. True after a public sign-up on an Instance that
   * asks, until the survey is answered. */
  signupSurveyDue: boolean;

  /** The Organizations the User has a role in (ADR 0411), oldest first; empty for most */
  organizations: SiteUserOrganization[];

  /** Creation timestamp */
  createdAt: Timestamp;
}

/** Request a change of the login email. The new address must be confirmed via a
 * link sent to it before the change takes effect. */
model SiteEmailChangeInput {
  /** The requested new email address */
  newEmail: EmailAddress;

  /** Current password, required to authorize the change */
  @secret
  currentPassword: string;
}

/** Update the authenticated user's profile. To change the password, provide
 * both currentPassword and newPassword. */
@takesTheRead(SiteUserResource)
model SiteUpdateMeInput {
  /** New display name */
  name?: UserName;

  /** New User time zone, an IANA name (400 when the zone database does not know it); null
   * clears it, so the app follows the browser again */
  timezone?: TimeZoneName | null;

  /** New Regional format, a well-formed BCP 47 tag (400 when it is malformed; it is stored in
   * its canonical spelling); null clears it, so the app follows the Instance's language again */
  regionalFormat?: RegionalFormat | null;

  /** Current password — required when changing the password */
  @secret
  currentPassword?: string;

  /** New password; absent keeps the current one, and a blank one is refused (400) */
  @secret
  newPassword?: string;
}

/** A fresh proof of a User with a password (ADR 0176, ADR 0330): the password and, when a Second
 * factor is enrolled, a current code. */
model SitePasswordProofInput {
  /** Current password */
  @secret
  currentPassword: string;

  /** A current TOTP code, or an unused Recovery code; required when a Second factor is enrolled */
  @secret
  code?: string;
}

/** A fresh proof of a User with no password (ADR 0176, ADR 0330): the token of the one-time
 * deletion link mailed to them and, when a Second factor is enrolled, a current code. */
model SiteDeletionLinkProofInput {
  /** The token of the mailed deletion link */
  @secret
  token: string;

  /** A current TOTP code, or an unused Recovery code; required when a Second factor is enrolled */
  @secret
  code?: string;
}

// A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/me")
@tag("Site User")
namespace SiteUser {
  /** Get the authenticated user's profile */
  @get
  op getMe():
    | {
        @statusCode statusCode: 200;
        @body body: SiteUserResource;
      }
    | SiteErrorResponse;

  /** Update the authenticated user's profile (name, time zone, Regional format and/or password). A password
   * change ends every session of the user (ADR 0020); the acting one continues
   * under the fresh session cookie set in this response. A wrong current password feeds the
   * Login throttle, which answers 429 even for a right one while its delay runs. */
  @put
  op updateMe(@body body: SiteUpdateMeInput):
    | {
        @statusCode statusCode: 200;

        /** The acting session reissued, set when the password changed */
        @header("Set-Cookie") @secret setCookie?: string;

        @body body: SiteUserResource;
      }
    | SiteErrorResponse;

  /** Request an email change; sends a confirmation link to the new address.
   * Requires the current password. A taken address answers 202 like a free one: its
   * owner gets a notice by mail instead of the link (ADR 0031). */
  @post
  @route("/email-changes")
  op emailChangesCreate(@body body: SiteEmailChangeInput):
    | AcceptedResponse
    | SiteErrorResponse;

  /** Sign out everywhere: end every session of the user, on every device,
   * including the one making the request (its cookie is cleared). */
  @delete
  @route("/sessions")
  op sessionsDelete():
    | {
        @statusCode statusCode: 204;

        /** The expired session cookie */
        @header("Set-Cookie") setCookie: string;
      }
    | SiteErrorResponse;

  /** Prove the User's password, and with a Second factor a current code, for the steps that ask
   * a fresh proof (ADR 0176): the acting session is reissued carrying the time of the proof,
   * which counts for a few minutes; no session ends. 403 on a wrong password (or none set) or a
   * wrong code (both feed the Login throttle: 429 while its delay runs), 400 for a blank password
   * or a blank code of a User with a Second factor. */
  @post
  @route("/password-proofs")
  op passwordProofsCreate(@body body: SitePasswordProofInput):
    | {
        @statusCode statusCode: 204;

        /** The acting session reissued with the proof */
        @header("Set-Cookie") @secret setCookie: string;
      }
    | SiteErrorResponse;

  /** Prove the mailbox of a User with no password with the token of the deletion link mailed by
   * `deletionLinksCreate` and, with a Second factor, a current code (ADR 0176, ADR 0050): the
   * acting session is reissued carrying the time of the proof, as `passwordProofsCreate`
   * does. 400 when the token is expired, used, or was issued to another User; 403 on a wrong
   * code (it feeds the Login throttle: 429 while its delay runs). */
  @post
  @route("/deletion-link-proofs")
  op deletionLinkProofsCreate(@body body: SiteDeletionLinkProofInput):
    | {
        @statusCode statusCode: 204;

        /** The acting session reissued with the proof */
        @header("Set-Cookie") @secret setCookie: string;
      }
    | SiteErrorResponse;

  /** Delete the User, immediately and irreversibly (User deletion, ADR 0050): every Membership,
   * Linked identity, the Second factor and the Recovery codes go, every session ends (the
   * cookie is cleared here) and one email tells the address. It takes no body: the proof is the
   * session's own, a fresh Passkey check, Sign-in provider login, or the proof of
   * `passwordProofsCreate` or `deletionLinkProofsCreate` (ADR 0176); the typed email is the
   * frontend dialog's alone. 403 without a fresh proof. 400 while the User is the only Owner of
   * a Workspace that is not in its deletion window: the Workspaces are listed and nothing is
   * deleted. A Workspace in its deletion window does not block. */
  @delete
  op deleteMe():
    | {
        @statusCode statusCode: 204;

        /** The expired session cookie */
        @header("Set-Cookie") setCookie: string;
      }
    | SiteErrorResponse;

  /** Mail the one-time deletion link to a User with no password (ADR 0050): it goes to the
   * User's Verified email, is bound to the User (not the address), expires after an hour and
   * works once. 202 whether or not a mail is due (a mail flood is throttled silently). 400
   * when the User has a password and proves it instead. */
  @post
  @route("/deletion-links")
  op deletionLinksCreate(): AcceptedResponse | SiteErrorResponse;
}

using TypeSpec.Http;

namespace Sphericon;

/** The authenticated platform Staff member (shown to customers only as "Sphericon staff") */
model StaffResource {
  /** Unique identifier */
  id: EntityId;

  /** Login email */
  email: EmailAddress;
}

/** The signed-in Staff member and their current grants. */
model StaffMeResource extends StaffResource {
  permissions: StaffPermission[];

  /** The last TOTP confirmation of this session, when available. */
  totpConfirmedAt?: Timestamp;
}

/** Sign in with an email and password. The email is a plain string: a malformed
 * address must answer like an unknown one. A blank email or password is refused (400) before
 * the account's login throttle is consulted: it is never an account's, so it costs no attempt. */
model StaffLoginInput {
  @minLength(1)
  email: string;

  @minLength(1)
  @secret
  password: string;
}

/** What the password step granted. There is never a session at this step: a TOTP is
 * mandatory (ADR 0026). `challenge`: the Staff member has a TOTP, go on with a code.
 * `enrolment`: the Staff member has none yet (first login); the `enrolment` secret is to be
 * added to an authenticator app, and the first code confirms it. */
enum StaffLoginOutcome {
  challenge,
  enrolment,
}

/** A TOTP secret awaiting its first confirming code */
model StaffEnrolment {
  /** Base32 key */
  @secret
  secret: string;

  /** otpauth:// URI, which the page shows as a QR code */
  @secret
  uri: string;
}

model StaffLoginResult {
  outcome: StaffLoginOutcome;

  /** The signed challenge for one successful second step, bound to the Staff member. */
  @secret
  challenge: string;

  /** How long the second-step challenge is valid, in seconds. */
  challengeLifetimeSeconds: int32;

  /** Present when the outcome is `enrolment` */
  enrolment?: StaffEnrolment;
}

/** The second login step: the challenge from the password step and a TOTP code */
model StaffSecondFactorInput {
  @secret
  challenge: string;

  /** A current TOTP code from the authenticator app */
  @minLength(1)
  @secret
  code: string;
}

/** A current TOTP code from the Staff member's authenticator app. */
model StaffReconfirmTOTPInput {
  @minLength(1)
  @secret
  code: string;
}

// The path is hand-written: the Staff member session is a singleton of the caller (ADR 0330).
@route("/session")
@tag("StaffMember Auth")
namespace StaffSession {
  /** Check the password. Answers a challenge (or, at first login, a TOTP enrolment)
   * and never a session. Unknown email and wrong password answer the same 401. */
  @useAuth(NoAuth)
  @post
  @rateLimited("login")
  op create(@body body: StaffLoginInput):
    | {
        @statusCode statusCode: 200;
        @body body: StaffLoginResult;
      }
    | Problem;

  /** The second login step: verify the challenge and a TOTP code, then start the
   * session (the cookie is set here). At first login the code also confirms the
   * enrolment. An expired, reused or forged challenge and a wrong code answer the
   * same 401. */
  @useAuth(NoAuth)
  @post
  @route("/second-factor")
  @rateLimited("login")
  op secondFactorCreate(@body body: StaffSecondFactorInput):
    | {
        @statusCode statusCode: 200;

        /** The Staff member session cookie */
        @header("Set-Cookie") @secret setCookie: string;

        @body body: StaffResource;
      }
    | Problem;

  /** Confirm the current session with a fresh TOTP code. A successful confirmation lasts five
   * minutes and keeps the session's original expiry. Invalid and replayed codes are refused. */
  @post
  @route("/totp-confirmations")
  @rateLimited("login")
  @requiresStaffPermissions(#[])
  op totpConfirmationCreate(@body body: StaffReconfirmTOTPInput):
    | {
        @statusCode statusCode: 204;
        @header("Set-Cookie") @secret setCookie: string;
      }
    | Problem;

  /** End the session: bumps the Staff member's session epoch, so every session token of
   * the Staff member (a copied one too) stops verifying, and clears the session cookie. */
  @delete
  @requiresStaffPermissions(#[])
  op delete():
    | {
        @statusCode statusCode: 204;

        /** The expired session cookie */
        @header("Set-Cookie") setCookie: string;
      }
    | Problem;
}

model StaffChangePasswordInput {
  @secret
  currentPassword: string;

  @secret
  newPassword: string;

  /** A fresh code from the current authenticator app */
  @minLength(1)
  @secret
  code: string;
}

model StaffAuthenticatorReplacement {
  /** A short-lived challenge for this Staff member and this replacement key */
  @secret
  challenge: string;

  enrolment: StaffEnrolment;
}

model StaffReplaceAuthenticatorInput {
  @secret
  challenge: string;

  @secret
  currentPassword: string;

  /** A fresh code from the current authenticator app */
  @minLength(1)
  @secret
  code: string;

  /** A code from the replacement authenticator app */
  @minLength(1)
  @secret
  newCode: string;
}

model StaffSignedOut {
  @statusCode statusCode: 204;

  /** The expired Staff member session cookie */
  @header("Set-Cookie") setCookie: string;
}

@tag("StaffMember")
// A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/me")
namespace StaffMe {
  /** The authenticated Staff member */
  @get
  @requiresStaffPermissions(#[])
  op get(): StaffMeResource | Problem;

  /** Change the current Staff member's password and end all their sessions. */
  @put
  @route("/password")
  @rateLimited("login")
  @requiresStaffPermissions(#[])
  op changePassword(@body body: StaffChangePasswordInput):
    | StaffSignedOut
    | Problem;

  /** Generate a replacement key. The existing authenticator stays active until confirmation. */
  @post
  @route("/authenticator/replacement")
  @rateLimited("login")
  @requiresStaffPermissions(#[])
  op startAuthenticatorReplacement():
    | {
        @body body: StaffAuthenticatorReplacement;
        @header("Cache-Control") cacheControl: string;
      }
    | Problem;

  /** Confirm both authenticators, replace the existing key and end all sessions. */
  @post
  @route("/authenticator")
  @rateLimited("login")
  @requiresStaffPermissions(#[])
  op replaceAuthenticator(@body body: StaffReplaceAuthenticatorInput):
    | StaffSignedOut
    | Problem;
}

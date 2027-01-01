using TypeSpec.Http;

namespace Sphericon;

/** The authenticated User's Second factor (ADR 0020). Recovery codes are never
 * readable here: only how many are left. */
model SiteSecondFactorStatus {
  /** Whether a confirmed TOTP Second factor is active */
  enabled: boolean;

  /** Whether an enrollment was started and still awaits its confirmation code */
  pending: boolean;

  /** Unused Recovery codes left (0 without a Second factor) */
  recoveryCodesRemaining: int32;

  /** Whether the User has a password. Without one, the steps that ask for the password
   * accept a fresh sign-in with a Sign-in provider instead. */
  passwordSet: boolean;

  /** Whether the session holds a fresh proof that stands in for the password: a Sign-in
   * provider login or a Passkey check of the last few minutes (a User with a password always
   * proves the password). When a User with no password sees false, the next step is to sign
   * in with a provider again or to check a Passkey. */
  identityProofFresh: boolean;
}

/** A pending enrollment: the TOTP secret to add to an authenticator app */
model SiteSecondFactorEnrollment {
  /** Identity of this enrollment, echoed when confirming it. A new start replaces it. */
  enrollmentId: EntityId;

  /** The secret as a base32 key, for typing it into the app */
  @secret
  secret: string;

  /** The otpauth:// URI the QR code encodes */
  @secret
  otpauthUri: string;
}

// The proof of identity an operation on how the User signs in asks for (ADR 0048), spread into
// each body: an alias, so that it is no schema of its own.
alias SiteReauthentication = {
  /** Current password. Left out or blank for a User with no password, who proves a provider or
   * Passkey sign-in of the last few minutes instead (ADR 0048). */
  @secret
  currentPassword?: string;
};

/** Proof of the User's password (or a fresh provider login or Passkey check), for starting an enrollment */
model SiteSecondFactorStartInput {
  ...SiteReauthentication;
}

/** Proof of the User's password (or a fresh provider login or Passkey check) and a code from the authenticator app */
model SiteSecondFactorConfirmInput {
  /** Identity returned with the secret being confirmed. A replaced or reset enrollment is refused. */
  enrollmentId: EntityId;

  ...SiteReauthentication;

  /** The current 6-digit TOTP code */
  @minLength(1)
  @secret
  code: string;
}

/** A single-use code that stands in for a TOTP code */
// A scalar because `@secret` on a property does not reach the items of a list.
@secret
scalar RecoveryCode extends string;

/** A fresh set of Recovery codes. They are shown only in this response. */
model SiteRecoveryCodes {
  /** Single-use codes, each one usable in place of a TOTP code */
  codes: RecoveryCode[];
}

/** Proof of password (or a fresh provider login or Passkey check) and possession, for regenerating Recovery codes */
model SiteRecoveryCodesInput {
  ...SiteReauthentication;

  /** A current TOTP code, or an unused Recovery code */
  @minLength(1)
  @secret
  code: string;
}

/** Proof of password (or a fresh provider login or Passkey check) and possession, for disabling the Second factor */
model SiteSecondFactorDisableInput {
  ...SiteReauthentication;

  /** A current TOTP code, or an unused Recovery code */
  @minLength(1)
  @secret
  code: string;
}

// A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/me/second-factor")
@tag("Site Second Factor")
namespace SiteSecondFactor {
  /** The authenticated User's Second factor status. */
  @get
  op getStatus():
    | {
        @statusCode statusCode: 200;
        @body body: SiteSecondFactorStatus;
      }
    | SiteErrorResponse;

  /** Start enrolling a TOTP Second factor, proving the password: creates a pending
   * secret (replacing an earlier pending one). It counts as a Second factor only
   * once confirmed. 403 on a wrong password (or, for a User with no password, no provider sign-in or Passkey check in the last few minutes), 409 when a Second factor is already
   * active. A wrong password feeds the Login throttle, which answers 429 even for a
   * correct one while its delay runs (ADR 0025). */
  @post
  @route("/enrollment")
  op startEnrollment(@body body: SiteSecondFactorStartInput):
    | {
        @statusCode statusCode: 200;
        @body body: SiteSecondFactorEnrollment;
      }
    | SiteErrorResponse;

  /** Confirm the pending enrollment with the password and a code from the app. On
   * success the Second factor is active, every other session ends and the acting
   * one continues under the cookie set here; the Recovery codes are returned once.
   * 403 on a wrong password (or, for a User with no password, no provider sign-in or Passkey check in the last few minutes) (it feeds the Login throttle: 429 while its delay
   * runs), 400 on a wrong code, 409 without a pending enrollment or when that enrollment was replaced or reset. */
  @post
  @route("/enrollment/confirm")
  op confirmEnrollment(@body body: SiteSecondFactorConfirmInput):
    | {
        @statusCode statusCode: 200;

        /** The acting session reissued under the new session epoch */
        @header("Set-Cookie") @secret setCookie: string;

        @body body: SiteRecoveryCodes;
      }
    | SiteErrorResponse;

  /** Replace the Recovery codes with a fresh set (the previous set stops working), proving the
   * password and a current code.
   * Every other session ends; the acting one continues under the cookie set here.
   * 403 on a wrong password (or, for a User with no password, no provider sign-in or Passkey check in the last few minutes) (it feeds the Login throttle: 429 while its delay
   * runs), 400 on a wrong code (it feeds the Login throttle too), 409 without an active Second factor. */
  @post
  @route("/recovery-codes")
  op regenerateRecoveryCodes(@body body: SiteRecoveryCodesInput):
    | {
        @statusCode statusCode: 200;

        /** The acting session reissued under the new session epoch */
        @header("Set-Cookie") @secret setCookie: string;

        @body body: SiteRecoveryCodes;
      }
    | SiteErrorResponse;

  /** Disable the Second factor, proving the password and a current code. Every
   * other session ends; the acting one continues under the cookie set here. 403 on
   * a wrong password, 400 on a wrong code (both feed the Login throttle: 429 while its
   * delay runs), 409 without an active Second factor. */
  @delete
  op disable(@body body: SiteSecondFactorDisableInput):
    | {
        @statusCode statusCode: 204;

        /** The acting session reissued under the new session epoch */
        @header("Set-Cookie") @secret setCookie: string;
      }
    | SiteErrorResponse;
}

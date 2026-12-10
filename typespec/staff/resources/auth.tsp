using TypeSpec.Http;

namespace Sphericon;

/** The authenticated platform Staff member (shown to customers only as "Sphericon staff") */
model StaffResource {
  /** Unique identifier */
  id: EntityId;

  /** Login email */
  email: EmailAddress;
}

/** An action granted directly to a Staff member on an Instance resource. */
enum StaffPermission {
  instanceSettingsRead: "instance_settings.read",
  instanceSettingsWrite: "instance_settings.write",
  signupItemsRead: "signup_items.read",
  signupItemsWrite: "signup_items.write",
  instanceAuditLogRead: "instance_audit_log.read",
  instanceActivityDestinationWrite: "instance_activity_destination.write",
  signupSurveyRead: "signup_survey.read",
  jobsRead: "jobs.read",
  jobsRetry: "jobs.retry",
  jobsCancel: "jobs.cancel",
  jobsDelete: "jobs.delete",
  queuesWrite: "queues.write",
  workspacesRead: "workspaces.read",
  workspaceSendingSuspend: "workspace_sending.suspend",
  workspaceSendingResume: "workspace_sending.resume",
  workspaceHoldsWrite: "workspace_holds.write",
  workspaceSendCapsWrite: "workspace_send_caps.write",
  workspaceAbuseWrite: "workspace_abuse.write",
  workspaceAuditLogRead: "workspace_audit_log.read",
  staffInvitationsRead: "staff_invitations.read",
  staffInvitationsCreate: "staff_invitations.create",
  staffInvitationsCancel: "staff_invitations.cancel",
  staffMembersRead: "staff_members.read",
  staffMembersDisable: "staff_members.disable",
  staffGrantsGrant: "staff_grants.grant",
  staffGrantsRevoke: "staff_grants.revoke",
}

/** The signed-in Staff member and their current grants. */
model StaffMeResource extends StaffResource {
  permissions: StaffPermission[];

  /** The last TOTP confirmation of this session, when available. */
  totpConfirmedAt?: Timestamp;
}

/** Sign in with an email and password. The email is a plain string: a malformed
 * address must answer like an unknown one. */
model StaffLoginInput {
  email: string;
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
  secret: string;

  /** otpauth:// URI, which the page shows as a QR code */
  uri: string;
}

model StaffLoginResult {
  outcome: StaffLoginOutcome;

  /** The signed challenge for one successful second step, bound to the Staff member. */
  challenge: string;

  /** How long the second-step challenge is valid, in seconds. */
  challengeLifetimeSeconds: int32;

  /** Present when the outcome is `enrolment` */
  enrolment?: StaffEnrolment;
}

/** The second login step: the challenge from the password step and a TOTP code */
model StaffSecondFactorInput {
  challenge: string;

  /** A current TOTP code from the authenticator app */
  code: string;
}

/** A current TOTP code from the Staff member's authenticator app. */
model StaffReconfirmTOTPInput {
  code: string;
}

@route("/auth")
@tag("StaffMember Auth")
namespace StaffAuth {
  /** Check the password. Answers a challenge (or, at first login, a TOTP enrolment)
   * and never a session. Unknown email and wrong password answer the same 401. */
  @useAuth(NoAuth)
  @post
  @route("/login")
  @rateLimited("login")
  op login(@body body: StaffLoginInput):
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
  op secondFactor(@body body: StaffSecondFactorInput):
    | {
        @statusCode statusCode: 200;

        /** The Staff member session cookie */
        @header("Set-Cookie") setCookie: string;

        @body body: StaffResource;
      }
    | Problem;

  /** Confirm the current session with a fresh TOTP code. A successful confirmation lasts five
   * minutes and keeps the session's original expiry. Invalid and replayed codes are refused. */
  @post
  @route("/reconfirm-totp")
  @rateLimited("login")
  op reconfirmTOTP(@body body: StaffReconfirmTOTPInput):
    | {
        @statusCode statusCode: 204;
        @header("Set-Cookie") setCookie: string;
      }
    | Problem;

  /** End the session: bumps the Staff member's session epoch, so every session token of
   * the Staff member (a copied one too) stops verifying, and clears the session cookie. */
  @post
  @route("/logout")
  op logout():
    | {
        @statusCode statusCode: 204;

        /** The expired session cookie */
        @header("Set-Cookie") setCookie: string;
      }
    | Problem;
}

model StaffChangePasswordInput {
  currentPassword: string;
  newPassword: string;

  /** A fresh code from the current authenticator app */
  code: string;
}

model StaffAuthenticatorReplacement {
  /** A short-lived challenge for this Staff member and this replacement key */
  challenge: string;

  enrolment: StaffEnrolment;
}

model StaffReplaceAuthenticatorInput {
  challenge: string;
  currentPassword: string;

  /** A fresh code from the current authenticator app */
  code: string;

  /** A code from the replacement authenticator app */
  newCode: string;
}

model StaffSignedOut {
  @statusCode statusCode: 204;

  /** The expired Staff member session cookie */
  @header("Set-Cookie") setCookie: string;
}

@tag("StaffMember")
@route("/me")
namespace StaffMe {
  /** The authenticated Staff member */
  @get
  op get(): StaffMeResource | Problem;

  /** Change the current Staff member's password and end all their sessions. */
  @post
  @route("/password")
  @rateLimited("login")
  op changePassword(@body body: StaffChangePasswordInput):
    | StaffSignedOut
    | Problem;

  /** Generate a replacement key. The existing authenticator stays active until confirmation. */
  @post
  @route("/authenticator/replacement")
  @rateLimited("login")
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
  op replaceAuthenticator(@body body: StaffReplaceAuthenticatorInput):
    | StaffSignedOut
    | Problem;
}

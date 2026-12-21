namespace Sphericon;

/** Reasons for a refusal and the default classification of each HTTP status. */
@problemStatuses
enum ProblemCode {
  @status(400)
  @generic
  invalidRequest: "invalid_request",

  @status(400)
  invalidReference: "invalid_reference",

  @status(401)
  @generic
  unauthorized: "unauthorized",

  @status(402)
  @generic
  licenseRequired: "license_required",

  @status(403)
  @generic
  forbidden: "forbidden",

  @status(404)
  @generic
  notFound: "not_found",

  @status(409)
  @generic
  invalidState: "invalid_state",

  @status(409)
  alreadyExists: "already_exists",

  @status(409)
  archived: "archived",

  @status(409)
  inUse: "in_use",

  @status(410)
  @generic
  gone: "gone",

  @status(413)
  @generic
  payloadTooLarge: "payload_too_large",

  @status(428)
  @generic
  inputRequired: "input_required",

  @status(429)
  @generic
  rateLimited: "rate_limited",

  @status(500)
  @generic
  internalError: "internal_error",

  @status(503)
  @generic
  unavailable: "unavailable",

  required: "required",
  invalidType: "invalid_type",
  invalidValue: "invalid_value",
  unknownProperty: "unknown_property",
  secondFactorRequired: "second_factor_required",
  emailVerificationRequired: "email_verification_required",
  staffTOTPReconfirmationRequired: "staff_totp_reconfirmation_required",
  permissionRequired: "permission_required",

  @status(403)
  signupClosed: "signup_closed",

  @status(400)
  botCheckFailed: "bot_check_failed",

  @status(503)
  botCheckUnavailable: "bot_check_unavailable",

  migrationsPending: "migrations_pending",

  @status(412)
  @generic
  revisionChanged: "revision_changed",

  @status(428)
  preconditionRequired: "precondition_required",

  @status(422)
  idempotencyKeyReused: "idempotency_key_reused",

  @status(409)
  idempotencyKeyInUse: "idempotency_key_in_use",

  @status(400)
  unknownApiVersion: "unknown_api_version",

  postalAddressRequired: "postal_address_required",
  consentStatementRequired: "consent_statement_required",

  @status(409)
  localTimePassed: "local_time_passed",

  unverifiedFrom: "unverified_from",
  confirmationEmailRequired: "confirmation_email_required",

  @status(409)
  unsubscribeNotLiftable: "unsubscribe_not_liftable",

  imageStorageNotConfigured: "image_storage_not_configured",

  @status(409)
  topicFixed: "topic_fixed",

  @status(409)
  topicArchived: "topic_archived",
}

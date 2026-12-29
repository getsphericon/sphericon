namespace Sphericon;

/** Reasons for a refusal and the default classification of each HTTP status. */
@problemStatuses
enum ProblemCode {
  @status(400)
  @generic
  invalidRequest: "invalid_request",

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

  @status(403)
  organizationTokenRequired: "organization_token_required",

  @status(403)
  apiTokenRequired: "api_token_required",

  @status(404)
  @generic
  notFound: "not_found",

  @status(409)
  @generic
  invalidState: "invalid_state",

  alreadyExists: "already_exists",
  archived: "archived",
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

  @status(429)
  backfillInProgress: "backfill_in_progress",

  @status(500)
  @generic
  internalError: "internal_error",

  @status(503)
  @generic
  unavailable: "unavailable",

  @status(503)
  notProcessed: "not_processed",

  required: "required",
  invalidType: "invalid_type",
  invalidValue: "invalid_value",
  unknownProperty: "unknown_property",
  secondFactorRequired: "second_factor_required",
  emailVerificationRequired: "email_verification_required",
  staffTOTPReconfirmationRequired: "staff_totp_reconfirmation_required",
  permissionRequired: "permission_required",
  signupClosed: "signup_closed",
  botCheckFailed: "bot_check_failed",
  botCheckUnavailable: "bot_check_unavailable",
  migrationsPending: "migrations_pending",

  @status(412)
  @generic
  revisionChanged: "revision_changed",

  preconditionRequired: "precondition_required",
  idempotencyKeyReused: "idempotency_key_reused",
  idempotencyKeyInUse: "idempotency_key_in_use",
  unknownApiVersion: "unknown_api_version",
  postalAddressRequired: "postal_address_required",
  consentStatementRequired: "consent_statement_required",
  localTimePassed: "local_time_passed",
  unverifiedFrom: "unverified_from",
  workspaceSuspendedInOrganization: "workspace_suspended_in_organization",
  bootstrapTokenSpent: "bootstrap_token_spent",
  confirmationEmailRequired: "confirmation_email_required",
  unsubscribeNotLiftable: "unsubscribe_not_liftable",
  imageStorageNotConfigured: "image_storage_not_configured",
  topicFixed: "topic_fixed",
  topicArchived: "topic_archived",
  webhookEndpointDisabled: "webhook_endpoint_disabled",
}

# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The error catalog (ADR 0222): the machine-readable reason a client branches on, beyond theHTTP status. Every problem carries one `code`, and so does each of its field errors. Within anAPI version the catalog only grows: a client treats a value it does not know as the generic codeof the problem's status.
      ProblemCode = {
        Invalid_request: "invalid_request",
        Invalid_reference: "invalid_reference",
        Unauthorized: "unauthorized",
        License_required: "license_required",
        Forbidden: "forbidden",
        Not_found: "not_found",
        Invalid_state: "invalid_state",
        Already_exists: "already_exists",
        Archived: "archived",
        In_use: "in_use",
        Gone: "gone",
        Payload_too_large: "payload_too_large",
        Input_required: "input_required",
        Rate_limited: "rate_limited",
        Internal_error: "internal_error",
        Unavailable: "unavailable",
        Required: "required",
        Invalid_type: "invalid_type",
        Invalid_value: "invalid_value",
        Unknown_property: "unknown_property",
        Second_factor_required: "second_factor_required",
        Email_verification_required: "email_verification_required",
        Staff_totp_reconfirmation_required: "staff_totp_reconfirmation_required",
        Permission_required: "permission_required",
        Signup_closed: "signup_closed",
        Bot_check_failed: "bot_check_failed",
        Bot_check_unavailable: "bot_check_unavailable",
        Migrations_pending: "migrations_pending",
        Revision_changed: "revision_changed",
        Precondition_required: "precondition_required",
        Idempotency_key_reused: "idempotency_key_reused",
        Idempotency_key_in_use: "idempotency_key_in_use",
        Unknown_api_version: "unknown_api_version",
        Postal_address_required: "postal_address_required",
        Consent_statement_required: "consent_statement_required",
        Local_time_passed: "local_time_passed",
        Unverified_from: "unverified_from",
        Bootstrap_token_spent: "bootstrap_token_spent",
        Confirmation_email_required: "confirmation_email_required",
        Unsubscribe_not_liftable: "unsubscribe_not_liftable",
        Image_storage_not_configured: "image_storage_not_configured",
        Topic_fixed: "topic_fixed",
        Topic_archived: "topic_archived",
        Webhook_endpoint_disabled: "webhook_endpoint_disabled"
      }.freeze
    end
  end
end

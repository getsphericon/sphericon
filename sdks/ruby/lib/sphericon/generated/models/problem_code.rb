# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why the request was refused: one value of the error catalog, on every problem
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
        Migrations_pending: "migrations_pending",
        Revision_changed: "revision_changed",
        Precondition_required: "precondition_required",
        Idempotency_key_reused: "idempotency_key_reused",
        Idempotency_key_in_use: "idempotency_key_in_use",
        Postal_address_required: "postal_address_required",
        Confirmation_email_required: "confirmation_email_required",
        Image_storage_not_configured: "image_storage_not_configured"
      }.freeze
    end
  end
end

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The error catalog (ADR 0222): the machine-readable reason a client branches on, beyond theHTTP status. Every problem carries one `code`, and so does each of its field errors. Within anAPI version the catalog only grows: a client treats a value it does not know as the generic codeof the problem&apos;s status.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProblemCode implements ValuedEnum {
    Invalid_request("invalid_request"),
    Invalid_reference("invalid_reference"),
    Unauthorized("unauthorized"),
    License_required("license_required"),
    Forbidden("forbidden"),
    Not_found("not_found"),
    Invalid_state("invalid_state"),
    Already_exists("already_exists"),
    Archived("archived"),
    In_use("in_use"),
    Gone("gone"),
    Payload_too_large("payload_too_large"),
    Input_required("input_required"),
    Rate_limited("rate_limited"),
    Internal_error("internal_error"),
    Unavailable("unavailable"),
    Required("required"),
    Invalid_type("invalid_type"),
    Invalid_value("invalid_value"),
    Unknown_property("unknown_property"),
    Second_factor_required("second_factor_required"),
    Email_verification_required("email_verification_required"),
    Staff_totp_reconfirmation_required("staff_totp_reconfirmation_required"),
    Permission_required("permission_required"),
    Signup_closed("signup_closed"),
    Bot_check_failed("bot_check_failed"),
    Bot_check_unavailable("bot_check_unavailable"),
    Migrations_pending("migrations_pending"),
    Revision_changed("revision_changed"),
    Precondition_required("precondition_required"),
    Idempotency_key_reused("idempotency_key_reused"),
    Idempotency_key_in_use("idempotency_key_in_use"),
    Unknown_api_version("unknown_api_version"),
    Postal_address_required("postal_address_required"),
    Consent_statement_required("consent_statement_required"),
    Local_time_passed("local_time_passed"),
    Unverified_from("unverified_from"),
    Bootstrap_token_spent("bootstrap_token_spent"),
    Confirmation_email_required("confirmation_email_required"),
    Unsubscribe_not_liftable("unsubscribe_not_liftable"),
    Image_storage_not_configured("image_storage_not_configured"),
    Topic_fixed("topic_fixed"),
    Topic_archived("topic_archived"),
    Webhook_endpoint_disabled("webhook_endpoint_disabled");
    public final String value;
    ProblemCode(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProblemCode forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "invalid_request": return Invalid_request;
            case "invalid_reference": return Invalid_reference;
            case "unauthorized": return Unauthorized;
            case "license_required": return License_required;
            case "forbidden": return Forbidden;
            case "not_found": return Not_found;
            case "invalid_state": return Invalid_state;
            case "already_exists": return Already_exists;
            case "archived": return Archived;
            case "in_use": return In_use;
            case "gone": return Gone;
            case "payload_too_large": return Payload_too_large;
            case "input_required": return Input_required;
            case "rate_limited": return Rate_limited;
            case "internal_error": return Internal_error;
            case "unavailable": return Unavailable;
            case "required": return Required;
            case "invalid_type": return Invalid_type;
            case "invalid_value": return Invalid_value;
            case "unknown_property": return Unknown_property;
            case "second_factor_required": return Second_factor_required;
            case "email_verification_required": return Email_verification_required;
            case "staff_totp_reconfirmation_required": return Staff_totp_reconfirmation_required;
            case "permission_required": return Permission_required;
            case "signup_closed": return Signup_closed;
            case "bot_check_failed": return Bot_check_failed;
            case "bot_check_unavailable": return Bot_check_unavailable;
            case "migrations_pending": return Migrations_pending;
            case "revision_changed": return Revision_changed;
            case "precondition_required": return Precondition_required;
            case "idempotency_key_reused": return Idempotency_key_reused;
            case "idempotency_key_in_use": return Idempotency_key_in_use;
            case "unknown_api_version": return Unknown_api_version;
            case "postal_address_required": return Postal_address_required;
            case "consent_statement_required": return Consent_statement_required;
            case "local_time_passed": return Local_time_passed;
            case "unverified_from": return Unverified_from;
            case "bootstrap_token_spent": return Bootstrap_token_spent;
            case "confirmation_email_required": return Confirmation_email_required;
            case "unsubscribe_not_liftable": return Unsubscribe_not_liftable;
            case "image_storage_not_configured": return Image_storage_not_configured;
            case "topic_fixed": return Topic_fixed;
            case "topic_archived": return Topic_archived;
            case "webhook_endpoint_disabled": return Webhook_endpoint_disabled;
            default: return null;
        }
    }
}

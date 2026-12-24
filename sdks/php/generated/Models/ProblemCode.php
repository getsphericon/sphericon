<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProblemCode extends Enum {
    public const INVALID_REQUEST = "invalid_request";
    public const INVALID_REFERENCE = "invalid_reference";
    public const UNAUTHORIZED = "unauthorized";
    public const LICENSE_REQUIRED = "license_required";
    public const FORBIDDEN = "forbidden";
    public const NOT_FOUND = "not_found";
    public const INVALID_STATE = "invalid_state";
    public const ALREADY_EXISTS = "already_exists";
    public const ARCHIVED = "archived";
    public const IN_USE = "in_use";
    public const GONE = "gone";
    public const PAYLOAD_TOO_LARGE = "payload_too_large";
    public const INPUT_REQUIRED = "input_required";
    public const RATE_LIMITED = "rate_limited";
    public const INTERNAL_ERROR = "internal_error";
    public const UNAVAILABLE = "unavailable";
    public const REQUIRED = "required";
    public const INVALID_TYPE = "invalid_type";
    public const INVALID_VALUE = "invalid_value";
    public const UNKNOWN_PROPERTY = "unknown_property";
    public const SECOND_FACTOR_REQUIRED = "second_factor_required";
    public const EMAIL_VERIFICATION_REQUIRED = "email_verification_required";
    public const STAFF_TOTP_RECONFIRMATION_REQUIRED = "staff_totp_reconfirmation_required";
    public const PERMISSION_REQUIRED = "permission_required";
    public const SIGNUP_CLOSED = "signup_closed";
    public const BOT_CHECK_FAILED = "bot_check_failed";
    public const BOT_CHECK_UNAVAILABLE = "bot_check_unavailable";
    public const MIGRATIONS_PENDING = "migrations_pending";
    public const REVISION_CHANGED = "revision_changed";
    public const PRECONDITION_REQUIRED = "precondition_required";
    public const IDEMPOTENCY_KEY_REUSED = "idempotency_key_reused";
    public const IDEMPOTENCY_KEY_IN_USE = "idempotency_key_in_use";
    public const UNKNOWN_API_VERSION = "unknown_api_version";
    public const POSTAL_ADDRESS_REQUIRED = "postal_address_required";
    public const CONSENT_STATEMENT_REQUIRED = "consent_statement_required";
    public const LOCAL_TIME_PASSED = "local_time_passed";
    public const UNVERIFIED_FROM = "unverified_from";
    public const BOOTSTRAP_TOKEN_SPENT = "bootstrap_token_spent";
    public const CONFIRMATION_EMAIL_REQUIRED = "confirmation_email_required";
    public const UNSUBSCRIBE_NOT_LIFTABLE = "unsubscribe_not_liftable";
    public const IMAGE_STORAGE_NOT_CONFIGURED = "image_storage_not_configured";
    public const TOPIC_FIXED = "topic_fixed";
    public const TOPIC_ARCHIVED = "topic_archived";
    public const WEBHOOK_ENDPOINT_DISABLED = "webhook_endpoint_disabled";
}

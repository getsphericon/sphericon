<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProblemCode extends Enum {
    public const SECOND_FACTOR_REQUIRED = "second_factor_required";
    public const EMAIL_VERIFICATION_REQUIRED = "email_verification_required";
    public const STAFF_TOTP_RECONFIRMATION_REQUIRED = "staff_totp_reconfirmation_required";
    public const PERMISSION_REQUIRED = "permission_required";
    public const MIGRATIONS_PENDING = "migrations_pending";
    public const REVISION_CHANGED = "revision_changed";
    public const POSTAL_ADDRESS_REQUIRED = "postal_address_required";
    public const CONFIRMATION_EMAIL_REQUIRED = "confirmation_email_required";
    public const IMAGE_STORAGE_NOT_CONFIGURED = "image_storage_not_configured";
}

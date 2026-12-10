from enum import Enum

class ProblemCode(str, Enum):
    Second_factor_required = "second_factor_required",
    Email_verification_required = "email_verification_required",
    Staff_totp_reconfirmation_required = "staff_totp_reconfirmation_required",
    Permission_required = "permission_required",
    Migrations_pending = "migrations_pending",
    Revision_changed = "revision_changed",
    Postal_address_required = "postal_address_required",
    Confirmation_email_required = "confirmation_email_required",
    Image_storage_not_configured = "image_storage_not_configured",


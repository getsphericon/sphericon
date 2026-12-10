package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A machine-readable reason a client branches on, beyond the HTTP status
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProblemCode implements ValuedEnum {
    Second_factor_required("second_factor_required"),
    Email_verification_required("email_verification_required"),
    Staff_totp_reconfirmation_required("staff_totp_reconfirmation_required"),
    Permission_required("permission_required"),
    Migrations_pending("migrations_pending"),
    Revision_changed("revision_changed"),
    Postal_address_required("postal_address_required"),
    Confirmation_email_required("confirmation_email_required"),
    Image_storage_not_configured("image_storage_not_configured");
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
            case "second_factor_required": return Second_factor_required;
            case "email_verification_required": return Email_verification_required;
            case "staff_totp_reconfirmation_required": return Staff_totp_reconfirmation_required;
            case "permission_required": return Permission_required;
            case "migrations_pending": return Migrations_pending;
            case "revision_changed": return Revision_changed;
            case "postal_address_required": return Postal_address_required;
            case "confirmation_email_required": return Confirmation_email_required;
            case "image_storage_not_configured": return Image_storage_not_configured;
            default: return null;
        }
    }
}

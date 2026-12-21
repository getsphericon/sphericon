package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Provider&apos;s status of a custom MAIL FROM domain, independent of the app&apos;s DNS check
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MailFromStatus implements ValuedEnum {
    Pending("pending"),
    Success("success"),
    Failed("failed"),
    Temporary_failure("temporary_failure");
    public final String value;
    MailFromStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MailFromStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "success": return Success;
            case "failed": return Failed;
            case "temporary_failure": return Temporary_failure;
            default: return null;
        }
    }
}

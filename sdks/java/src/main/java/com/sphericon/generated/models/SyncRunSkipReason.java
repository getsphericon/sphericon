package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What of a record the app refused.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SyncRunSkipReason implements ValuedEnum {
    Email_invalid("email_invalid"),
    Phone_invalid("phone_invalid"),
    Data_invalid("data_invalid");
    public final String value;
    SyncRunSkipReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SyncRunSkipReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email_invalid": return Email_invalid;
            case "phone_invalid": return Phone_invalid;
            case "data_invalid": return Data_invalid;
            default: return null;
        }
    }
}

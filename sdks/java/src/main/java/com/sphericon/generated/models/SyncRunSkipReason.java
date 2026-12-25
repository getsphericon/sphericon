package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a record was skipped.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SyncRunSkipReason implements ValuedEnum {
    Email_invalid("email_invalid"),
    Phone_invalid("phone_invalid"),
    Data_invalid("data_invalid"),
    Record_unreadable("record_unreadable"),
    Record_unsupported("record_unsupported");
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
            case "record_unreadable": return Record_unreadable;
            case "record_unsupported": return Record_unsupported;
            default: return null;
        }
    }
}

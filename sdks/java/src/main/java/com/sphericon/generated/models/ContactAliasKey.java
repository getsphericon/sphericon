package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * An alias key of a Contact: a value one Contact of the Workspace holds at most
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactAliasKey implements ValuedEnum {
    Email("email"),
    Phone("phone"),
    Subject_id("subject_id");
    public final String value;
    ContactAliasKey(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactAliasKey forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "phone": return Phone;
            case "subject_id": return Subject_id;
            default: return null;
        }
    }
}

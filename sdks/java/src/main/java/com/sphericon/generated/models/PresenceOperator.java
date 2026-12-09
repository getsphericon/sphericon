package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a value is set
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum PresenceOperator implements ValuedEnum {
    Set("set"),
    NotSet("notSet");
    public final String value;
    PresenceOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static PresenceOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "set": return Set;
            case "notSet": return NotSet;
            default: return null;
        }
    }
}

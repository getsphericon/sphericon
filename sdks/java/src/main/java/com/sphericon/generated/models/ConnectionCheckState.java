package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether an account check found the account, a permission or a feature available.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConnectionCheckState implements ValuedEnum {
    Available("available"),
    Unavailable("unavailable"),
    Unknown("unknown");
    public final String value;
    ConnectionCheckState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConnectionCheckState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "available": return Available;
            case "unavailable": return Unavailable;
            case "unknown": return Unknown;
            default: return null;
        }
    }
}

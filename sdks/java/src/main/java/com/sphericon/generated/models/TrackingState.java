package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where the host&apos;s verification stands
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TrackingState implements ValuedEnum {
    Pending("pending"),
    Dns_verified("dns_verified"),
    Serving("serving");
    public final String value;
    TrackingState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TrackingState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "dns_verified": return Dns_verified;
            case "serving": return Serving;
            default: return null;
        }
    }
}

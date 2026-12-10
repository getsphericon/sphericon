package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why the host is not advancing; absent when nothing holds it back
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TrackingReason implements ValuedEnum {
    Host_taken("host_taken");
    public final String value;
    TrackingReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TrackingReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "host_taken": return Host_taken;
            default: return null;
        }
    }
}

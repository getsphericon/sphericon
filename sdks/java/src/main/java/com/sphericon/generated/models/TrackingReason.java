package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a Tracking domain is held back although its records may be right: `host_taken` means another Workspace already has this host verified (ADR 0038)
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

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a Destination&apos;s Engagement tracking consent reads as: `granted` or `denied` as recorded, or `default` where nothing is recorded and the Workspace&apos;s default decides
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingReading implements ValuedEnum {
    Granted("granted"),
    Denied("denied"),
    Default("default");
    public final String value;
    EngagementTrackingReading(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingReading forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "granted": return Granted;
            case "denied": return Denied;
            case "default": return Default;
            default: return null;
        }
    }
}

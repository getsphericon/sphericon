package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingLeafKind implements ValuedEnum {
    EngagementTracking("engagementTracking");
    public final String value;
    EngagementTrackingLeafKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingLeafKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "engagementTracking": return EngagementTracking;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether the Destination&apos;s opens and clicks are tracked: what the consent says, else the Workspace&apos;s default
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingDecision implements ValuedEnum {
    Track("track"),
    Dont_track("dont_track");
    public final String value;
    EngagementTrackingDecision(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingDecision forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "track": return Track;
            case "dont_track": return Dont_track;
            default: return null;
        }
    }
}

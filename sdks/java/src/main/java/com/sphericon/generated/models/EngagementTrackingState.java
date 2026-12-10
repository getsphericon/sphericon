package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether the person agreed to have their opens and clicks tracked, or refused
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingState implements ValuedEnum {
    Granted("granted"),
    Denied("denied");
    public final String value;
    EngagementTrackingState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "granted": return Granted;
            case "denied": return Denied;
            default: return null;
        }
    }
}

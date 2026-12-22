package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a superseded consent observation saw
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConsentObservation implements ValuedEnum {
    Stop("stop"),
    Start("start"),
    Tracking_denied("tracking_denied"),
    Tracking_granted("tracking_granted");
    public final String value;
    ConsentObservation(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConsentObservation forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "stop": return Stop;
            case "start": return Start;
            case "tracking_denied": return Tracking_denied;
            case "tracking_granted": return Tracking_granted;
            default: return null;
        }
    }
}

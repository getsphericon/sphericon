package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The surface that asked for the send a Captured message belongs to
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CapturedMessageSurface implements ValuedEnum {
    Broadcast("broadcast"),
    Automation("automation"),
    Transactional("transactional"),
    Confirmation("confirmation"),
    Test("test");
    public final String value;
    CapturedMessageSurface(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CapturedMessageSurface forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "broadcast": return Broadcast;
            case "automation": return Automation;
            case "transactional": return Transactional;
            case "confirmation": return Confirmation;
            case "test": return Test;
            default: return null;
        }
    }
}

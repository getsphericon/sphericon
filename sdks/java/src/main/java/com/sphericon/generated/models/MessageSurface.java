package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The part of the product that asked for a send: the kind of its Outbound message, or a Test send
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageSurface implements ValuedEnum {
    Broadcast("broadcast"),
    Automation("automation"),
    Transactional("transactional"),
    Confirmation("confirmation"),
    Test("test"),
    Preference("preference");
    public final String value;
    MessageSurface(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageSurface forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "broadcast": return Broadcast;
            case "automation": return Automation;
            case "transactional": return Transactional;
            case "confirmation": return Confirmation;
            case "test": return Test;
            case "preference": return Preference;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What asked for the message. Open: a client accepts a value it does not know.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageKind implements ValuedEnum {
    Broadcast("broadcast"),
    Automation("automation"),
    Transactional("transactional"),
    Confirmation("confirmation"),
    Preference("preference");
    public final String value;
    MessageKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "broadcast": return Broadcast;
            case "automation": return Automation;
            case "transactional": return Transactional;
            case "confirmation": return Confirmation;
            case "preference": return Preference;
            default: return null;
        }
    }
}

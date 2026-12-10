package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What sends the message a message&apos;s System event is about
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageSender implements ValuedEnum {
    Broadcast("broadcast"),
    Automation("automation");
    public final String value;
    MessageSender(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageSender forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "broadcast": return Broadcast;
            case "automation": return Automation;
            default: return null;
        }
    }
}

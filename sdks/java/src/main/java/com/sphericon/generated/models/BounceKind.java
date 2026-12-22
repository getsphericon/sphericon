package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The kind of a bounce: `sender` is a Sender rejection, the receiving side refusing the sender or the message rather than the address
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum BounceKind implements ValuedEnum {
    Hard("hard"),
    Soft("soft"),
    Sender("sender");
    public final String value;
    BounceKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static BounceKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "hard": return Hard;
            case "soft": return Soft;
            case "sender": return Sender;
            default: return null;
        }
    }
}

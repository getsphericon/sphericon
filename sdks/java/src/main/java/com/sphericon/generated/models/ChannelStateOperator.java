package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a Contact&apos;s Channel state is one of the states named, or none of them
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ChannelStateOperator implements ValuedEnum {
    Is("is"),
    IsNot("isNot");
    public final String value;
    ChannelStateOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ChannelStateOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "is": return Is;
            case "isNot": return IsNot;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a text test compares the value with its own
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TextOperator implements ValuedEnum {
    Eq("eq"),
    Neq("neq"),
    Contains("contains"),
    BeginsWith("beginsWith");
    public final String value;
    TextOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TextOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "eq": return Eq;
            case "neq": return Neq;
            case "contains": return Contains;
            case "beginsWith": return BeginsWith;
            default: return null;
        }
    }
}

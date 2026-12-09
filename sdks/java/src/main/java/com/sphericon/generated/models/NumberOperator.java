package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a number test compares the value with its own: greater than, greater than or equal, lessthan, or less than or equal
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum NumberOperator implements ValuedEnum {
    Gt("gt"),
    Gte("gte"),
    Lt("lt"),
    Lte("lte");
    public final String value;
    NumberOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static NumberOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "gt": return Gt;
            case "gte": return Gte;
            case "lt": return Lt;
            case "lte": return Lte;
            default: return null;
        }
    }
}

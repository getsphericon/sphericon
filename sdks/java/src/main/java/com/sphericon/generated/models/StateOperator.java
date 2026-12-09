package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a test of a Contact&apos;s Engagement tracking consent compares it with a state: it reads asthe state, or it does not
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum StateOperator implements ValuedEnum {
    Eq("eq"),
    Neq("neq");
    public final String value;
    StateOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static StateOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "eq": return Eq;
            case "neq": return Neq;
            default: return null;
        }
    }
}

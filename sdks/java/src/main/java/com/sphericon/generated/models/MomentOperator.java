package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Which side of `at` a moment is on: before is strictly earlier, after is at or later, so the twosplit time at `at`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MomentOperator implements ValuedEnum {
    Before("before"),
    After("after");
    public final String value;
    MomentOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MomentOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "before": return Before;
            case "after": return After;
            default: return null;
        }
    }
}

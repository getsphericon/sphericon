package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Which side of `day` a moment is on. The day is whole on both sides, so a moment on it is onneither: before is earlier than the start of the day, after is from the start of the next day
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

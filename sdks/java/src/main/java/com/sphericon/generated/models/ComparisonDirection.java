package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The sign of a significant difference: the path against the control
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ComparisonDirection implements ValuedEnum {
    Better("better"),
    Worse("worse");
    public final String value;
    ComparisonDirection(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ComparisonDirection forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "better": return Better;
            case "worse": return Worse;
            default: return null;
        }
    }
}

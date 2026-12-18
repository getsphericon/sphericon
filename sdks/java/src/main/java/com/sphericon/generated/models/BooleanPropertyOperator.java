package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Compare a boolean Event property with true or false.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum BooleanPropertyOperator implements ValuedEnum {
    IsTrue("isTrue"),
    IsFalse("isFalse");
    public final String value;
    BooleanPropertyOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static BooleanPropertyOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "isTrue": return IsTrue;
            case "isFalse": return IsFalse;
            default: return null;
        }
    }
}

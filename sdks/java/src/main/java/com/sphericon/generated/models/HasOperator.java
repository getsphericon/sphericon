package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a Contact has a Tag
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum HasOperator implements ValuedEnum {
    Has("has"),
    DoesNotHave("doesNotHave");
    public final String value;
    HasOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static HasOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "has": return Has;
            case "doesNotHave": return DoesNotHave;
            default: return null;
        }
    }
}

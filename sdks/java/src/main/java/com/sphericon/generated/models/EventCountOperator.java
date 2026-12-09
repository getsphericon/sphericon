package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How an event count is bounded: at least `times`, or at most `times`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EventCountOperator implements ValuedEnum {
    AtLeast("atLeast"),
    AtMost("atMost");
    public final String value;
    EventCountOperator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EventCountOperator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "atLeast": return AtLeast;
            case "atMost": return AtMost;
            default: return null;
        }
    }
}

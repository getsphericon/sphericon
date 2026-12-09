package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How often a date comes: `yearly` on each anniversary, from the year after the date&apos;s own;`once` on the date itself. The birthday is always past, so it is only yearly.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum DateRecurrence implements ValuedEnum {
    Yearly("yearly"),
    Once("once");
    public final String value;
    DateRecurrence(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static DateRecurrence forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "yearly": return Yearly;
            case "once": return Once;
            default: return null;
        }
    }
}

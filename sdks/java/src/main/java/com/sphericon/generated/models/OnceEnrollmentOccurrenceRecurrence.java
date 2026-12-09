package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum OnceEnrollmentOccurrenceRecurrence implements ValuedEnum {
    Once("once");
    public final String value;
    OnceEnrollmentOccurrenceRecurrence(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static OnceEnrollmentOccurrenceRecurrence forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "once": return Once;
            default: return null;
        }
    }
}

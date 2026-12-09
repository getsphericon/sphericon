package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum YearlyEnrollmentOccurrenceRecurrence implements ValuedEnum {
    Yearly("yearly");
    public final String value;
    YearlyEnrollmentOccurrenceRecurrence(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static YearlyEnrollmentOccurrenceRecurrence forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "yearly": return Yearly;
            default: return null;
        }
    }
}

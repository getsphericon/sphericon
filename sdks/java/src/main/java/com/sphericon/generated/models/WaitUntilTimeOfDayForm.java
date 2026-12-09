package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WaitUntilTimeOfDayForm implements ValuedEnum {
    Time_of_day("time_of_day");
    public final String value;
    WaitUntilTimeOfDayForm(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WaitUntilTimeOfDayForm forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "time_of_day": return Time_of_day;
            default: return null;
        }
    }
}

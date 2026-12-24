package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The step of a report&apos;s series: a Report day, a week from Monday, or a calendar month
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AnalyticsInterval implements ValuedEnum {
    Day("day"),
    Week("week"),
    Month("month");
    public final String value;
    AnalyticsInterval(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AnalyticsInterval forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "day": return Day;
            case "week": return Week;
            case "month": return Month;
            default: return null;
        }
    }
}

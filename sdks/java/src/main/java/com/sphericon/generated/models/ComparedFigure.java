package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a figure of a Split&apos;s comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ComparedFigure implements ValuedEnum {
    Goal_rate("goal_rate"),
    Click_rate("click_rate"),
    Revenue_per_recipient("revenue_per_recipient");
    public final String value;
    ComparedFigure(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ComparedFigure forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "goal_rate": return Goal_rate;
            case "click_rate": return Click_rate;
            case "revenue_per_recipient": return Revenue_per_recipient;
            default: return null;
        }
    }
}

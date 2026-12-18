package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WaitUntilWentOn implements ValuedEnum {
    Past("past"),
    No_date("no_date"),
    Beyond_bound("beyond_bound");
    public final String value;
    WaitUntilWentOn(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WaitUntilWentOn forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "past": return Past;
            case "no_date": return No_date;
            case "beyond_bound": return Beyond_bound;
            default: return null;
        }
    }
}

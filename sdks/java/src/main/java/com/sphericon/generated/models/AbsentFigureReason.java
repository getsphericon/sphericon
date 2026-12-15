package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a figure of a Split is not given
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AbsentFigureReason implements ValuedEnum {
    No_goal("no_goal"),
    Paths_unlike("paths_unlike");
    public final String value;
    AbsentFigureReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AbsentFigureReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "no_goal": return No_goal;
            case "paths_unlike": return Paths_unlike;
            default: return null;
        }
    }
}

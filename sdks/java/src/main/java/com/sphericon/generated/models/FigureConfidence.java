package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How reliably a reported figure describes a recipient&apos;s engagement
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum FigureConfidence implements ValuedEnum {
    Low("low");
    public final String value;
    FigureConfidence(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static FigureConfidence forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "low": return Low;
            default: return null;
        }
    }
}

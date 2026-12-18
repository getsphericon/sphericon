package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How far a Provider&apos;s adapter is along.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderMaturity implements ValuedEnum {
    Stable("stable"),
    Beta("beta"),
    Experimental("experimental"),
    Deprecated("deprecated");
    public final String value;
    ProviderMaturity(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderMaturity forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "stable": return Stable;
            case "beta": return Beta;
            case "experimental": return Experimental;
            case "deprecated": return Deprecated;
            default: return null;
        }
    }
}

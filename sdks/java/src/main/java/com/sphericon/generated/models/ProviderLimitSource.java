package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where an effective Provider limit comes from
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderLimitSource implements ValuedEnum {
    Manual("manual"),
    Provider("provider");
    public final String value;
    ProviderLimitSource(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderLimitSource forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "manual": return Manual;
            case "provider": return Provider;
            default: return null;
        }
    }
}

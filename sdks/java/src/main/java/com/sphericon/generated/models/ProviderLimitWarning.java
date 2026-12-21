package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A reason to look at a Connection&apos;s Provider limit. What the provider says about the account (its quota, its standing) is `ConnectionStanding`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderLimitWarning implements ValuedEnum {
    Unlimited("unlimited");
    public final String value;
    ProviderLimitWarning(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderLimitWarning forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "unlimited": return Unlimited;
            default: return null;
        }
    }
}

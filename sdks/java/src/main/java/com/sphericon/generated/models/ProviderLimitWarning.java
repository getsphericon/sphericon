package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A reason to look at an Integration&apos;s Provider limit
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderLimitWarning implements ValuedEnum {
    Unlimited("unlimited"),
    ProviderQuotaUnavailable("providerQuotaUnavailable"),
    ProviderStopped("providerStopped"),
    ProviderProbation("providerProbation"),
    ProviderSandbox("providerSandbox");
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
            case "providerQuotaUnavailable": return ProviderQuotaUnavailable;
            case "providerStopped": return ProviderStopped;
            case "providerProbation": return ProviderProbation;
            case "providerSandbox": return ProviderSandbox;
            default: return null;
        }
    }
}

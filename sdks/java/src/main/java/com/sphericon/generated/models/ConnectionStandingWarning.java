package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A reason to look at a Connection&apos;s account.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConnectionStandingWarning implements ValuedEnum {
    ProviderQuotaUnavailable("providerQuotaUnavailable"),
    ProviderStopped("providerStopped"),
    ProviderProbation("providerProbation"),
    ProviderSandbox("providerSandbox");
    public final String value;
    ConnectionStandingWarning(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConnectionStandingWarning forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "providerQuotaUnavailable": return ProviderQuotaUnavailable;
            case "providerStopped": return ProviderStopped;
            case "providerProbation": return ProviderProbation;
            case "providerSandbox": return ProviderSandbox;
            default: return null;
        }
    }
}

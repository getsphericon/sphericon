package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What the provider is doing about an account&apos;s sending.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderEnforcement implements ValuedEnum {
    Probation("probation"),
    Shutdown("shutdown");
    public final String value;
    ProviderEnforcement(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderEnforcement forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "probation": return Probation;
            case "shutdown": return Shutdown;
            default: return null;
        }
    }
}

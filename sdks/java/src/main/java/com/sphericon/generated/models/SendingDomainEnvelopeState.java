package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where the envelope is set
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SendingDomainEnvelopeState implements ValuedEnum {
    Provider_default("provider_default"),
    Custom("custom"),
    Unknown("unknown"),
    Set_at_provider("set_at_provider");
    public final String value;
    SendingDomainEnvelopeState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SendingDomainEnvelopeState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "provider_default": return Provider_default;
            case "custom": return Custom;
            case "unknown": return Unknown;
            case "set_at_provider": return Set_at_provider;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AttentionSendingDomainEnvelopeObjectType implements ValuedEnum {
    SendingDomainEnvelope("sendingDomainEnvelope");
    public final String value;
    AttentionSendingDomainEnvelopeObjectType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AttentionSendingDomainEnvelopeObjectType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sendingDomainEnvelope": return SendingDomainEnvelope;
            default: return null;
        }
    }
}

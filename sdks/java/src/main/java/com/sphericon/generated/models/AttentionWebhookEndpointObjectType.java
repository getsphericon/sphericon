package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AttentionWebhookEndpointObjectType implements ValuedEnum {
    WebhookEndpoint("webhookEndpoint");
    public final String value;
    AttentionWebhookEndpointObjectType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AttentionWebhookEndpointObjectType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "webhookEndpoint": return WebhookEndpoint;
            default: return null;
        }
    }
}

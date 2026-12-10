package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Kind of the latest failure
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WebhookErrorKind implements ValuedEnum {
    Timeout("timeout"),
    Blocked_address("blocked_address"),
    Http_status("http_status"),
    Network("network");
    public final String value;
    WebhookErrorKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WebhookErrorKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "timeout": return Timeout;
            case "blocked_address": return Blocked_address;
            case "http_status": return Http_status;
            case "network": return Network;
            default: return null;
        }
    }
}

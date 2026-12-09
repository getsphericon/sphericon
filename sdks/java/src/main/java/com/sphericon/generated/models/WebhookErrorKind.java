package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a delivery to a webhook endpoint failed. A closed set: `timeout` (no answer intime), `blocked_address` (the URL names an address this instance does not permit),`http_status` (a non-2xx answer, see `status`) and `network` (any other transportfailure).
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

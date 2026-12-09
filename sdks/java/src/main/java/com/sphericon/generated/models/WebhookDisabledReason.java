package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why an endpoint is off. A closed set: `owner` (a member turned it off), `gone` (thereceiver answered 410 Gone) and `persistent_failure` (deliveries failed for longerthan the window). Absent while the endpoint is enabled.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WebhookDisabledReason implements ValuedEnum {
    Owner("owner"),
    Gone("gone"),
    Persistent_failure("persistent_failure");
    public final String value;
    WebhookDisabledReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WebhookDisabledReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "owner": return Owner;
            case "gone": return Gone;
            case "persistent_failure": return Persistent_failure;
            default: return null;
        }
    }
}

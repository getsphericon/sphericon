package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether an attempt reached the receiver&apos;s 2xx answer. A response&apos;s enum is open (the `outcome` filter takes the two named).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WebhookAttemptOutcome implements ValuedEnum {
    Delivered("delivered"),
    Failed("failed");
    public final String value;
    WebhookAttemptOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WebhookAttemptOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "delivered": return Delivered;
            case "failed": return Failed;
            default: return null;
        }
    }
}

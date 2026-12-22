package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How an attempt was made: `schedule` (the delivery&apos;s own attempt or a retry of it), `redelivery` (a kept delivery sent again on request) or `test` (a sample event sent on request).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WebhookAttemptOrigin implements ValuedEnum {
    Schedule("schedule"),
    Redelivery("redelivery"),
    Test("test");
    public final String value;
    WebhookAttemptOrigin(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WebhookAttemptOrigin forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "schedule": return Schedule;
            case "redelivery": return Redelivery;
            case "test": return Test;
            default: return null;
        }
    }
}

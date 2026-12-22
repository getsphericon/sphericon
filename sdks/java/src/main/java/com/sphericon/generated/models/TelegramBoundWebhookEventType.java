package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TelegramBoundWebhookEventType implements ValuedEnum {
    TelegramBound("telegram.bound");
    public final String value;
    TelegramBoundWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TelegramBoundWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "telegram.bound": return TelegramBound;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SmsUnsubscribedWebhookEventType implements ValuedEnum {
    SmsUnsubscribed("sms.unsubscribed");
    public final String value;
    SmsUnsubscribedWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SmsUnsubscribedWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sms.unsubscribed": return SmsUnsubscribed;
            default: return null;
        }
    }
}

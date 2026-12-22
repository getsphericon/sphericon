package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TelegramEngagementTrackingGrantedWebhookEventType implements ValuedEnum {
    TelegramEngagement_tracking_granted("telegram.engagement_tracking_granted");
    public final String value;
    TelegramEngagementTrackingGrantedWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TelegramEngagementTrackingGrantedWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "telegram.engagement_tracking_granted": return TelegramEngagement_tracking_granted;
            default: return null;
        }
    }
}

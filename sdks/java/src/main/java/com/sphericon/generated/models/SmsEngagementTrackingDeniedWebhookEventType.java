package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SmsEngagementTrackingDeniedWebhookEventType implements ValuedEnum {
    SmsEngagement_tracking_denied("sms.engagement_tracking_denied");
    public final String value;
    SmsEngagementTrackingDeniedWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SmsEngagementTrackingDeniedWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sms.engagement_tracking_denied": return SmsEngagement_tracking_denied;
            default: return null;
        }
    }
}
